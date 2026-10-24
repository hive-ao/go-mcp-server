# gitlab-mcp·github-mcp에 CI 설정·스케줄 도구 더하기

요구(사람, 2026-10-24 그대로): "개발하라고해라. 관련해서 github 도 없으면 해라고해라. 이건 되돌릴수있는 기능이다. 왜 구현하지 않았냐?"
넘겨받음: terraform-ephemeral-env 계획자 — 묶음 계획 `/Volumes/Develop/workspace/frefins/terraform-ephemeral-env/docs/tasks/20261022-move-from-devopsman.md` 「T1」.

## 조사 (2026-10-24)

- MCP 도구는 `pkg/climcp.RegisterCLITool`로 CLI 서브커맨드를 감싼다. 도구 이름은 CLI 경로를 `_`로 이은 것이다(`project archive` → `project_archive`, `run job rerun` → `run_job_rerun`).
- 삭제류는 `climcp.RegisterRefusedTool`로 서비스별 `internal/tools/delete.go`에 등록한다(`CLAUDE.md`).
- `register_test.go`는 가짜 CLI 셸 스크립트로 도구 목록·호출을 검사한다.
- 도구 목록은 `services/<svc>/README.md`의 「도구」 한 줄과 `docs/mcp-design.md`에 있다.
- origin/main 기준 핀: `GITLAB_CLI_VERSION` v0.6.1, `GITHUB_CLI_VERSION` v0.4.1. 공유 체크아웃 HEAD는 `feat/kafka-mcp-profile`(계획 문서 브랜치)이다.
- 선행 CLI 할일: go-gitlab-cli #9b9a85b0(스케줄·프로젝트 CI 설정), go-github-cli #720e7242(Actions 변수·워크플로 켜기/끄기·dispatch·Actions 권한). 둘 다 아직 착수 전이라 **CLI 명령 이름·플래그는 아직 없다.**

## 결정 (계획자 판단)

- 도구 이름과 입력은 **선행 CLI가 실제로 만든 명령 경로·플래그를 그대로 따른다** — 작업자가 CLI 브랜치를 빌드해 `--help`로 확인한다. 예상 이름(CLI가 다르게 만들면 CLI를 따른다):
  - gitlab: `pipeline_schedule_list`·`_view`·`_create`·`_update`·`_run`, `project_ci_view`·`project_ci_update`(또는 CLI가 `project update`에 CI 플래그를 더했으면 `project_update` 입력에 더한다).
  - github: `variable_list`·`_view`·`_create`·`_update`, `workflow_enable`·`workflow_disable`·`workflow_run`, `actions_permissions_view`·`_update`.
- 삭제(스케줄 삭제·변수 삭제)는 CLI에 명령이 생겨도 감싸지 않고 `RegisterRefusedTool`로 거부 도구를 둔다. 메시지에 "GitLab 프로젝트 › Build › Pipeline schedules" / "GitHub 저장소 › Settings › Secrets and variables › Actions"에서 사람이 지우라고 적는다.
- CLI가 만들지 않은 항목(이미 있었던 것·대상 아님으로 뺀 것)은 MCP에도 만들지 않고 할일 메모에 적는다.
- 코드는 origin/main 기준 새 브랜치에서 별도 worktree로 한다(gitlab `feat/gitlab-mcp-ci-settings`, github `feat/github-mcp-actions-settings`). 공유 체크아웃의 `feat/kafka-mcp-profile`을 건드리지 않는다. 커밋은 로컬까지만.
- `GITLAB_CLI_VERSION`·`GITHUB_CLI_VERSION` 올리기, push·PR·MCP 태그·카탈로그 설치는 **버전 올리기라 사람이 정한다** — 작업 범위 밖. CLI 릴리스가 나오면 계획자가 따로 묻는다(10-20 view archived와 같은 흐름).
- `docs/mcp-design.md` 도구 목록은 두 할일이 끝난 뒤 계획자가 고친다.

