# 작업 계획 — dooray-poll-mcp 신설 (2026-07-19)

## 배경

`docs/work-github-poll-mcp-20260719.md`/`docs/work-gitlab-poll-mcp-20260719.md`와 동일한 목적으로, Dooray도 폴링 서비스를 신설한다(사용자 확인, 2026-07-19). `dooray-webhook-mcp`(수신형)가 이미 있지만, GitLab과 마찬가지로 웹훅을 받을 수 없는 환경에서는 폴링이 대안이 된다.

**Dooray API는 직접 호출하지 않는다.** `go-integrations-sdk/pkg/dooray`(`v0.3.0`)의 `Client.FetchTasks(projectID string, params url.Values) ([]Task, int, error)`를 경유한다. `Task`는 이미 `UpdatedAt time.Time` 필드를 포함하는 구조화된 타입이라(`task.go`), `ListPosts`(CLI 표시용, `PostSummary`에 `UpdatedAt` 없음)가 아니라 `FetchTasks`를 쓴다.

**SDK 확장이 필요 없다** — GitHub/GitLab과 달리 `FetchTasks`가 이미 임의 쿼리 파라미터(`url.Values`)를 그대로 전달하는 구조라, Dooray REST API가 문서화한 `updatedAt` 필터를 SDK 수정 없이 바로 쓸 수 있다. Dooray API 문서(`go-integrations-sdk/docs/dooray-api/dooray-api-formatted.md`, `GET /project/v1/projects/{project-id}/posts` 절) 확인 결과:

```
updatedAt={DATE_PATTERN}   # 업데이트 기준 필터
{DATE_PATTERN} 예: 2021-01-01T00:00:00+09:00~2021-01-10T00:00:00+09:00   (ISO8601 범위, ~로 구분)
order=postUpdatedAt        # 업데이트 기준 오름차순 정렬 (역순은 -postUpdatedAt)
```

즉 매 폴링마다 `updatedAt=<cursor>~<now>`(닫힌 범위) + `order=postUpdatedAt`로 요청하면 서버 사이드로 커서 이후 항목만 받을 수 있다 — GitHub PR 목록처럼 클라이언트 사이드 스캔이 필요한 예외가 없다.

설계 문서는 별도로 만들지 않는다 — 앞의 두 계획과 동일 판단.

## 범위

- 신규 서비스 `services/dooray-poll-mcp` (Streamable HTTP 상시 daemon, 포트 `:8086` — `:8081`~`:8085`가 이미 쓰이는 중이라 다음 번호)
- `pkg/eventmcp`는 수정하지 않는다.
- 1차 범위는 **업무(post/task) 1개 리소스**만 — Dooray는 GitHub/GitLab과 달리 "이슈 vs PR" 같은 리소스 종류 구분이 없고 업무(post) 하나가 핵심 단위다. 위키·댓글 폴링은 범위 밖(필요해지면 후속 작업).

## 설정 형태 (초안)

```yaml
listen: ":8086"
db_path: "dooray-poll-mcp.db"
reload_interval: "10s"

targets:
  - id: "DEV"                        # 프로젝트 코드 — source/cursor key로 사용
    host: "https://api.dooray.com"
    project_id: "1234567890123"      # Dooray 프로젝트 ID (project_code로 찾는 helper는 구현 중 검토)
    token_env: "DOORAY_POLL_TOKEN"   # config.yaml에 토큰 평문을 두지 않고 환경변수명만 참조
    poll_interval: "60s"
    event_type: "post_changed"

  # 프로젝트를 더 추가하려면 항목을 복사해 id/project_id만 바꾼다.
```

