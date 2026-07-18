# 작업 계획 — gitlab-poll-mcp 신설 (2026-07-19)

## 배경

`docs/work-github-poll-mcp-20260719.md`와 동일한 이유(MCP 호스트가 서버가 아니라 웹훅을 받을 수 없음)로 GitHub 폴링 서비스를 계획한 데 이어, 사용자가 GitLab/Dooray도 같은 방식으로 폴링을 개발하기로 결정했다(2026-07-19). GitLab은 이미 `gitlab-webhook-mcp`(수신형, 별도 daemon)가 있지만, 이 저장소 밖에서 웹훅을 보낼 수 없는 네트워크 환경(방화벽으로 막힌 사내망 등)에서는 폴링이 유일한 대안이 된다 — 웹훅과 폴링을 같은 외부 시스템에 대해 병행 지원하는 것 자체는 `docs/event-mcp-design.md`의 "핵심 결정" 표에서 이미 예상한 시나리오다("같은 외부 시스템이 웹훅과 폴링을 동시에 쓰는 경우").

**GitLab API는 직접 호출하지 않는다.** `go-integrations-sdk/pkg/gitlab`(`v0.9.0` — `NewClient`/`ListIssues`/`ListMergeRequests` 등, `ListIssuesInput`/`ListMergeRequestsInput`에 폴링용 `UpdatedAfter` 필터 포함)를 경유한다. `ListIssuesInput.UpdatedAfter`/`ListMergeRequestsInput.UpdatedAfter`는 이번 세션에서 `go-mcp-server`의 요구로 `go-integrations-sdk`에 추가했다(`go-integrations-sdk/docs/work-poll-since-filters-20260719.md` 참고) — GitHub와 달리 별도 SDK 작업 없이 바로 시작할 수 있다.

설계 문서는 별도로 만들지 않는다 — `github-poll-mcp`와 동일한 판단(사용자 확인, 2026-07-19).

## 범위

- 신규 서비스 `services/gitlab-poll-mcp` (Streamable HTTP 상시 daemon, 포트 `:8085` — `:8081`~`:8084`가 이미 쓰이는 중이라 다음 번호)
- `pkg/eventmcp`는 수정하지 않는다 — `github-poll-mcp`와 동일한 이유(도메인 무관 설계 재사용).
- 1차 범위는 **issues + merge_requests** 2개 리소스 타입. `pipeline.go`(파이프라인)는 범위 밖 — `ListProjectPipelinesInput`에 `UpdatedAfter` 상당 필터가 없고(확인함, 2026-07-19), 이번 요청 범위에도 포함되지 않았다. 필요해지면 SDK 확장부터 다시 거쳐 후속 작업으로 추가한다.

## 설정 형태 (초안 — `github-poll-mcp`/`mariadb-poll-mcp` 패턴 준용)

```yaml
listen: ":8085"
db_path: "gitlab-poll-mcp.db"
reload_interval: "10s"

targets:
  - id: "group/project:issues"       # source/cursor key — project:resource 조합으로 고유성 확보
    host: "https://gitlab.frefins.link"
    project_path: "group/project"
    resource: "issues"                # issues | merge_requests
    token_env: "GITLAB_POLL_TOKEN"    # config.yaml에 토큰 평문을 두지 않고 환경변수명만 참조
    poll_interval: "60s"
    event_type: "issue_changed"

  - id: "group/project:merge_requests"
    host: "https://gitlab.frefins.link"
    project_path: "group/project"
    resource: "merge_requests"
    token_env: "GITLAB_POLL_TOKEN"
    poll_interval: "60s"
    event_type: "mr_changed"
```

- `host` 필드가 필요한 이유: `go-integrations-sdk/pkg/gitlab.NewClient(host, token, timeoutSeconds)`가 사내 GitLab(`gitlab.frefins.link`) 전용이라 host를 명시해야 한다 — `pkg/github`(공개 github.com 고정)와 다른 점이다.
- `token_env`/리소스별 target 분리 이유는 `github-poll-mcp` 계획과 동일 원칙.

## 커서 전략

| 리소스 | 방식 |
|---|---|
| `issues` | 서버 사이드: `ListIssuesInput{Sort: "asc", OrderBy: "updated_at", UpdatedAfter: &cursor.UpdatedAt}` |
| `merge_requests` | 서버 사이드: `ListMergeRequestsInput{Sort: "asc", OrderBy: "updated_at", UpdatedAfter: &cursor.UpdatedAt}` |

GitHub PR 목록과 달리 GitLab은 이슈·MR 둘 다 `updated_after`를 지원해 클라이언트 사이드 스캔이 필요 없다 — `github-poll-mcp`보다 단순하다. tie-break는 동일하게 `(updated_at, iid)` 복합 커서.

## 변경 대상 (모듈/파일)

- `services/gitlab-poll-mcp/go.mod` — `require`: `github.com/syakuis/pkg/eventmcp`(relative replace), `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab v0.9.0`, `github.com/modelcontextprotocol/go-sdk`, `gopkg.in/yaml.v3`
- `services/gitlab-poll-mcp/cmd/main.go` — hot reload 루프 (`mariadb-poll-mcp` 패턴)
- `services/gitlab-poll-mcp/internal/config` — 파싱/검증 (`resource`가 `issues`/`merge_requests` 중 하나인지, `id` 중복, 주기 파싱 가능 여부)
- `services/gitlab-poll-mcp/internal/targets` — `config.Target` → `scheduler.Target` 변환
- `services/gitlab-poll-mcp/internal/poll` — 리소스 타입별 `PollFunc`
- `go.work`, 루트 `Makefile`, `Procfile`(포트 `:8085`)에 등록
- `services/gitlab-poll-mcp/config.yaml.example`, `services/gitlab-poll-mcp/README.md` 신규
- 루트 `README.md`, `docs/event-mcp-design.md` 서비스 목록·다이어그램 갱신

## 구현 중 확정해야 할 것

- **Rate limit 대응**: GitLab도 인증 시 rate limit이 있다(플랜/설정에 따라 다름). `*gitlab.Response`에 `RateLimit` 유사 헤더가 담기는지 확인 후 `github-poll-mcp`와 동일 수준(하한 poll_interval, 로그)으로 대응.
- **PAT 권한 범위**: `token_env`가 가리키는 PAT에 필요한 최소 scope(`read_api`)를 README에 명시.

## 진행 상태

- [x] 작업 계획 수립
- [x] `services/gitlab-poll-mcp` 모듈 스캐폴딩 (`go.mod`, `go.work` 등록)
- [x] `internal/config` — 파싱/검증
- [x] `internal/poll` — issues/merge_requests `PollFunc` 구현
- [x] `internal/targets` — `scheduler.Target` 변환
- [x] `cmd/main.go` — hot reload 루프
- [x] `config.yaml.example`, `services/gitlab-poll-mcp/README.md` 작성
- [x] 루트 `Makefile`/`Procfile`/`README.md`/`.gitlab-ci.yml` 반영 (task #11)
- [x] `docs/design.md`/`docs/event-mcp-design.md` 서비스 목록/다이어그램 갱신 (task #11)
- [x] `go build`/`go vet`/`go test` 클린 — `internal/config`/`internal/poll`(issues/merge_requests, httptest 기반) 단위 테스트 작성 완료(사용자 확인, 2026-07-19)
- [ ] 실제 GitLab 프로젝트 대상으로 로컬 폴링 동작 검증
