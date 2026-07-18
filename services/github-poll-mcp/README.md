# github-poll-mcp

GitHub 저장소를 주기적으로 폴링해 이슈·PR·워크플로우 실행 변경을 이벤트로 수집하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다. `mariadb-poll-mcp`와 같은 구조(`pkg/eventmcp` 공유)를 쓴다.

MCP 호스트(Claude Code 등)는 서버가 아니라 웹훅을 받을 수 없어, `gitlab-webhook-mcp`/`dooray-webhook-mcp`(수신형)와 달리 이 서비스는 폴링으로 GitHub 변경을 감지한다. 배경은 [`../../docs/work-github-poll-mcp-20260719.md`](../../docs/work-github-poll-mcp-20260719.md) 참고.

GitHub API는 직접 호출하지 않고 [`go-integrations-sdk/pkg/github`](https://gitlab.frefins.link/sk.choi/go-integrations-sdk)를 경유한다.

## 동작 방식

- 타겟은 `owner`/`repo`/`resource`(issues/pull_requests/workflow_runs) 조합으로 등록한다 — 리소스 타입마다 별도 target(=별도 커서)이다. 같은 저장소를 여러 리소스로 폴링하려면 target을 리소스 개수만큼 추가한다.
- 리소스 타입별로 커서 전략이 다르다(모두 GitHub API 자체의 제약에 따른 결과):
  - `issues`: 서버 사이드 `since` 필터(`sdkgithub.ListIssuesInput.Since`)로 커서 이후 항목만 조회
  - `workflow_runs`: 서버 사이드 `created` qualifier 필터(`sdkgithub.ListWorkflowRunsInput.Created`)로 조회. **주의: 이 필터는 실행의 생성 시각 기준이지 마지막 갱신 시각이 아니다** — GitHub REST API 자체에 워크플로우 실행의 갱신 시각 필터가 없다. 생성된 지 오래된 실행이 뒤늦게 상태 변경되면 놓칠 수 있다.
  - `pull_requests`: 서버 사이드 시간 필터가 없다(GitHub REST API 자체 제약). `Sort:"updated", Direction:"desc"`로 받아 커서 이전 항목이 나올 때까지 페이지를 스캔한다 — 안정 상태에서는 대개 1페이지로 끝나지만, 첫 폴링(커서 없음)은 저장소의 PR 히스토리 전체를 한 번 스캔한다.
- 세 리소스 모두 커서는 `(시각, 숫자 ID)` 복합값이다 — 동일 시각에 여러 항목이 걸려도 놓치지 않는다.

## 설정

`config.yaml.example`을 `config.yaml`로 복사해 값을 채운다.

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | Streamable HTTP MCP 엔드포인트 리슨 주소 (기본 `:8084`) |
| `db_path` | 이벤트 로그/커서를 저장할 bbolt 파일 경로 |
| `reload_interval` | `config.yaml` 변경 감지 주기 (기본 `"10s"`) |
| `targets[].id` | 타겟 식별자 (고유해야 함, 이벤트 `source` 값으로도 쓰임) — 관례상 `owner/repo:resource` |
| `targets[].owner` / `targets[].repo` | GitHub 저장소 |
| `targets[].resource` | `issues` \| `pull_requests` \| `workflow_runs` |
| `targets[].token_env` | GitHub PAT를 담은 환경변수 이름 (토큰 값 자체는 `config.yaml`에 두지 않음) |
| `targets[].poll_interval` | 폴링 주기 (`time.ParseDuration` 형식, 기본 `"60s"`) |
| `targets[].event_type` | 저장되는 이벤트의 `type` 값 (기본 `"<resource>_changed"`) |

`targets[].token_env`가 가리키는 환경변수에는 최소 다음 권한의 GitHub PAT가 필요하다: 클래식 PAT라면 `repo`(private 저장소) 또는 `public_repo`(public만), fine-grained PAT라면 대상 저장소의 Issues/Pull requests/Actions 읽기 권한.

## 실행

```bash
GITHUB_POLL_TOKEN=ghp_xxx go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다 — 이 경우 `GITHUB_POLL_TOKEN`은 실행 전에 export해두거나 `.env`로 전달한다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 그대로 노출한다. 모든 타겟의 이벤트가 하나의 스토어에 쌓이므로, 여러 타겟을 등록했다면 `event.source` 필드로 어느 타겟에서 온 이벤트인지 구분한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 폴링 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- `list_events`는 타겟(=`source`)별 필터를 지원하지 않는다 — `mariadb-poll-mcp`와 동일한 한계.
- GitHub REST API rate limit(인증 시 시간당 5000회) 대응은 없다 — `poll_interval`을 너무 짧게 잡거나 대상 저장소·타겟 수가 많으면 소진될 수 있다. 재시도/백오프는 미구현.
- `pull_requests` 첫 폴링은 저장소의 PR 히스토리 전체를 스캔한다(위 "동작 방식" 참고) — PR이 매우 많은 저장소는 초기 구동이 오래 걸릴 수 있다.
- `workflow_runs`는 생성 시각 기준 필터만 가능해, 오래전에 생성된 실행의 뒤늦은 상태 변경을 놓칠 수 있다(위 "동작 방식" 참고).
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
