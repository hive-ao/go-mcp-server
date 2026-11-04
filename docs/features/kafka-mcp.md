# kafka-mcp — Kafka 조회 MCP 서버

> CLI는 `go-platform-cli` 모노레포로 옮겼다(2026-11-04) — `go-grafana-cli` → `go-platform-cli/cli/grafana`·`go-kafka-cli` → `go-platform-cli/cli/kafka`. 아래 이력의 옛 저장소 이름은 그때 기록 그대로다.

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

- [x] **1단계 SDK**: `go-integrations-sdk/pkg/kafka` 조회 전용 클라이언트
- [x] **2단계 CLI**: `go-kafka-cli` 신규 저장소 + `--agent --json` 모드
- [x] **3단계 MCP**: `services/kafka-mcp` climcp 어댑터 + `topic_delete` 거부 스텁
- [ ] **4단계 접속 경로**: 범위 밖. 착수 시점·방식 미정

## 🛠 Task Breakdown

- **1단계 SDK**: franz-go/kadm을 감싼 조회 함수 10개 → [작업 문서](../../../go-integrations-sdk/docs/work-20260823-kafka-sdk.md)
- **2단계 CLI**: `go-grafana-cli`와 동일 구조(조회 전용 SDK 위의 CLI) → [작업 문서](../../../go-platform-cli/cli/kafka/docs/work-20260823-kafka-cli.md)
- **3단계 MCP**: 툴 8개 + 거부 스텁 1개 → [작업 문서](../work-20260823-kafka-mcp.md)

## 2단계 상세 — go-kafka-cli

계획이 [`go-kafka-cli/docs/work-20260823-kafka-cli.md`](../../../go-platform-cli/cli/kafka/docs/work-20260823-kafka-cli.md)로 이동했다 (2026-08-23 저장소 생성).

## ✅ 결과

**AS-IS → TO-BE**
- AS-IS: AI가 Kafka를 조회할 수단이 없었다 — 사람이 Kafbat UI를 브라우저로 보는 것뿐
- TO-BE: `kafka` MCP 서버(툴 9개)로 클러스터·토픽·컨슈머 그룹 lag·메시지를 조회한다

**결정**
- `message_peek`의 MCP 툴 입력에서 `partition`/`offset`을 CLI의 `appendInt`류 제로값-스킵 헬퍼로 다루지 않았다 — 파티션 0, 오프셋 0이 실제 유효값이라 스킵하면 조용히 틀린 인자가 나간다. `partition`은 포인터 nil 여부로, `offset`은 `mode == "offset"` 여부로 게이팅했다 ([작업 문서](../work-20260823-kafka-mcp.md) 참고)
- CLI 에이전트 모드 에러 코드를 grafana-cli처럼 HTTP 상태 정수로 흉내 내지 않고 의미 기반 문자열(`timeout`/`network`/`error`)로 뒤바꿨다 — Kafka에는 HTTP 상태가 없다. 실제 닫힌 포트로 검증하는 과정에서 "connection refused"가 처음엔 `timeout`으로 잘못 분류되는 것을 발견해 `net.Error.Timeout()`으로 분기하도록 고쳤다
- `go-integrations-sdk/pkg/kafka`가 git tag를 아직 발행하지 않아, `go-kafka-cli`는 로컬 전용(커밋 안 함) `go.work` 오버레이로만 빌드된다 — committed `go.mod`에는 그 패키지에 대한 `require`가 없다. 태그가 생기면 실제 버전으로 전환해야 한다

**변경**
- `go-integrations-sdk/pkg/kafka` 신설(franz-go/kadm 기반, 함수 10개), `go-kafka-cli` 신설(커맨드 8개), `services/kafka-mcp` 신설(툴 9개)
- 세 저장소 모두 실제 바이너리로 검증했다: 로컬 CLI는 닫힌 포트 대상 8개 커맨드 전부, MCP는 stdio로 실제 kafka-mcp 바이너리에 연결해 툴 목록·`topic_list`·`topic_delete` 호출까지

**핵심 팩트**
- 실제 Kafka 브로커 대상 조회는 아직 검증되지 않았다 — 로컬에 Docker Kafka가 없어, 지금까지의 검증은 전부 "연결 시도가 올바르게 실패하는가"까지다. 실제 데이터로의 검증은 브로커가 준비된 뒤 별도로 필요하다
- `go-integrations-sdk/pkg/kafka/v0.1.0` 태그를 발행·push했다(2026-08-23) — `go-kafka-cli`의 committed `go.mod`가 이제 이 버전을 `require`하며 로컬 `go.work` 없이도 빌드된다. 다만 `go-kafka-cli` 저장소 자신은 아직 태그가 없어, `services/kafka-mcp/build.sh`가 GitLab Package Registry에서 `kafka-cli` 바이너리를 자동으로 받는 경로는 여전히 없다 — 소스를 clone해 `./build.sh`로 직접 빌드해야 한다

## 📝 Notes

- **Kafbat UI REST API 경유 안은 기각했다.** 검토 경위가 이 문서에만 남아 있다: ① UI 백엔드 API라 안정된 계약이 아니다(`/messages` v1은 v1.5.0에서 이미 제거돼 400 반환) ② 그 API가 무인증·쓰기개방인 상태에 의존하게 된다 ③ Kafbat이 노출하는 범위가 기능 상한이 된다. Kafbat UI는 **사람용 콘솔**로 그대로 둔다.
- 🔴 **`kafka.frefins.link`가 인증 없이 공개돼 있다.** `readOnly: false` + `TOPIC_DELETION` 활성 상태로, 자격증명 없이 HTTP 요청 하나로 토픽 삭제·produce·오프셋 리셋이 가능하다(2026-08-23 확인). 이 기능과 무관하게 언젠가 반드시 다뤄야 할 일이며, 착수 순서는 정하지 않았다.
- 대안으로 검토한 것: 기성 `tuannvm/kafka-mcp-server`(Go/franz-go, 툴 9개)는 참고 구현으로만 쓴다. Apache 공식 MCP 서버(KIP-1318, Java, 툴 40+)는 2026-08 기준 Under Discussion이라 채택 대상이 아니지만, **툴 개수를 늘릴수록 나중에 공식 서버로 갈아타기 어려워진다** — 8개로 시작하는 이유다.
