# gitlab-webhook-mcp

GitLab 프로젝트 웹훅을 수신해 정규화된 이벤트로 저장하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다.

기존 `gitlab-mcp`(Claude Code 같은 AI 코딩 호스트를 위해 stdio로 세션마다 spawn되는 무상태 CLI 어댑터)와는 별개의 서비스다 — 이쪽은 Streamable HTTP로 상시 구동되며 `pkg/eventmcp`의 bbolt 저장소에 이벤트 히스토리를 영속화한다. 설계 배경은 [`../../docs/event-mcp-design.md`](../../docs/event-mcp-design.md) 참고.

## 동작 방식

- `X-Gitlab-Token` 헤더를 설정된 `secret`과 상수 시간 비교로 검증한다(`xanzy/go-gitlab`로 헤더만 읽음).
- 페이로드 파싱은 `go-integrations-sdk/pkg/gitlab`의 `ParseHook`을 거친다 — 내부적으로 `xanzy/go-gitlab`의 `ParseHook`을 그대로 위임하는 pass-through라 결과는 동일하지만, 미검증 웹훅 바이트를 타입으로 해석하는 지점을 이 서비스가 아니라 SDK 쪽으로 모은다. 이 서비스는 GitLab 이벤트 타입을 직접 정의하지 않는다. 검증을 통과한 원본 JSON 본문을 이벤트 `payload`에 그대로 저장하므로, 소비자가 특정 이벤트를 더 깊이 다루고 싶으면 `xanzy/go-gitlab`의 타입(`PushEvent`, `MergeEvent` 등)으로 직접 디코딩하면 된다.
- 웹훅 *등록*(GitLab 프로젝트에 이 서비스의 URL을 Webhook으로 추가하는 것)은 이 서비스가 대신 해주지 않는다 — GitLab 프로젝트 설정 화면이나 `gitlab-cli`/`go-integrations-sdk`의 `ApplyWebhooks`로 수동 등록한다.

## 설정

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | 웹훅 수신 + Streamable HTTP MCP 엔드포인트 리슨 주소 (같은 포트) |
| `db_path` | 이벤트 로그를 저장할 bbolt 파일 경로 |
| `webhook_path` | 웹훅을 받을 경로. GitLab 프로젝트 Webhook URL에 `http://<host><listen 포트><webhook_path>`를 등록 |
| `secret` | GitLab 웹훅의 Secret Token과 동일하게 설정 |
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