- 리소스 종류가 하나뿐이라 `github-poll-mcp`/`gitlab-poll-mcp`처럼 target을 `project:resource`로 쪼갤 필요가 없다 — target 하나 = 프로젝트 하나.
- `project_id` vs `project_code`: `pkg/dooray.Client.FindProject(code)`로 code→ID 변환이 가능하지만, 시작할 때마다 매핑을 다시 조회하느니 운영자가 `config.yaml`에 ID를 직접 적는 편이 단순하다(`mariadb-poll-mcp`가 DSN을 그대로 적는 것과 같은 결)는 게 1차안이다 — 구현 중 `project_code`로도 지정 가능하게 열어둘지 판단.

## 커서 전략

- `FetchTasks(projectID, url.Values{"updatedAt": {cursor.Format(iso) + "~" + time.Now().Format(iso)}, "order": {"postUpdatedAt"}, "size": {"100"}, "page": {...}})` — 닫힌 범위라 상한을 매 폴링 시각(`time.Now()`)으로 채운다.
- `totalCount`가 `size`보다 크면 `page`를 늘려가며 전부 수집(같은 tick 안에서 페이지 순회) — `mariadb-poll-mcp`가 `LIMIT`으로 배치를 제한하는 것과 달리, Dooray 쪽은 닫힌 시간 범위 안의 전체 항목을 한 tick에 다 가져오는 방식이 더 단순하다(범위가 유한하므로 무한 루프 위험 없음).
- tie-break: `(updated_at, number)` 복합 커서 — `updatedAt` 범위가 경계값을 포함하므로 동일 시각 항목 중복 수신 가능성에 대비.

## 변경 대상 (모듈/파일)

- `services/dooray-poll-mcp/go.mod` — `require`: `github.com/syakuis/pkg/eventmcp`(relative replace), `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray v0.3.0`, `github.com/modelcontextprotocol/go-sdk`, `gopkg.in/yaml.v3`
- `services/dooray-poll-mcp/cmd/main.go` — hot reload 루프
- `services/dooray-poll-mcp/internal/config` — 파싱/검증
- `services/dooray-poll-mcp/internal/targets` — `config.Target` → `scheduler.Target` 변환
- `services/dooray-poll-mcp/internal/poll` — `PollFunc` 구현 (`updatedAt` 범위 쿼리 + 페이지 순회)
- `go.work`, 루트 `Makefile`, `Procfile`(포트 `:8086`)에 등록
- `services/dooray-poll-mcp/config.yaml.example`, `services/dooray-poll-mcp/README.md` 신규
- 루트 `README.md`, `docs/event-mcp-design.md` 서비스 목록·다이어그램 갱신

## 구현 중 확정해야 할 것

- **토큰 종류**: Dooray는 일반 API 토큰(`dooray.New(host, token)`)으로 충분한지, Admin 토큰이 필요한지 확인 — `FetchTasks`는 일반 `Client` 메서드라 일반 토큰으로 충분할 것으로 보임(구현 시 재확인).
- **`project_id` vs `project_code`**: 위 "설정 형태" 참고, 구현 중 확정.

## 진행 상태

- [x] 작업 계획 수립
- [x] `services/dooray-poll-mcp` 모듈 스캐폴딩 (`go.mod`, `go.work` 등록)
- [x] `internal/config` — 파싱/검증
- [x] `internal/poll` — `PollFunc` 구현
- [x] `internal/targets` — `scheduler.Target` 변환
- [x] `cmd/main.go` — hot reload 루프
- [x] `config.yaml.example`, `services/dooray-poll-mcp/README.md` 작성
- [x] 루트 `Makefile`/`Procfile`/`README.md`/`.gitlab-ci.yml` 반영 (task #11)
- [x] `docs/design.md`/`docs/event-mcp-design.md` 서비스 목록/다이어그램 갱신 (task #11)
- [x] `go build`/`go vet`/`go test` 클린 — `internal/config`/`internal/poll`(tasks, httptest 기반) 단위 테스트 작성 완료(사용자 확인, 2026-07-19)
- [ ] 실제 Dooray 프로젝트 대상으로 로컬 폴링 동작 검증
