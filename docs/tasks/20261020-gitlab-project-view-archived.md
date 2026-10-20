# gitlab project view에 archived 싣기

요구(abfi-organization 계획자 2026-10-20, 그대로): "project view(--json 포함) 출력에 archived 필드가 없어 아카이브 상태를 도구로 다시 확인할 수 없다. view 에 archived 를 실어 달라."

## 조사 (2026-10-20)

- SDK `go-integrations-sdk/pkg/gitlab/project.go:12` `GetProject`는 client-go `*gitlab.Project`를 그대로 돌려준다 — `Archived`가 이미 있다. **SDK 변경 없음.**
- CLI `go-gitlab-cli/internal/cli/project/project.go:43` `projectResult`(name·path·url·visibility·default_branch)에 archived가 없다. `newProjectResult`(:60)가 view·create·update·list 모두에 쓰인다.
- MCP `project_view`는 CLI 출력을 그대로 전한다 — **MCP 코드 변경 없음**, `GITLAB_CLI_VERSION`만 올린다.
- 공유 체크아웃 `go-gitlab-cli`의 HEAD는 `feat/pipeline-create`(남의 기능)다. origin/main은 f199285.

## 결정 (계획자 판단)

- `projectResult`에 `Archived bool \`json:"archived" yaml:"archived"\``를 더하고 human 출력(`String`)에 `Archived:` 줄을 더한다. list 표 열은 그대로 둔다(열 추가는 요구 밖).
- 작업은 origin/main 기준 새 브랜치(별도 worktree)에서 한다 — 공유 체크아웃의 남의 브랜치를 건드리지 않는다.
- 릴리스(CLI 태그 v0.6.1 → `GITLAB_CLI_VERSION` 올림·MCP 태그 → 카탈로그 설치)는 사람이 승인했다(결정 ebd0a8a8, 2026-10-20 16:16 "추천대로" — 1 한다). CLI는 로컬 브랜치 feat/project-view-archived(9d3a54a·232721c)를 push·PR 병합·태그, MCP는 origin/main 기준 새 브랜치에서 `GITLAB_CLI_VERSION`만 올려 PR 병합·다음 패치 태그(v0.8.1).
- github-cli `repo view`에도 archived를 싣는다(같은 결정 2 「제안 허용」). `go-github-cli/internal/cli/repo/repo.go:84` `repoResult`에 `Archived bool`(go-github `Repository.GetArchived()`), human 출력 줄 추가. SDK `GetRepo`는 `*github.Repository`를 그대로 줘 SDK 변경 없음. 공유 체크아웃 HEAD가 `feat/workflow-run`이라 origin/main(7d2e806) 기준 새 브랜치에서 한다. github 쪽 릴리스는 승인 범위 밖 — 따로 묻는다.

## 진행 상태

- [x] CLI archived 필드 — #83a2a098, 9d3a54a·232721c(로컬 브랜치 feat/project-view-archived)  - [x] gitlab CLI 릴리스 v0.6.1 — #96606246, hive-ao/go-gitlab-cli PR #7(merge 71977e6), Release run 39387880506. 구 미러 syakuis/go-gitlab-cli에 잘못 올린 브랜치 feat/project-view-archived(PR #2 닫음)는 남아 있다 — 삭제는 사람 몫  - [x] MCP 릴리스 — #1b0531e5, PR #21(merge 8b5eb34), v0.8.1 Release run 39390203829  - [x] 설치·abfi-organization 계획자 알림 — gitlab·github 카탈로그 설치(v0.8.1, CLI v0.6.1·v0.4.1), 설치된 CLI 출력에서 Archived 확인, 9bc23fb3에 알림  - [x] github-cli repo view archived — #8496b772, e4ab382·b0d69c1(로컬 브랜치 feat/repo-view-archived, worktree go-github-cli-repo-view-archived)  - [ ] github 릴리스(push·PR·태그·`GITHUB_CLI_VERSION`) — 결정 c42ca9f2 채택: github-cli v0.4.1(origin=hive-ao) → MCP 릴리스 #1b0531e5에 `GITHUB_CLI_VERSION` v0.4.0→v0.4.1을 합친다. github-cli 릴리스 #fbfb9bc2 완료(PR #6, merge 96c5bf4, v0.4.1 Release run 39388720341), MCP #1b0531e5 선행에 추가
