# 작업 계획 — slack-poll-mcp 신설 (2026-08-23)

## 배경

`slack-mcp`(stdio 어댑터, 기존)는 요청 시점 조회·송신만 하고 "새 메시지가
오면 깨어나는" 수신 기능이 없다. MCP 호스트(Claude Code 등)는 서버가 아니라
서버는 로컬에서 실행되므로 웹훅을 받을 수 없다 — `gitlab-webhook-mcp`/
`dooray-webhook-mcp`처럼 수신형으로는 만들 수 없다는 뜻이다.

Slack 자체에는 이 문제를 위한 전용 메커니즘(Socket Mode, 상시 WebSocket
연결)이 있고 `navi`(`/Volumes/Develop/workspace/github/navi`)가 이미 이
방식으로 구현했다. 그런데도 Socket Mode 대신 `github-poll-mcp`/
`gitlab-poll-mcp`/`dooray-poll-mcp`와 동일한 **폴링** 패턴을 택한다(사용자
확인, 2026-08-23) — `pkg/eventmcp`(store/notify/scheduler.Manager/server)가
이미 "고정 interval마다 List* 호출"이라는 모양을 전제로 만들어져 있어
그대로 재사용 가능하고, 4개 폴링/웹훅 서비스가 공유하는 `list_events`/
`get_status`/`wait_for_event`라는 균일한 MCP tool 표면을 그대로 유지할 수
있다. Socket Mode를 추가하려면 `pkg/eventmcp`에 "상시 연결 + 서버 푸시"라는
세 번째 수집 모양을 새로 만들어야 해서 이번 범위에서 제외한다.

**폴링용 since 조회를 SDK에 먼저 추가함(2026-08-23):** 착수 시점에
`pkg/slack.ListMessages`가 시간 필터를 노출하지 않는다는 게 드러났다.
기반 라이브러리(`slack-go/slack`)의 `conversations.history`는 이미
`Oldest`(서버 사이드, exclusive) 필터를 지원해 `go-integrations-sdk`에
`ListMessagesSince`를 추가했다 — 상세는 `go-integrations-sdk`의
`docs/work-20260823-slack-poll-since.md` 참고.

설계 문서는 별도로 만들지 않는다 — `github-poll-mcp` 신설 때와 같은 판단
(구조가 이미 `docs/event-mcp-design.md`에 문서화된 패턴을 그대로 따름).
구현 완료 후 `event-mcp-design.md`의 "서비스 경계" 표에 한 줄만 추가한다.

## 범위

- 신규 서비스 `services/slack-poll-mcp` (Streamable HTTP 상시 daemon, 포트
  `:8087` — `:8082`~`:8086`이 이미 쓰이는 중이라 다음 번호. 20000번대
  로컬 포트 관례(`~/.claude/guidelines/ports.md`)와는 다르지만, 형제
  서비스 5개가 전부 `808x`라 이번 한 서비스만 다른 대역으로 옮기면
  저장소 안에서 오히려 더 헷갈린다고 판단해 기존 패턴을 따른다.)
- `pkg/eventmcp`는 수정하지 않는다 — 다른 폴링 서비스와 동일 재사용 전제.
- 1차 범위는 **채널 최상위 메시지만** 폴링한다. 스레드 답글 폴링은 범위
  밖(필요해지면 후속 작업 — `resource` 필드가 없는 지금 target 구조로는
  안 되고, 그때 가서 리소스 타입 구분을 추가한다).
- 채널당 하나의 target(=하나의 커서)으로 등록한다 — 여러 채널을 감시하려면
  target을 채널 개수만큼 추가한다(`github-poll-mcp`가 저장소×리소스 조합마다
  target을 만드는 것과 같은 구조).

## 설정 형태 (초안 — `github-poll-mcp/config.yaml.example` 패턴 준용)

```yaml
listen: ":8087"
db_path: "slack-poll-mcp.db"
reload_interval: "10s"

targets:
  - id: "C0AUU0HLL4X" # 타겟 식별자(고유해야 함) — 채널 ID를 그대로 쓴다. source 값으로도 쓰임
    channel_id: "C0AUU0HLL4X"
    token_env: "SLACK_POLL_BOT_TOKEN" # config.yaml에 토큰 평문을 두지 않고 환경변수명만 참조
    poll_interval: "30s"
    event_type: "message_received" # 기본값(비우면 이 값)

  # 채널을 더 추가하려면 위 항목을 그대로 복사해 id/channel_id만 바꾼다.
```

