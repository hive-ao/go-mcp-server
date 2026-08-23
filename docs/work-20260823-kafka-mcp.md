# services/kafka-mcp 추가

`kafka-cli`를 서브프로세스로 감싸는 조회 전용 MCP 서버를 추가한다. 기능 3단계(마지막).

전체 진행 상태와 업무 지침은 [`docs/features/kafka-mcp.md`](features/kafka-mcp.md)가 소유한다.

## 전제

- **선행 조건:** `go-integrations-sdk/pkg/kafka` → `go-kafka-cli` 순서로 완료되어야 착수 가능하다. `kafka-cli` 바이너리가 `~/.local/bin`에 설치되어 있어야 한다.
- **`localhost:9092` 기준이다.** 터널·프록시 설정은 이 서버가 다루지 않는다 — `kafka-cli`가 자기 `~/.kafka-cli/config.yaml`을 읽는다. MCP 서버는 자격증명·접속 설정을 전혀 모르는 무상태 어댑터로 남는다 ([mcp-design.md](mcp-design.md)).
- 구조는 `services/grafana-mcp`와 동일하다 (조회 전용 CLI 위의 어댑터).

## 범위 — 툴 9개

| MCP 툴 | CLI 커맨드 | 종류 |
|---|---|---|
| `topic_list` | `topic list` | 읽기 |
| `topic_view` | `topic view <name>` | 읽기 |
| `topic_config` | `topic config <name>` | 읽기 |
| `topic_offsets` | `topic offsets <name>` | 읽기 |
| `cluster_info` | `cluster info` | 읽기 |
| `group_list` | `group list` | 읽기 |
| `group_view` | `group view <id>` | 읽기 (lag 포함) |
| `message_peek` | `message peek <topic>` | 읽기 (그룹 join 없음) |
| `topic_delete` | — | **거부 스텁** (`RegisterRefusedTool`) |

## 작업 순서

- [x] `services/kafka-mcp` 생성 — `services/grafana-mcp` 구조 복제
- [x] `climcp.ResolveBinary("kafka-cli", "KAFKA_MCP_CLI_BIN")` 배선
- [x] 읽기 툴 8개 `RegisterCLITool` 등록
- [x] `internal/tools/delete.go` — `topic_delete` 거부 스텁
- [x] `services/README.md`는 서비스별 목록이 없는 일반 규칙 문서라 수정 불필요 — 대신 저장소 루트 `go.work`(`use`)·`Makefile`(`SVCS`)에 등록했다. `Procfile`은 stdio 어댑터(세션마다 spawn)를 등록하지 않는다 — `grafana-mcp`도 없다(daemon형 서비스만 등록하는 파일)
- [x] `docs/mcp-design.md`에 툴 매핑 표 + 제외 결정 근거 추가
- [x] `README.md` 서비스 목록 갱신
- [x] `CHANGELOG.md` + `changelog/20260823.md`
- [x] 실제 MCP 클라이언트로 툴 호출 검증 — stdio로 실제 kafka-mcp 바이너리에 연결해 툴 9개 목록 확인, `topic_list`(네트워크 에러 정상 전달), `topic_delete`(항상 거부) 호출 검증

## 결정 사항

- **`topic_delete` 거부 스텁을 둔다.** `grafana-mcp`는 SDK가 조회 전용이라 스텁이 없지만, Kafka는 토픽 삭제 요청이 실제로 들어올 개연성이 높다. 툴이 아예 없으면 AI가 왜 안 되는지 얼버무리거나 우회를 시도한다 ([CLAUDE.md](../CLAUDE.md) 정책). `RegisterRefusedTool`은 CLI를 호출하지 않아 비용이 0이다.
- **produce 툴은 제외한다.** 운영 파이프라인에 이벤트를 주입하는 행위라 되돌릴 수 없다. SDK 단계에서 함수 자체를 만들지 않으므로 CLI·MCP에 노출 경로가 없다. 필요해지면 `mr_merge` 선례처럼 별도 작업으로 재검토한다.
- **오프셋 리셋(`group_delete` 류) 제외.** 같은 이유이며 SDK에 함수가 없다.
- **툴 8개로 시작한다.** Apache 공식 MCP 서버(KIP-1318)는 툴 40+개를 정의하는데, 우리 툴을 늘릴수록 나중에 갈아타기 어려워진다.

## 주의

- `kafka-cli`가 오래된 버전이면 `--agent`/`--json`을 모르는 인자로 취급해 실패한다. `dooray-cli`·`git-cli`와 같은 종류의 함정이다 ([mcp-design.md:561](mcp-design.md)).
