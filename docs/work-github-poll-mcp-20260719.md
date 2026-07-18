# 작업 계획 — github-poll-mcp 신설 (2026-07-19)

## 배경

MCP 호스트(Claude Code 등)는 서버가 아니라 웹훅을 받을 수 없다 — `gitlab-webhook-mcp`/`dooray-webhook-mcp`처럼 수신 방식으로는 GitHub 이벤트를 감지할 수 없다는 뜻이다. 대신 `mariadb-poll-mcp`와 동일한 폴링 패턴을 GitHub에 적용한다: `pkg/eventmcp`(store/notify/scheduler.Manager/server)를 그대로 재사용하고, GitHub REST API 호출부만 새로 만든다.

**GitHub API는 직접 호출하지 않는다.** `gitlab-webhook-mcp`/`dooray-webhook-mcp`가 각자 `go-integrations-sdk/pkg/gitlab`·`pkg/dooray`를 경유하는 것과 동일하게, 이 서비스도 `go-integrations-sdk/pkg/github`(`v0.6.0` — `NewClient`/`ListIssues`/`ListPullRequests`/`ListWorkflowRuns` 등 제공)를 경유한다. `github-mcp`(기존 서비스)는 `github-cli` 서브프로세스를 감싸는 방식이라 이 SDK를 안 쓰지만, 이번 신설 서비스는 daemon형이라 `mariadb-poll-mcp`가 아니라 `gitlab-webhook-mcp`/`dooray-webhook-mcp` 쪽 의존 패턴(go-integrations-sdk)을 따른다.

**폴링용 since 필터를 SDK에 먼저 추가함(2026-07-19):** 착수 시점에 `ListIssuesInput`/`ListWorkflowRunsInput`이 시간 필터를 노출하지 않는다는 게 드러났다. 기반 라이브러리(`google/go-github`)는 이미 지원하고 있어 `go-integrations-sdk`(`pkg/github/v0.6.0`)에 `ListIssuesInput.Since`/`ListWorkflowRunsInput.Created`를 추가했다 — 상세는 `go-integrations-sdk`의 `docs/work-poll-since-filters-20260719.md` 참고. PR 목록만 GitHub REST API 자체에 시간 필터가 없어 예외.

설계 문서는 별도로 만들지 않는다(사용자 확인) — 결정 사항은 이 작업 계획과 커밋 로그로 충분하다는 판단. 구현 중 구조적으로 확정되는 내용이 있으면 `docs/event-mcp-design.md`에 반영 여부를 그때 다시 판단한다.

## 범위

- 신규 서비스 `services/github-poll-mcp` (Streamable HTTP 상시 daemon, 포트 `:8084` — `:8081`/`:8082`/`:8083`이 이미 쓰이는 중이라 다음 번호)
- `pkg/eventmcp`는 수정하지 않는다 — `scheduler.PollFunc`/`Manager`는 이미 도메인 무관으로 설계돼 있어(`docs/event-mcp-design.md` 참고) 그대로 재사용 가능해야 한다. 재사용이 안 되는 지점이 발견되면 그때 범위를 다시 논의한다.
- 이번 1차 범위는 **issues + pull_requests + workflow_runs** 3개 리소스 타입. 커밋/릴리즈 등은 범위 밖(필요해지면 후속 작업).

## 설정 형태 (초안 — `mariadb-poll-mcp/config.yaml.example` 패턴 준용)

```yaml
listen: ":8084"
db_path: "github-poll-mcp.db"
reload_interval: "10s"

targets:
  - id: "myorg/myrepo:issues"      # source/cursor key로 쓰임 — repo:resource 조합으로 고유성 확보
    owner: "myorg"
    repo: "myrepo"
    resource: "issues"              # issues | pull_requests | workflow_runs
    token_env: "GITHUB_POLL_TOKEN"  # config.yaml에 토큰 평문을 두지 않고 환경변수명만 참조
    poll_interval: "60s"
    event_type: "issue_changed"

  - id: "myorg/myrepo:pull_requests"
    owner: "myorg"
    repo: "myrepo"
    resource: "pull_requests"
    token_env: "GITHUB_POLL_TOKEN"
    poll_interval: "60s"
    event_type: "pr_changed"

  - id: "myorg/myrepo:workflow_runs"
    owner: "myorg"
    repo: "myrepo"
    resource: "workflow_runs"
    token_env: "GITHUB_POLL_TOKEN"
    poll_interval: "30s"
    event_type: "workflow_run_changed"
```

- `token_env` 방식을 쓰는 이유: `mariadb-poll-mcp`는 DSN(자격증명 포함)을 `config.yaml`에 평문으로 둔다(신뢰 경계가 "config.yaml 접근 가능한 운영자"라 허용). GitHub PAT도 같은 신뢰 경계면 평문 `token` 필드도 무방하지만, 여러 타겟이 같은 토큰을 공유하는 경우가 흔하고 토큰 로테이션 시 파일 여러 곳을 고칠 필요가 없도록 `token_env`(환경변수 참조)를 1차안으로 잡았다. `token` 평문 필드를 병행 지원할지는 구현 중 판단.
- 리소스 타입마다 별도 target(=별도 커서)으로 둔 이유: `scheduler.Target`/`PollFunc`가 "하나의 ID = 하나의 커서"를 전제하는 기존 설계를 그대로 재사용하기 위해서다. 한 target이 issues+PRs+workflow_runs를 동시에 반환하게 만들면 커서 하나로 세 종류의 "마지막으로 본 지점"을 표현해야 해서 복잡해진다.