- `resource` 필드가 없다 — GitHub/GitLab과 달리 이번 1차 범위는 "채널
  메시지" 하나뿐이라 분기할 대상이 없다. 나중에 스레드 답글 등을 추가하면
  그때 필드를 넣는다(지금 만들면 쓰이지 않는 분기가 된다).
- `token_env`가 가리키는 봇 토큰에 필요한 스코프는 `go-slack-cli/README.md`의
  "Slack 봇 토큰 발급" 표 중 `channels:read`/`groups:read`/`channels:history`/
  `groups:history`만 있으면 된다(쓰기 스코프는 폴링에 불필요).

## 커서

- `pkg/slack.ListMessagesSince`가 오름차순으로 반환하는 마지막 메시지의
  `Timestamp` 문자열을 그대로 `store.Cursor.Value`에 저장한다. GitHub
  폴링처럼 `(시각, 숫자 ID)` 복합 인코딩이 필요 없다 — 이유는
  `go-integrations-sdk`의 `docs/work-20260823-slack-poll-since.md` 참고.
- 커서가 비어 있으면(최초 폴링) 채널 히스토리 전체를 한 번에 가져온다 —
  대화가 오래된 채널이면 첫 tick이 느릴 수 있다(`github-poll-mcp`의
  `pull_requests` 최초 폴링과 같은 특성).

## 변경 대상 (모듈/파일)

- `go-integrations-sdk/pkg/slack` — `ListMessagesSince` 추가 (별도 계획
  문서, 별도 커밋. 이 서비스보다 먼저 완료·태그 발행되어야 함)
- `services/slack-poll-mcp/go.mod` — `require`: `github.com/syakuis/pkg/eventmcp`(relative replace), `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/slack`(새 태그), `github.com/modelcontextprotocol/go-sdk`, `gopkg.in/yaml.v3`
- `services/slack-poll-mcp/cmd/main.go` — `github-poll-mcp/cmd/main.go`와 동일 구조(설정 로딩 + hot reload 감시 루프)
- `services/slack-poll-mcp/internal/config` — `config.yaml` 파싱/검증(`id` 중복 여부, `channel_id`/`token_env` 비어있지 않은지, `poll_interval`/`reload_interval` 파싱 가능 여부)
- `services/slack-poll-mcp/internal/targets` — `config.Target` → `scheduler.Target` 변환(`go-integrations-sdk/pkg/slack.NewClient` 호출 + `poll.NewMessagesPoll` 조합)
- `services/slack-poll-mcp/internal/poll` — `NewMessagesPoll(client, channelID, source, eventType) scheduler.PollFunc` — 커서를 그대로 `oldest`로 넘기고 `ListMessagesSince` 호출, 이벤트로 변환
- `services/slack-poll-mcp/config.yaml.example`, `README.md`
- `go.work`, `Makefile`(`SVCS`), `Procfile`, `.gitlab-ci.yml`에 등록
- `docs/event-mcp-design.md`의 "서비스 경계" 표에 한 줄 추가

## 진행 상태

- [x] SDK: `ListMessagesSince` 추가 + 태그 발행(`pkg/slack/v0.2.0`, 2026-08-23)
- [x] `services/slack-poll-mcp` 구현 (`config`/`targets`/`poll`/`cmd`, 단위 테스트 포함)
- [x] `go.work`/`Makefile`/`Procfile`/CI 등록 (CI는 기존 `kafka-mcp`/`slack-mcp` 누락도 함께 보강)
- [x] `docs/event-mcp-design.md` 서비스 경계 표·구조 트리·폴링 커서 절 갱신
- [x] `make build`/`make test` (저장소 전체, 15개 모듈)
- [x] 실 봇 토큰으로 실제 채널(`C0AUU0HLL4X`) 폴링 검증 — 기존 `SLACK_CLI_BOT_TOKEN`을 그대로 재사용(스코프 충족 확인). 이미 보낸 테스트 메시지를 정확히 수집하고, 커서가 `ts`로 정상 저장되어 재폴링 시 중복이 없음을 확인. 스레드 답글(범위 밖)은 수집되지 않음도 확인