## GitLab — gitlab-mcp (#a643b56e)

소유 파일: `services/gitlab-mcp/internal/tools/schedule.go`(새), `project.go`, `delete.go`, `register.go`, `register_test.go`, `services/gitlab-mcp/README.md`, `CHANGELOG.md`, `changelog/<날짜>.md`

완료 기준:
- 선행 CLI가 만든 스케줄 목록·조회·생성·수정(cron·ref·inputs·변수)·지금 실행, 프로젝트 CI/CD 설정(`ci_pipeline_variables_minimum_override_role` 포함) 조회·수정이 MCP 도구로 있고, 스케줄 삭제는 거부 도구다.
- `register_test.go`가 새 도구의 목록 노출과 인자 전달을 검사하고 `go test ./...`·`go vet ./...`가 통과한다.
- README 도구 줄에 새 도구가 실린다.

## GitHub — github-mcp (#420ef305)

소유 파일: `services/github-mcp/internal/tools/variable.go`(새), `actions.go`(새, 권한), `workflow.go`, `delete.go`, `register.go`, `register_test.go`, `services/github-mcp/README.md`, `CHANGELOG.md`, `changelog/<날짜>.md`

완료 기준:
- 선행 CLI가 만든 Actions 저장소 변수 목록·조회·생성·수정, 워크플로 켜기·끄기·수동 실행(inputs 포함), Actions 권한 조회·수정이 MCP 도구로 있고, 변수 삭제는 거부 도구다.
- 테스트·README는 GitLab과 같다.

## 진행 상태

- [x] gitlab-mcp — #a643b56e, b79cb69(로컬 브랜치 feat/gitlab-mcp-ci-settings, worktree /Volumes/Develop/workspace/devtools/.wt-gitlab-ci), 83→91개. CLI e3fd79e(go-gitlab-cli feat/pipeline-create) 기준
- [x] github-mcp — #420ef305, 6a7abd5(로컬 브랜치 feat/github-mcp-actions-settings), 45→54개. CLI 68d7859 기준 — 실제 이름은 `variable list/get/set`(upsert)·`actions permission`
- [x] 릴리스 — 완료 10-24: MCP v0.9.0(PR #22 a29e011, run 40065454164, #2db60fbb), 카탈로그 gitlab·github v0.9.0 설치(CLI v0.7.0·v0.5.0), E9 알림(#2db60fbb 스레드). 남은 것: worktree .wt-release-ci·.wt-gitlab-ci 정리(사람). 순서: SDK ArchiveProject 태그 → gitlab-cli·github-cli 릴리스(그 저장소 계획자) → 두 브랜치 PR에 `GITLAB_CLI_VERSION`·`GITHUB_CLI_VERSION` 올림 → MCP 태그 → 카탈로그 설치 → terraform-ephemeral-env E9 보류 두 건
- [x] `docs/mcp-design.md` 도구 표 — 계획자
- [x] 스케줄 변수 떼기(`pipeline schedule update --unset-var KEY`(여러 번, go-gitlab-cli 계획자 확정)) — terraform-ephemeral-env 계획자 요청(10-24, #9b9a85b0 스레드). 판단: 삭제 정책 대상 아님 → `pipeline_schedule_update` 입력으로 감싼다. go-gitlab-cli 할일 id가 오면 선행으로 걸어 MCP 할일을 올린다
- 릴리스 할일: CLI #987a99b9(gitlab-cli, v0.7.0 완료 10-24·run 40064936141)·#a561074e(github-cli, v0.5.0 완료 10-24) 넘김 → MCP v0.9.0 #653fdd6c(결정 8a201f63 승인). 설치·E9 알림은 계획자
- 스케줄 변수 떼기: CLI #c6c6af04 완료(54bc2eb) → MCP #7c39e607 완료(f9e2cb9, feat/gitlab-mcp-ci-settings). MCP 릴리스는 #2db60fbb로 재등록(선행에 #7c39e607 추가, 구 #653fdd6c 중단)