## 변경 대상 (모듈/파일)

- `services/github-poll-mcp/go.mod` — `require`: `github.com/syakuis/pkg/eventmcp`(relative replace), `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/github v0.6.0`, `github.com/modelcontextprotocol/go-sdk`, `gopkg.in/yaml.v3`
- `services/github-poll-mcp/cmd/main.go` — `config.yaml` 로딩 + hot reload 감시 루프 (`mariadb-poll-mcp/cmd/main.go` 패턴 그대로)
- `services/github-poll-mcp/internal/config` — `config.yaml` 파싱/검증 (`targets[].resource`가 `issues`/`pull_requests`/`workflow_runs` 중 하나인지, `id` 중복 여부, `poll_interval`/`reload_interval` 파싱 가능 여부)
- `services/github-poll-mcp/internal/targets` — `config.Target` → `scheduler.Target` 변환 (`go-integrations-sdk/pkg/github.NewClient` 호출 + `poll.New` 조합)
- `services/github-poll-mcp/internal/poll` — 리소스 타입별 `PollFunc` 구현 (`issues.go`/`pull_requests.go`/`workflow_runs.go` 또는 리소스 분기 하나의 파일)
- `go.work`에 `./services/github-poll-mcp` 추가
- 루트 `Makefile`(모듈 순회 목록), `Procfile`(포트 `:8084`)에 등록
- `services/github-poll-mcp/config.yaml.example`, `services/github-poll-mcp/README.md` 신규
- 루트 `README.md` 서비스 표(19번째 줄 근처) 및 "이벤트 수집 서비스 실행" 섹션에 3번째 폴링/웹훅 서비스로 추가
- `docs/design.md`, `docs/event-mcp-design.md` — 서비스 목록·의존 그래프에 반영 (신규 설계 문서를 안 만드는 대신, 기존 이벤트 MCP 설계 문서의 "서비스" 목록/다이어그램 갱신 정도는 필요)

## 커서 전략 (확정)

리소스 타입별로 방식이 다르다 — SDK가 서버 사이드 필터를 지원하는지에 따라 갈린다.

| 리소스 | 방식 | 근거 |
|---|---|---|
| `issues` | 서버 사이드: `ListIssuesInput{Sort: "updated", Direction: "asc", Since: cursor.UpdatedAt}` | `pkg/github/v0.6.0`가 `Since` 지원 |
| `workflow_runs` | 서버 사이드: `ListWorkflowRunsInput{Created: ">=" + cursor.UpdatedAt.Format(time.RFC3339)}` | `pkg/github/v0.6.0`가 `Created`(qualifier 문법) 지원 |
| `pull_requests` | 클라이언트 사이드: `ListPullRequestsInput{Sort: "updated", Direction: "desc"}`로 받아 페이지를 넘기며 `UpdatedAt <= cursor`인 항목이 나오면 그 페이지에서 중단 | GitHub REST API 자체에 PR 목록 시간 필터가 없음(`pkg/github/README.md`에 명시된 한계) |

공통 tie-break: `mariadb-poll-mcp`의 `(timestamp, pk)` 복합 커서와 동일하게 `(updated_at, number)` 복합값을 커서로 저장한다 — `Since`/`Created`는 경계값을 포함(`>=`)하므로 동일 `updated_at`을 가진 항목을 다시 받을 수 있고, `number`로 이미 처리한 항목을 걸러낸다.

## 구현 중 확정해야 할 것

- **Rate limit 대응**: GitHub REST API는 인증 시 시간당 5000회 제한이 있다. `*github.Response`에 `Rate` 정보가 담겨오므로, `poll_interval` 하한을 두거나 응답의 `Rate.Remaining`을 로그로 남기는 정도가 1차 방어선이 될 수 있다 — 재시도/백오프까지 이번 범위에 넣을지는 구현 중 판단.
- **PAT 권한 범위**: `token_env`가 가리키는 PAT에 필요한 최소 scope(`repo` 또는 fine-grained `issues:read`/`pull_requests:read`/`actions:read`)는 README에 명시.

## 진행 상태

- [x] 작업 계획 수립
- [x] `services/github-poll-mcp` 모듈 스캐폴딩 (`go.mod`, `go.work` 등록)
- [x] `internal/config` — 파싱/검증
- [x] `internal/poll` — issues/pull_requests/workflow_runs `PollFunc` 구현 (SDK 경유, 커서 전략 확정 포함)
- [x] `internal/targets` — `scheduler.Target` 변환
- [x] `cmd/main.go` — hot reload 루프
- [x] `config.yaml.example`, `services/github-poll-mcp/README.md` 작성
- [x] 루트 `Makefile`/`Procfile`/`README.md`/`.gitlab-ci.yml` 반영 (task #11에서 3개 서비스 한 번에)
- [x] `docs/design.md`/`docs/event-mcp-design.md` 서비스 목록/다이어그램 갱신 (task #11)
- [x] `go build`/`go vet`/`go test` 클린 — `internal/config`/`internal/poll`(issues/pull_requests/workflow_runs, httptest 기반) 단위 테스트 작성 완료(사용자 확인, 2026-07-19)
- [ ] 실제 GitHub 저장소 대상으로 로컬 폴링 동작 검증 (`go run ./cmd` + `list_events`/`wait_for_event` 호출)
