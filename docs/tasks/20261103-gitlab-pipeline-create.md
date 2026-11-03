# gitlab-mcp에 새 파이프라인 실행 도구(spec:inputs) 더하기

요구(사람 11-03, 논의 세션 f5907bef → 하이브 계획자 전달 그대로): 「github 도 없으면 만들게해라.」 — GitLab·GitHub 양쪽에 입력을 실어 새 실행을 여는 길이 없으면 만든다.
넘겨받음: 원문 #20232c8b. GitHub는 github-mcp `workflow_run`의 `inputs`로 이미 있어 GitLab만 한다.
왜: frefins/devops-terraform은 spec:inputs로 잡을 고르고 파이프라인 변수가 `no_one_allowed`라 CI 변수가 거절된다. 지금 MCP로는 `pipeline_schedule_create`+`_run` 우회뿐(스케줄이 남는다).

## 조사 (2026-11-03)

- gitlab-cli `pipeline create`(v0.9.0 태그에 포함, 커밋 7e8de9c): `--ref`(필수)·`--var KEY=VALUE`(여러 번)·`--input KEY=VALUE`(문자열)·`--input-json KEY=<JSON>`(형 그대로)·`--yes`.
- gitlab-mcp(origin/main)에는 `pipeline_list`·`_view`·`_retry`·`_cancel`·잡 도구만 있고 새 파이프라인을 만드는 도구가 없다. 핀 `GITLAB_CLI_VERSION`은 origin/main v0.7.0.
- 트리거·CI 변수 도구(#ade57dff, 45075b0)가 로컬 브랜치 `feat/gitlab-mcp-trigger-variable`(worktree `/Volumes/Develop/workspace/devtools/.wt-gitlab-trigger-var`)에 push 전으로 있다 — `register_test.go`·README·CHANGELOG가 겹친다.
- 기존 `pipeline_schedule_create`는 `inputs`·`variables`를 `[]string` KEY=VALUE로 받는다(`schedule.go`).

## 결정 (계획자 판단)

- 도구 이름 `pipeline_create`(CLI 경로 관례). 입력: `project`·`ref`(필수)·`variables`(`[]string` KEY=VALUE → `--var`, 스케줄과 같은 꼴)·`inputs`(**JSON 객체** `map[string]any` → 키마다 `--input-json KEY=<json.Marshal(값)>`). 값 형(true·3·배열·객체)을 그대로 보내려고 문자열 목록이 아닌 객체로 받는다. 인자 순서가 정해지게 키를 정렬한다. 확인 프롬프트는 `--yes`로 넘긴다(다른 생성 도구와 같으면).
- 같은 브랜치 `feat/gitlab-mcp-trigger-variable` 위에 커밋한다 — 겹치는 파일이 있어 따로 따면 충돌난다. 릴리스 하나로 트리거·변수·파이프라인 생성을 함께 낸다.
- 릴리스(`GITLAB_CLI_VERSION` → v0.9.0, push·PR·MCP 태그·카탈로그 설치)는 버전 올리기라 사람 허락 — 이 할일 범위 밖. 할일이 끝나면 계획자가 한 번에 묻는다(v0.9.0이 v0.8.0 트리거 명령도 담는다).
- 스킬·`docs/mcp-design.md` 도구 표는 완료 뒤 계획자가 고친다.

## gitlab-mcp

소유 파일: `services/gitlab-mcp/internal/tools/pipeline.go`, `register_test.go`, `services/gitlab-mcp/README.md`, `CHANGELOG.md`, `changelog/20261103.md`

완료 기준:
- `pipeline_create`가 `pipeline create`를 감싼다.
- `inputs`가 형 그대로 `--input-json`으로 넘어가고(불리언·숫자·배열 각 1건 이상), `inputs`가 없으면 `--input`·`--input-json` 인자가 없다 — 가짜 CLI로 인자를 검사하는 테스트.
- `go test ./...`·`go vet ./...`(services/gitlab-mcp) 통과, README 도구 줄에 실린다.

## 진행 상태

- [x] gitlab-mcp `pipeline_create` — #387d5d51 완료 3ff7b26 (feat/gitlab-mcp-trigger-variable, 툴 98개, push 전)
- [x] 릴리스 — #423d63c7 완료 11-03: PR #23 병합 329fa60, 태그 v0.10.0, run 41570758668. 카탈로그 gitlab v0.10.0(CLI v0.9.0) 설치·verify ok, 원문 #20232c8b·#056c7a18 스레드에 알림. 남은 것: worktree .wt-gitlab-trigger-var·브랜치 feat/gitlab-mcp-trigger-variable 정리(사람)
- [x] `docs/mcp-design.md` 도구 표 — 계획자 (트리거·변수 포함)
