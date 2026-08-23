# services/slack-mcp 추가

`slack-cli`를 서브프로세스로 감싸는 MCP 서버를 추가한다. 기능 3단계(마지막).

전체 진행 상태와 업무 지침은 [`docs/features/slack-mcp.md`](features/slack-mcp.md)가 소유한다.

## 전제

- **선행 조건:** `pkg/slack` → `go-slack-cli` 순서로 완료돼야 착수 가능하다. `slack-cli` 바이너리가 `~/.local/bin`에 설치돼 있어야 한다.
- **송신·조회만 노출한다. 수신 툴은 없다.** Slack 이벤트 수신은 daemon형 서비스의 일이다.
- 토큰은 `slack-cli`가 자기 설정 파일(`~/.slack-cli/config.yaml`)에서 읽는다. MCP 서버는 자격증명을 전혀 모르는 무상태 어댑터로 남는다 ([mcp-design.md](mcp-design.md)).
- 구조는 `services/grafana-mcp`와 동일하다.
- **Telegram MCP는 만들지 않는다** (2026-08-23 사용자 결정, 근거는 기능 문서 Notes).

## 범위 — 툴 12개

| MCP 툴 | CLI 커맨드 | 종류 |
|---|---|---|
| `channel_list` | `channel list` | 읽기 |
| `channel_view` | `channel view <id>` | 읽기 |
| `channel_members` | `channel members <id>` | 읽기 |
| `message_list` | `message list <channel>` | 읽기 |
| `thread_view` | `thread view <channel> <ts>` | 읽기 |
| `user_list` | `user list` | 읽기 |
| `user_view` | `user view <id>` | 읽기 |
| `message_send` | `message send <channel>` | 쓰기 |
| `message_reply` | `message reply <channel> <ts>` | 쓰기 |
| `message_update` | `message update <channel> <ts>` | 쓰기 |
| `dm_send` | `dm send <user>` | 쓰기 |
| `message_delete` | — | **거부 스텁** |

## 작업 순서

- [x] `services/slack-mcp` 생성 — `services/grafana-mcp` 구조 복제
- [x] `climcp.ResolveBinary("slack-cli", "SLACK_MCP_CLI_BIN")` 배선 (다른 서비스와 동일하게 `<SERVICE>_MCP_CLI_BIN` 명명 — 계획 문서의 `SLACK_CLI_BIN`은 오기)
- [x] 읽기 툴 7개 + 쓰기 툴 4개 `RegisterCLITool` 등록
- [x] `internal/tools/delete.go` — `message_delete` 거부 스텁
- [x] `services/README.md`는 서비스별 목록이 없는 일반 규칙 문서라 수정 불필요 — 대신 저장소 루트 `go.work`(`use`)·`Makefile`(`SVCS`)에 등록했다 (`kafka-mcp`와 동일)
- [x] `docs/mcp-design.md`에 툴 매핑 표 + 제외 결정 근거 추가
- [x] `README.md` 서비스 목록 갱신
- [x] `CHANGELOG.md` + `changelog/20260823.md`
- [x] 실제 MCP 클라이언트로 툴 호출 검증 — stdio로 실제 slack-mcp 바이너리에 연결해 툴 12개 목록 확인, `channel_list`(가짜 토큰의 API 에러 정상 전달), `message_delete`(항상 거부) 호출 검증

## 결정 사항

- **쓰기(송신) 툴을 노출한다.** Slack 송신은 이 기능의 존재 이유다. 다만 되돌릴 수 없으므로 툴 `Description`에 "전송 후 취소할 수 없다"를 명시한다 — `message_update`가 있어도 이미 읽힌 메시지를 되돌리지는 못한다.
- **삭제는 거부 스텁.** `chat.delete` 함수를 SDK에 만들지 않으므로 CLI에도 경로가 없다. 툴 자체는 노출해 AI가 "왜 안 되는지"를 사용자에게 전달하게 한다 ([CLAUDE.md](../CLAUDE.md) 정책).
- **툴 이름에 `messenger_` 접두어를 붙이지 않는다.** `dooray-mcp`는 Dooray 기능 중 하나라서 접두어가 필요했지만, 이 서비스는 Slack 전용이라 접두어가 중복이다.
- **파일 업로드·리액션·핀 고정은 제외한다.** 첫 버전은 텍스트 송신과 조회로 한정한다.

## 주의

- `slack-cli`가 오래된 버전이면 `--agent`/`--json`을 모르는 인자로 취급해 실패한다 ([mcp-design.md:561](mcp-design.md)).
- `message_list`·`user_list`는 워크스페이스 규모에 따라 응답이 커진다. 툴 `Description`에 기본 `limit`과 상한을 명시한다.
