# gitlab-poll-mcp

GitLab 프로젝트를 주기적으로 폴링해 이슈·MR 변경을 이벤트로 수집하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다. `mariadb-poll-mcp`/`github-poll-mcp`와 같은 구조(`pkg/eventmcp` 공유)를 쓴다.

`gitlab-webhook-mcp`(수신형)가 이미 있지만, 웹훅을 받을 수 없는 네트워크 환경(MCP 호스트가 서버가 아니거나, 방화벽으로 막힌 사내망 등)에서는 폴링이 대안이 된다. 배경은 [`../../docs/work-gitlab-poll-mcp-20260719.md`](../../docs/work-gitlab-poll-mcp-20260719.md) 참고.

GitLab API는 직접 호출하지 않고 [`go-integrations-sdk/pkg/gitlab`](https://gitlab.frefins.link/sk.choi/go-integrations-sdk)를 경유한다.

## 동작 방식

- 타겟은 `host`/`project_path`/`resource`(issues/merge_requests) 조합으로 등록한다 — 리소스 타입마다 별도 target(=별도 커서)이다. 같은 프로젝트를 두 리소스 모두 폴링하려면 target을 2개 등록한다.
- 두 리소스 모두 GitLab의 서버 사이드 `updated_after` 필터(`sdkgitlab.ListIssuesInput`/`ListMergeRequestsInput`의 `UpdatedAfter`)로 커서 이후 항목만 조회한다 — `github-poll-mcp`의 `pull_requests`와 달리 클라이언트 사이드 스캔이 필요 없다(GitLab REST API가 이슈·MR 목록 모두 `updated_after`를 지원하기 때문).
- 커서는 `(updated_at, iid)` 복합값이다 — 동일 시각에 여러 항목이 걸려도 놓치지 않는다.

## 설정

`config.yaml.example`을 `config.yaml`로 복사해 값을 채운다.

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | Streamable HTTP MCP 엔드포인트 리슨 주소 (기본 `:8085`) |
| `db_path` | 이벤트 로그/커서를 저장할 bbolt 파일 경로 |
| `reload_interval` | `config.yaml` 변경 감지 주기 (기본 `"10s"`) |
| `targets[].id` | 타겟 식별자 (고유해야 함, 이벤트 `source` 값으로도 쓰임) — 관례상 `project_path:resource` |
| `targets[].host` | GitLab 인스턴스 URL (사내 GitLab 전용, 예: `https://gitlab.frefins.link`) |
| `targets[].project_path` | `group/project` 형식의 프로젝트 경로 |
| `targets[].resource` | `issues` \| `merge_requests` |
| `targets[].token_env` | GitLab PAT를 담은 환경변수 이름 (토큰 값 자체는 `config.yaml`에 두지 않음) |
| `targets[].poll_interval` | 폴링 주기 (`time.ParseDuration` 형식, 기본 `"60s"`) |
| `targets[].event_type` | 저장되는 이벤트의 `type` 값 (기본 `"<resource>_changed"`) |

`targets[].token_env`가 가리키는 환경변수에는 최소 `read_api` scope의 GitLab PAT가 필요하다.

## 실행

```bash
GITLAB_POLL_TOKEN=glpat-xxx go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다 — 이 경우 `GITLAB_POLL_TOKEN`은 실행 전에 export해두거나 `.env`로 전달한다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 그대로 노출한다. 모든 타겟의 이벤트가 하나의 스토어에 쌓이므로, 여러 타겟을 등록했다면 `event.source` 필드로 어느 타겟에서 온 이벤트인지 구분한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 폴링 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- `list_events`는 타겟(=`source`)별 필터를 지원하지 않는다 — `mariadb-poll-mcp`/`github-poll-mcp`와 동일한 한계.
- GitLab rate limit 대응은 없다 — `poll_interval`을 너무 짧게 잡거나 대상 프로젝트·타겟 수가 많으면 소진될 수 있다. 재시도/백오프는 미구현.
- `pipeline.go`(파이프라인) 폴링은 범위 밖 — `go-integrations-sdk/pkg/gitlab`의 `ListProjectPipelinesInput`에 시간 필터가 없어, 필요해지면 SDK 확장부터 다시 거쳐야 한다.
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
