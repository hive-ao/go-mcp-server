# 작업: MCP 서비스가 감싸는 CLI/SDK 버전이 최신인지 점검

## 배경

사용자가 "포함된 mcp-server 들이 최신으로 개발 사항이 포함되었는지 각 개발
프로젝트를 확인해라"라고 요청했다. `CLAUDE.local.md`의 "SDK → CLI → MCP"
순서 원칙에 따라, 이 저장소가 의존하는 4개 CLI(`go-gitlab-cli`/
`go-dooray-cli`/`go-git-cli`/`go-github-cli`)와 `go-integrations-sdk`
(`pkg/gitlab`/`pkg/github`/`pkg/dooray`)의 로컬 체크아웃을 각각 열어 최신
태그와 이 저장소의 버전 고정값을 비교했다.

## 증상 / 확인 결과

| 서비스 | 항목 | 고정 값 | 최신 릴리스 | 상태 |
|---|---|---|---|---|
| `gitlab-mcp` | `GITLAB_CLI_VERSION` | v0.3.1 | v0.3.1 | 최신 |
| `dooray-mcp` | `DOORAY_CLI_VERSION` | v0.2.0 | v0.2.0 | 최신 |
| `git-mcp` | `GIT_CLI_VERSION` | v0.1.0 | v0.1.0 | 최신 |
| `github-mcp` | `GITHUB_CLI_VERSION` | **v0.1.0** | v0.2.0 | **뒤처짐(버그)** |
| `gitlab-poll-mcp`/`gitlab-webhook-mcp` | `go.mod`의 `pkg/gitlab` | v0.9.0 | v0.11.1 | 뒤처짐 |
| `github-poll-mcp` | `go.mod`의 `pkg/github` | v0.6.0 | v0.7.0 | 뒤처짐 |
| `dooray-poll-mcp`/`dooray-webhook-mcp` | `go.mod`의 `pkg/dooray` | v0.3.0 | v0.6.0 | 뒤처짐 |

### github-mcp — 실제 버그로 확인

`services/github-mcp/internal/tools/run.go`는 이미 `run_rerun`/`run_cancel`/
`run_job_rerun`/`run_job_log` 툴을 구현하고 있다. 이 기능은 `go-github-cli`
**v0.2.0**에서 추가된 `run cancel/job/list/rerun/view` 서브커맨드에 의존하는데
`GITHUB_CLI_VERSION` 고정값은 여전히 v0.1.0이었다.

- 로컬 `~/.local/bin/github-cli`에는 이미 v0.2.0 이상이 수동 설치돼 있어
  (`changelog/20260722.md` "로컬 바이너리도 v0.2.0으로 재설치" 참고) 지금까지
  드러나지 않았다. 다만 그 changelog는 로컬 바이너리 재설치만 기록했고,
  `services/github-mcp/build.sh`가 신규 설치 시 참조하는 `GITHUB_CLI_VERSION`
  고정 파일 갱신이 함께 이뤄지지 않았다.
- `github-cli`가 없는 새 환경에서 `build.sh`를 실행하면 GitLab Package
  Registry에서 v0.1.0을 내려받는데, 이 버전엔 `run` 서브커맨드가 없어
  해당 4개 MCP 툴 호출이 그대로 실패한다.

### poll/webhook 서비스 — SDK 버전 지연

`gitlab-poll-mcp`/`gitlab-webhook-mcp`/`github-poll-mcp`/`dooray-poll-mcp`/
`dooray-webhook-mcp`는 폴링용 since 필터가 추가된 시점의 SDK 버전에 고정된
이후 갱신되지 않았다. 이후 SDK에 추가된 기능:

- `pkg/gitlab` v0.9.0→v0.11.1: 401/403 안내(`ExplainAPIError`), 담당자·
  리뷰어/마일스톤/전역 검색 확장, pipeline job 재시도·취소·로그 조회
- `pkg/github` v0.6.0→v0.7.0: pipeline/run job 재시도·취소·로그 조회
- `pkg/dooray` v0.3.0→v0.6.0: 부서(Department) Admin API 및 Member 필드 추가

poll/webhook 서비스는 조회·이벤트 파싱 중심이라 당장 깨지는 기능은 없지만,
에러 메시지 개선이나 신규 필드를 받지 못하고 있었다.

## 해결

1. `services/github-mcp/GITHUB_CLI_VERSION`을 `v0.2.0`으로 갱신.
2. 아래 5개 서비스의 `go.mod`에서 `go-integrations-sdk` 요구 버전을 최신
   태그로 올리고 `go mod tidy` 실행:
   - `dooray-poll-mcp`/`dooray-webhook-mcp`: `pkg/dooray` v0.3.0 → v0.6.0
   - `github-poll-mcp`: `pkg/github` v0.6.0 → v0.7.0
   - `gitlab-poll-mcp`/`gitlab-webhook-mcp`: `pkg/gitlab` v0.9.0 → v0.11.1
3. 6개 서비스(위 5개 + `github-mcp`) 모두 `go build ./...`/`go vet ./...`/
   `go test ./...` 클린 확인 — API breaking change 없음.

## 참고 (조치 보류)

- `go-dooray-cli`/`go-git-cli`는 각각 태그되지 않은 대형 커밋(업무 관리
  명령 확장 / 저장소 레지스트리 `repo add·remove·list` + `--baseDir`→
  `--path` 개명)이 HEAD에 있지만 아직 릴리스 태그가 없어 현재 고정값은
  정상이다. `go-git-cli`의 플래그 개명은 breaking change이므로, 태그가
  나오면 `git-mcp`가 `--baseDir`를 호출하는 곳이 있는지 다시 확인해야 한다.

## 완료 기준

- [x] 4개 CLI + `go-integrations-sdk` 로컬 체크아웃에서 태그 조회
- [x] `github-mcp`의 `GITHUB_CLI_VERSION` 갱신
- [x] poll/webhook 5개 서비스 `go.mod`/`go.sum` SDK 버전 갱신
- [x] 영향받은 6개 서비스 `go build`/`go vet`/`go test` 클린
- [x] `services/github-mcp/build.sh` 재실행 — `~/.local/bin/github-cli`는
      이미 v0.2.0 이상이라 다운로드는 건너뛰었고, `~/.local/bin/github-mcp`
      바이너리는 재빌드·재설치됨
- [x] `make build`/`make test`로 워크스페이스 12개 모듈 전체 재검증 — 클린
- [x] poll/webhook 5개 서비스는 `~/.local/bin`에 별도 설치본이 없고
      `Procfile`에서 `go run ./cmd`로 구동돼 `go.mod` 갱신이 다음 실행에
      바로 반영됨 — 추가 재설치 불필요
- [x] `go-mcp-server`(origin+github 미러)/`go-grafana-cli`(origin) push,
      `go-gitlab-cli` github 미러 동기화
