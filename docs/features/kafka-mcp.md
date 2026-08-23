# kafka-mcp — Kafka 조회 MCP 서버

Kafka 클러스터를 AI가 조회할 수 있게 하는 기능. `go-integrations-sdk` → `go-kafka-cli` → `services/kafka-mcp` 3계층으로 구현한다.

이 문서가 이 기능의 **유일한 진입점**이다. 저장소 3곳에 작업이 걸쳐 있다.

## 📌 업무 지침

- **`localhost:9092`(로컬 Docker Kafka) 기준으로 구현한다.** 터널링·bastion·SOCKS 프록시는 **이 기능의 범위가 아니다** — 접속 경로는 사용자가 별도로 붙인다 (2026-08-23 사용자 지시). SDK/CLI/MCP 어디에도 터널 관련 코드·설정을 넣지 않는다.
- **계층 순서 SDK → CLI → MCP를 예외 없이 지킨다.** `mariadb-poll-mcp`의 "SDK 없는 대상은 예외"는 **daemon형에만** 적용된다 (`CLAUDE.local.md`). stdio 어댑터형은 해당 없음.
- **쓰기·삭제는 SDK 단계에서 아예 만들지 않는다.** `go-integrations-sdk`의 저장소 고유 지침(삭제 미제공)이 최상위 제약이고, SDK가 조회 전용이면 CLI·MCP도 자동으로 조회 전용이 된다 — `pkg/grafana` 라인과 동일한 구조.
- **`topic_delete` 거부 스텁은 MCP에 둔다.** `grafana-mcp`는 스텁이 없지만 Kafka는 토픽 삭제 요청 개연성이 높다. `RegisterRefusedTool`은 CLI를 호출하지 않아 비용이 0이다 ([CLAUDE.md](../../CLAUDE.md) 정책).
- **계획 문서는 별도 커밋.** push·저장소 신규 생성은 사용자 승인 후.

## 🎯 Why

- AI가 Kafka를 조회할 수단이 없다. 현재는 사람이 Kafbat UI를 브라우저로 보는 것뿐이다.
- 기존 MCP 5종(`gitlab`/`dooray`/`git`/`github`/`grafana`)과 **동일한 stdio 어댑터 구조**로 붙인다 — 새 서비스 형태를 만들지 않는다 ([mcp-design.md](../mcp-design.md)).
- 조회 전용으로 시작한다. produce·삭제는 되돌릴 수 없어 별도 논의 대상이다 (`mr_merge` 선례: [mcp-design.md:340](../mcp-design.md)).

## ⚠️ 확인할 것 (Brain Dump)

- **Kafka는 HTTP API가 아니라 와이어 프로토콜이다.** 그래서 SDK가 franz-go를 감싼다 — 다른 SDK 패키지(HTTP 클라이언트)와 성격이 다르지만 계층 규약은 동일하게 적용된다.
- **`pkg/*`는 각각 독립 `go.mod`다.** franz-go 의존성이 `pkg/dooray` 등 다른 패키지로 새지 않는다.
- **버전(2026-08-23 확인):** `github.com/twmb/franz-go` v1.21.6, `github.com/twmb/franz-go/pkg/kadm` v1.18.0.
- **kadm 타입의 필드명은 미검증이다.** 작업 문서의 매핑은 **함수 수준까지만** 확정했다. 구현 시 `go doc github.com/twmb/franz-go/pkg/kadm <Symbol>`로 먼저 확인한다 (인자 사이는 공백 — 패키지 경로에 `.Symbol`을 붙이면 실패한다).
- **`message peek`은 컨슈머 그룹에 join하지 않는다.** `kgo.ConsumePartitions`로 파티션·오프셋을 직접 지정하고, 오프셋 커밋 경로를 아예 만들지 않는다 — 운영 컨슈머의 오프셋을 오염시키지 않기 위한 것이다.
- **CLI 설치 경로는 `~/.local/bin`이다.** `/usr/local/bin`에 설치하면 macOS PATH 우선순위 때문에 구버전 바이너리가 먼저 잡히는 함정이 있다 ([mcp-design.md:561](../mcp-design.md)).
- **나중 연결 대상(참고용, 지금 범위 아님):** Kafbat UI v1.5.0, 클러스터 `dev`, 브로커 3대, 토픽 15개. 브로커가 **사설 IP를 광고**하므로 접속 경로는 단순 포트 포워딩으로 해결되지 않는다 — 별도 과제.

## 🔥 Priority To Do

