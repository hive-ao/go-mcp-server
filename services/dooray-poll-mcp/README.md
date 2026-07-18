# dooray-poll-mcp

Dooray 프로젝트를 주기적으로 폴링해 업무(post/task) 변경을 이벤트로 수집하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다. `mariadb-poll-mcp`/`github-poll-mcp`/`gitlab-poll-mcp`와 같은 구조(`pkg/eventmcp` 공유)를 쓴다.

`dooray-webhook-mcp`(수신형)가 이미 있지만, 웹훅을 받을 수 없는 네트워크 환경에서는 폴링이 대안이 된다. 배경은 [`../../docs/work-dooray-poll-mcp-20260719.md`](../../docs/work-dooray-poll-mcp-20260719.md) 참고.

Dooray API는 직접 호출하지 않고 [`go-integrations-sdk/pkg/dooray`](https://gitlab.frefins.link/sk.choi/go-integrations-sdk)(`Client.FetchTasks`)를 경유한다.

## 동작 방식

- Dooray는 GitHub/GitLab과 달리 이슈/PR 같은 리소스 구분이 없다 — target 하나 = 프로젝트 하나(업무 전체)다.
- 매 폴링마다 Dooray REST API가 문서화한 `updatedAt` 범위 필터(`<커서>~<현재 시각>`, ISO8601)와 `order=postUpdatedAt`로 요청해 커서 이후 항목만 서버 사이드로 받는다 — GitHub PR 목록처럼 클라이언트 사이드 스캔이 필요한 예외가 없다.
- 커서는 `(updated_at, 업무번호)` 복합값이다 — 업무번호는 `Task.PostNumber`("DEV/42" 형식)의 숫자 부분을 쓴다. 동일 시각에 여러 업무가 걸려도 놓치지 않는다.

## 설정

`config.yaml.example`을 `config.yaml`로 복사해 값을 채운다.

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | Streamable HTTP MCP 엔드포인트 리슨 주소 (기본 `:8086`) |
| `db_path` | 이벤트 로그/커서를 저장할 bbolt 파일 경로 |
| `reload_interval` | `config.yaml` 변경 감지 주기 (기본 `"10s"`) |
| `targets[].id` | 타겟 식별자 (고유해야 함, 이벤트 `source` 값으로도 쓰임) — 보통 프로젝트 코드 |
| `targets[].host` | Dooray API 호스트 (예: `https://api.dooray.com`) |
| `targets[].project_id` | Dooray 프로젝트 ID |
| `targets[].token_env` | Dooray API 토큰을 담은 환경변수 이름 (토큰 값 자체는 `config.yaml`에 두지 않음) |
| `targets[].poll_interval` | 폴링 주기 (`time.ParseDuration` 형식, 기본 `"60s"`) |
| `targets[].event_type` | 저장되는 이벤트의 `type` 값 (기본 `"post_changed"`) |

## 실행

```bash
DOORAY_POLL_TOKEN=xxx go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다 — 이 경우 `DOORAY_POLL_TOKEN`은 실행 전에 export해두거나 `.env`로 전달한다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 그대로 노출한다. 여러 타겟(프로젝트)을 등록했다면 `event.source` 필드로 어느 프로젝트에서 온 이벤트인지 구분한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 폴링 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- `list_events`는 타겟(=`source`)별 필터를 지원하지 않는다 — 다른 폴링 서비스와 동일한 한계.
- Dooray API rate limit 대응은 없다 — 재시도/백오프는 미구현.
- 프로젝트 코드(`project_code`)가 아니라 프로젝트 ID(`project_id`)를 직접 적어야 한다 — `FindProject(code)`로 코드→ID 변환은 가능하지만, 시작할 때마다 재조회하느니 운영자가 ID를 직접 적는 편을 1차안으로 채택했다.
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
