# gitlab-mcp에 프로젝트 트리거·CI 변수 도구 더하기

요구(사람 10-26, go-devopsman 계획자 → go-gitlab-cli 계획자 전달 그대로): devops-terraform에 트리거 토큰을 만들고 CI 변수 `EPH_NOTIFY_URL`·`EPH_NOTIFY_TOKEN`을 등록하는 일을 「너가해라.」 — 「같은 기능을 MCP 도구로도 노출(지금 mr_create 등과 같은 방식)」.
넘겨받음: 원문 #056c7a18 (선행 go-gitlab-cli #7d57513b 완료). CLI 계획 `/Volumes/Develop/workspace/devtools/go-gitlab-cli/docs/work-20261026-project-trigger-variable.md` 「결정」.

## 조사 (2026-10-26)

- CLI 명령은 go-gitlab-cli 브랜치 `feat/project-trigger-variable`의 77d896a에 있다. 태그는 아직 v0.7.0까지 — v0.8.0은 그 저장소 계획자가 사람 승인으로 낸다.
  - `project trigger list <project>` — 토큰은 뒤 4자리만.
  - `project trigger create <project> --description <d> [--out <파일>]` — `--agent` 모드에서는 `--out`이 없으면 API 호출 전에 오류. 파일은 0600, 이미 있으면 오류.
  - `project variable list <project>` — 값 없이 키·type·protected·masked·raw·scope.
  - `project variable set <project> <KEY> (--value <v> | --value-file <파일|->)` + `--protected`·`--masked`·`--raw`·`--type env_var|file`·`--environment-scope`(기본 `*`). 있으면 고치고 없으면 만든다. 출력에 값 없음.
  - 삭제 명령은 없다.
- MCP는 `pkg/climcp.Run`으로 `--agent --json`을 붙여 부른다 — 트리거 생성은 `--out` 없이는 돌지 않는다. 표준 입력은 넘기지 않는다.
- origin/main 핀 `GITLAB_CLI_VERSION` v0.7.0. 공유 체크아웃 HEAD는 `feat/kafka-mcp-profile`(계획 문서 브랜치).
- 패턴: 10-24 `docs/tasks/20261024-ci-settings-tools.md` — 도구 이름은 CLI 경로를 `_`로 잇고, `register_test.go`가 가짜 CLI로 목록·인자를 검사한다.

## 결정 (계획자 판단)

- 도구 넷: `project_trigger_list`·`project_trigger_create`·`project_variable_list`·`project_variable_set`. 입력·플래그 이름은 CLI `--help`를 그대로 따른다.
- `project_trigger_create`는 `out`을 **필수 입력**으로 둔다 — 토큰이 MCP 응답(=대화)에 실리지 않게. 도구 설명에 "토큰은 out 파일에만 쓰인다, 이미 있는 파일이면 실패한다"를 적는다.
- `project_variable_set`은 `value`·`value_file` 중 정확히 하나. 설명에 "시크릿 값은 대화에 남지 않게 `value_file`을 쓴다"를 적는다. `value_file`에 `-`(표준 입력)는 MCP가 stdin을 넘기지 않으므로 받지 않는다(도구에서 거절하거나 설명에 금지로 적는다 — 작업자가 고른다).
- 삭제: CLI에 없지만 거부 도구 `project_variable_delete`·`project_trigger_delete`를 `delete.go`에 `RegisterRefusedTool`로 둔다 — AI가 우회하지 않게(`CLAUDE.md`). 메시지: GitLab 프로젝트 › Settings › CI/CD › Variables / Pipeline trigger tokens에서 사람이 지운다.
- 코드는 origin/main 기준 새 브랜치 `feat/gitlab-mcp-trigger-variable`를 별도 worktree에서 한다. 공유 체크아웃의 `feat/kafka-mcp-profile`을 건드리지 않는다. 커밋은 로컬까지.
- `GITLAB_CLI_VERSION`을 v0.8.0으로 올리기·push·PR·MCP 태그·카탈로그 설치는 **버전 올리기라 사람이 정한다** — 이 할일 범위 밖. gitlab-cli v0.8.0이 나오면 계획자가 릴리스 할일로 묻는다(10-24와 같은 흐름).
- `docs/mcp-design.md` 도구 표는 완료 뒤 계획자가 고친다.

## gitlab-mcp

소유 파일: `services/gitlab-mcp/internal/tools/project.go`(또는 새 `variable.go`·`trigger.go`), `delete.go`, `register.go`, `register_test.go`, `services/gitlab-mcp/README.md`, `CHANGELOG.md`, `changelog/<날짜>.md`

완료 기준:
- 위 도구 넷이 CLI 명령을 감싸고, 삭제 둘은 거부 도구다.
- `project_trigger_create`는 `out` 없이 호출되면 CLI를 부르지 않고 실패한다(스키마 필수).
- `register_test.go`가 새 도구의 목록 노출과 인자 전달을 검사하고 `go test ./...`·`go vet ./...`가 통과한다(gitlab-mcp 모듈).
- README 도구 줄에 새 도구가 실린다.

## 진행 상태

- [x] gitlab-mcp 도구 — #ade57dff 완료 45075b0 (feat/gitlab-mcp-trigger-variable, push 전). 릴리스는 `20261103-gitlab-pipeline-create.md`와 함께 v0.9.0으로
- [ ] 릴리스 — gitlab-cli v0.8.0 뒤 `GITLAB_CLI_VERSION` 올림·MCP 태그·카탈로그 설치(사람 승인)
- [x] `docs/mcp-design.md` 도구 표 — 계획자
