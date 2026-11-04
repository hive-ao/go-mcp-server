# slack-poll-mcp

Slack 채널을 주기적으로 폴링해 새 메시지를 이벤트로 수집하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다. 다른 이벤트 수집 서비스와 `pkg/eventmcp`를 공유한다.

MCP 호스트(Claude Code 등)는 서버가 아니라 웹훅을 받을 수 없다. Slack에는 이 문제를 위한 전용 메커니즘(Socket Mode)이 있지만, `gitlab-webhook-mcp`/`dooray-webhook-mcp`(수신형)와 `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`(폴링형)가 이미 갖춘 균일한 MCP tool 표면(`pkg/eventmcp`)을 그대로 재사용하기 위해 이 서비스도 폴링을 택했다. 배경은 [`../../docs/work-slack-poll-mcp-20260823.md`](../../docs/work-slack-poll-mcp-20260823.md) 참고.

Slack API는 직접 호출하지 않고 [`go-integrations-sdk/pkg/slack`](https://github.com/hive-ao/go-integrations-sdk)를 경유한다.

## 동작 방식

- 타겟은 `channel_id` 하나로 등록한다 — 채널마다 별도 target(=별도 커서)이다. 여러 채널을 폴링하려면 target을 채널 개수만큼 추가한다.
- 채널 최상위 메시지만 폴링한다. 스레드 답글은 범위 밖이다(필요해지면 후속 작업).
- 서버 사이드 `Oldest` 필터(`sdkslack.ListMessagesSince`)로 커서 이후 메시지만 조회한다 — Slack의 `conversations.history`가 이미 지원하는 필터라 GitHub PR 목록처럼 클라이언트 사이드로 전체를 스캔할 필요가 없다.
- 커서는 마지막으로 본 메시지의 `ts` 문자열 하나다. GitHub 폴링처럼 `(시각, 숫자 ID)` 복합 인코딩이 필요 없다 — Slack의 `ts`는 채널 내에서 이미 유일하고 고정 자릿수 십진 문자열이라 사전식 비교가 시간 비교와 일치하기 때문이다.

## 설정

`config.yaml.example`을 `config.yaml`로 복사해 값을 채운다.

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | Streamable HTTP MCP 엔드포인트 리슨 주소 (기본 `:8087`) |
| `db_path` | 이벤트 로그/커서를 저장할 bbolt 파일 경로 |
| `reload_interval` | `config.yaml` 변경 감지 주기 (기본 `"10s"`) |
| `targets[].id` | 타겟 식별자 (고유해야 함, 이벤트 `source` 값으로도 쓰임) — 관례상 `channel_id`와 동일하게 둔다 |
| `targets[].channel_id` | 폴링할 Slack 채널 ID |
| `targets[].token_env` | Slack 봇 토큰(`xoxb-`)을 담은 환경변수 이름 (토큰 값 자체는 `config.yaml`에 두지 않음) |
| `targets[].poll_interval` | 폴링 주기 (`time.ParseDuration` 형식, 기본 `"30s"`) |
| `targets[].event_type` | 저장되는 이벤트의 `type` 값 (기본 `"message_received"`) |

`targets[].token_env`가 가리키는 환경변수에는 다음 스코프의 봇 토큰이 필요하다: `channels:read`, `groups:read`, `channels:history`, `groups:history`(발급 절차는 [`go-platform-cli/cli/slack/README.md`](https://github.com/hive-ao/go-platform-cli/blob/main/cli/slack/README.md)의 "Slack 봇 토큰 발급" 참고 — 쓰기 스코프는 폴링에 불필요). 비공개 채널을 폴링하려면 봇을 그 채널에 미리 초대해야 한다.

## 실행

```bash
SLACK_POLL_BOT_TOKEN=xoxb-xxx go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다 — 이 경우 `SLACK_POLL_BOT_TOKEN`은 실행 전에 export해두거나 `.env`로 전달한다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 그대로 노출한다. 모든 타겟의 이벤트가 하나의 스토어에 쌓이므로, 여러 채널을 등록했다면 `event.source` 필드로 어느 채널에서 온 이벤트인지 구분한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 폴링 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- `list_events`는 타겟(=`source`)별 필터를 지원하지 않는다.
- Slack Web API rate limit 대응은 없다 — `poll_interval`을 너무 짧게 잡거나 채널 수가 많으면 소진될 수 있다. 재시도/백오프는 미구현.
- 최초 폴링(커서 없음)은 채널 히스토리 전체를 한 번에 가져온다 — 대화가 오래된 채널은 첫 tick이 느릴 수 있다.
- 스레드 답글은 폴링하지 않는다 — 최상위 채널 메시지만 이벤트가 된다.
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
