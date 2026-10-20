# gitlab 프로젝트 아카이브 — SDK → CLI → MCP (2026-10-20)

요구(abfi-organization 계획자 전달, 사용자 지시 원문): "go-mcp -server 에 아카이브 기능은 넣으라고해라. 이건 위험이 없어도 개발해도된다."
배경: abfi-account를 abfi-organization으로 흡수한 뒤 GitLab 원격 `frefins/abfi-account`를 아카이브해야 하는데 gitlab MCP에 도구가 없어 못 했다(`project_delete`·`project_view`만 있다). 요청: `POST /projects/:id/archive`, 되돌리기용 `POST /projects/:id/unarchive`.

## 조사 (코드에서 확인)

- SDK(`go-integrations-sdk/pkg/gitlab/project.go`)·CLI(`go-gitlab-cli/internal/cli/project/`)·MCP(`services/gitlab-mcp/internal/tools/project.go`) 어디에도 archive가 없다(grep 0건). `project` 하위는 list·view·create·update·delete(항상 거부).
- SDK가 쓰는 `github.com/xanzy/go-gitlab v0.108.0`에는 `Projects.ArchiveProject`·`UnarchiveProject`가 있다.
- MCP는 CLI를 서브프로세스로 감싼다(`CLAUDE.local.md`) → 순서는 SDK → CLI → MCP.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **삭제 금지 원칙에 걸리지 않는다.** 아카이브는 읽기 전용으로 바꿀 뿐 데이터를 지우지 않고 `unarchive`로 되돌린다. 사용자가 명시적으로 개발해도 된다고 했다. 그래서 `RegisterRefusedTool`이 아니라 **실제로 동작하는 툴**로 만든다.
2. **archive와 unarchive 둘 다 만든다**(전달된 요청). 이름은 기존 규칙대로 `project_archive`·`project_unarchive`, CLI는 `project archive <group/project>`·`project unarchive <group/project>`, SDK는 `ArchiveProject(client, projectPath)`·`UnarchiveProject(client, projectPath)`(갱신된 `*gitlab.Project` 반환).
3. 출력은 `project view`와 같은 `newProjectResult`를 쓴다(결과 모양이 같아야 MCP가 별도 변환 없이 쓴다). 이미 아카이브된 프로젝트에 archive를 다시 호출해도 GitLab이 주는 응답을 그대로 따른다(멱등 처리를 덧붙이지 않는다).
4. 프로필은 건드리지 않는다 — 기존 `--profile`·MCP `profile` 입력 규칙을 그대로 따른다(gitlab-mcp는 이미 지원).

## 작업 (의존 순서: 1 → 2 → 3)

1. **SDK** `/Volumes/Develop/workspace/devtools/go-integrations-sdk` — `pkg/gitlab/project.go`에 `ArchiveProject`·`UnarchiveProject`, 테스트. CHANGELOG·`changelog/`는 그 저장소 관례대로.
2. **CLI** `/Volumes/Develop/workspace/devtools/go-gitlab-cli` — `internal/cli/project/archive.go`(archive·unarchive 둘), `project.go`의 `AddCommand`와 `Short` 갱신, README 명령 표·`skills/` 안내가 있으면 같이 갱신, 변경 로그. SDK는 1번이 태그되기 전이므로 로컬 검증은 커밋하지 않는 `go.work`/`replace`로 1번을 가리켜 한다.
3. **MCP** `/Volumes/Develop/workspace/devtools/go-mcp-server` — `services/gitlab-mcp/internal/tools/project.go`에 `project_archive`·`project_unarchive` 등록(`ProjectViewInput` 모양의 입력 + `profile`), `register_test.go` 갱신, `services/gitlab-mcp/README.md` 툴 목록·스킬 문서가 있으면 갱신, `CHANGELOG.md`·`changelog/`. 이 저장소 브랜치에서 한다.

## 완료 기준

- SDK·CLI·MCP 각각 빌드·테스트 통과, 각 저장소에 커밋.
- 로컬에서 새 CLI로 `project archive`/`unarchive`가 동작(가능하면 테스트용 프로젝트, 없으면 SDK 단위 테스트까지)하고 MCP 툴 목록에 두 툴이 나온다.
- 실제 `frefins/abfi-account` 아카이브는 이 작업의 일이 아니다(abfi-organization 계획자가 도구 설치 뒤에 한다).

## 릴리스·설치 (사람 결정 — 밖으로 나가 되돌릴 수 없다)

SDK `pkg/gitlab` 태그 → CLI의 SDK 의존 버전 올림·CLI 태그 → `services/gitlab-mcp/GITLAB_CLI_VERSION` 올림·MCP 태그 → 설치. 커밋이 끝나면 한 결정으로 올린다. 설치가 끝나면 abfi-organization 계획자(9bc23fb3)에 알린다.

## 진행 상태

- [x] 1 SDK (77f9448, SDK 저장소 feat/aws-codedeploy 브랜치 위 — 태그 전에 브랜치/PR 정리 필요)  - [x] 2 CLI (7d8777d, feat/pipeline-create 위 — go.mod SDK 버전 미올림, 태그 뒤 올려야 HEAD 단독 빌드됨)  - [x] 3 MCP (bd867f5)  - [x] 릴리스·설치  - [x] abfi-organization 계획자에 알림 (20261020-archive-release.md)
