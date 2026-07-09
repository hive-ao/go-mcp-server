# dooray-webhook-mcp

Dooray 프로젝트 웹훅(업무 생성·태그 변경·워크플로 변경 등)을 수신해 정규화된 이벤트로 저장하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다.

기존 `dooray-mcp`(Claude Code 같은 AI 코딩 호스트를 위해 stdio로 세션마다 spawn되는 무상태 CLI 어댑터)와는 별개의 서비스다 — 이쪽은 Streamable HTTP로 상시 구동되며 `pkg/eventmcp`의 bbolt 저장소에 이벤트 히스토리를 영속화한다. 설계 배경은 [`../../docs/event-mcp-design.md`](../../docs/event-mcp-design.md) 참고.

## 동작 방식

- 페이로드 파싱은 `go-integrations-sdk/pkg/dooray`의 `ParseWebhook`을 그대로 쓴다 — 이 서비스는 Dooray 이벤트 타입을 직접 정의하지 않는다.
- **Dooray의 웹훅 등록 API(`CreateProjectHookInput`)엔 시크릿/서명 필드가 없다** — GitLab의 `X-Gitlab-Token` 같은 검증 수단이 없다. 그래서 이 서비스는 시크릿 헤더 대신 **추측 불가능한 랜덤 경로 세그먼트**(`webhook_path`)를 인증 수단으로 쓴다. `http.ServeMux`가 그 경로로만 라우팅하므로 별도의 검증 로직 없이 라우팅 자체가 게이트 역할을 한다.
- 웹훅 *등록*(Dooray 프로젝트에 이 서비스의 URL을 Hook으로 추가하는 것)은 이 서비스가 대신 해주지 않는다 — `go-integrations-sdk/pkg/dooray`의 `CreateProjectHook`을 사용하는 별도 스크립트나 `dooray-cli`로 수동 등록한다.

## 설정

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | 웹훅 수신 + Streamable HTTP MCP 엔드포인트 리슨 주소 (같은 포트) |
| `db_path` | 이벤트 로그를 저장할 bbolt 파일 경로 |
| `webhook_path` | 웹훅을 받을 경로. **반드시 기본값을 바꿔 충분히 긴 임의 문자열로 설정** — 이 경로 자체가 인증 수단이다 |
| `source` | 저장되는 이벤트의 `source` 값 |

## 실행

```bash
go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 `/mcp` 경로로 노출한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 수신 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- 웹훅 등록 자동화는 없다 — 위 "동작 방식" 참고.
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