- [ ] **1단계 SDK**: `go-integrations-sdk/pkg/kafka` 조회 전용 클라이언트
- [ ] **2단계 CLI**: `go-kafka-cli` 신규 저장소 + `--agent --json` 모드
- [ ] **3단계 MCP**: `services/kafka-mcp` climcp 어댑터 + `topic_delete` 거부 스텁
- [ ] **4단계 접속 경로**: 범위 밖. 착수 시점·방식 미정

## 🛠 Task Breakdown

- **1단계 SDK**: franz-go/kadm을 감싼 조회 함수 10개 → [작업 문서](../../../go-integrations-sdk/docs/work-20260823-kafka-sdk.md)
- **2단계 CLI**: `go-grafana-cli`와 동일 구조(조회 전용 SDK 위의 CLI). **저장소가 아직 없어 작업 문서는 저장소 생성 시 함께 만든다.**
- **3단계 MCP**: 툴 8개 + 거부 스텁 1개 → [작업 문서](../work-20260823-kafka-mcp.md)

## 2단계 상세 — go-kafka-cli (저장소 미생성)

`go-kafka-cli` 저장소를 만들 때 **이 절을 그 저장소의 `docs/work-20260823-kafka-cli.md`로 옮긴다.**

- 구조·관례는 `go-grafana-cli`를 그대로 따른다 (조회 전용 SDK 위에 얹은 CLI).
- 설정: `~/.kafka-cli/config.yaml`, `kafka-cli config init`으로 생성. 우선순위 `플래그 > KAFKA_CLI_* 환경변수 > config.yaml`.
- 설정 키는 `default.bootstrap_servers`(쉼표 구분), `default.client_id`, `default.timeout_seconds`뿐이다. **접속 경로(터널·프록시) 관련 키는 두지 않는다.**
- `build.sh` → `~/.local/bin/kafka-cli` (arm64/amd64 모두 `dist/`에 빌드).

| 커맨드 | SDK 함수 | 비고 |
|---|---|---|
| `config init` | — | 설정 파일 생성 |
| `cluster info` | `ClusterInfo` | 브로커·컨트롤러·토픽 수 |
| `topic list` | `ListTopics` | 토픽 목록 |
| `topic view <name>` | `DescribeTopic` | 파티션·리더·ISR·오프셋 |
| `topic config <name>` | `TopicConfig` | 토픽 설정값 |
| `topic offsets <name>` | `TopicOffsets` | 파티션별 start/end |
| `group list` | `ListGroups` | 컨슈머 그룹 목록 |
| `group view <id>` | `DescribeGroup` | 멤버·상태·lag |
| `message peek <topic>` | `FetchRecords` | `--partition`, `--mode earliest\|latest\|offset`, `--offset`, `--limit`(기본 10) |

- **전 커맨드가 `--agent --json`을 지원해야 한다** — `{status, data, error}` 봉투. `pkg/climcp`가 이 봉투를 파싱한다 ([mcp-design.md](../mcp-design.md)).
- 쓰기·삭제 커맨드는 없다. SDK에 함수가 없어 만들 수 없다.

## 📝 Notes

- **Kafbat UI REST API 경유 안은 기각했다.** 검토 경위가 이 문서에만 남아 있다: ① UI 백엔드 API라 안정된 계약이 아니다(`/messages` v1은 v1.5.0에서 이미 제거돼 400 반환) ② 그 API가 무인증·쓰기개방인 상태에 의존하게 된다 ③ Kafbat이 노출하는 범위가 기능 상한이 된다. Kafbat UI는 **사람용 콘솔**로 그대로 둔다.
- 🔴 **`kafka.frefins.link`가 인증 없이 공개돼 있다.** `readOnly: false` + `TOPIC_DELETION` 활성 상태로, 자격증명 없이 HTTP 요청 하나로 토픽 삭제·produce·오프셋 리셋이 가능하다(2026-08-23 확인). 이 기능과 무관하게 언젠가 반드시 다뤄야 할 일이며, 착수 순서는 정하지 않았다.
- 대안으로 검토한 것: 기성 `tuannvm/kafka-mcp-server`(Go/franz-go, 툴 9개)는 참고 구현으로만 쓴다. Apache 공식 MCP 서버(KIP-1318, Java, 툴 40+)는 2026-08 기준 Under Discussion이라 채택 대상이 아니지만, **툴 개수를 늘릴수록 나중에 공식 서버로 갈아타기 어려워진다** — 8개로 시작하는 이유다.
