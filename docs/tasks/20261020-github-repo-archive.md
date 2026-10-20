# github 저장소 아카이브 — SDK → CLI → MCP (2026-10-20)

요구(사용자, 그대로): "github 도 해라." — gitlab 아카이브(`20261020-gitlab-project-archive.md`)와 같은 기능을 github에도.

## 조사 (코드에서 확인)

- SDK `pkg/github/repo.go`·CLI `go-github-cli/internal/cli/repo/`(create·delete·list·update·view)·MCP `services/github-mcp/internal/tools/repo.go` 어디에도 archive가 없다(grep 0건).
- `UpdateRepo`/`repo update`는 name·description·visibility·default-branch만 다룬다. 또 `repo update`는 config의 webhooks/protected_branches를 다시 적용하는 부수효과가 있어 아카이브에 쓰기에 맞지 않다 → 전용 커맨드로 만든다.
- GitHub REST는 `PATCH /repos/{owner}/{repo}`의 `archived: true`로 아카이브한다. **API로는 아카이브 해제가 안 된다**(문서: "You cannot unarchive repositories through the API").

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **`archive`만 만든다. `unarchive`는 만들지 않는다** — API가 지원하지 않는다. gitlab과 다른 점이라 README·툴 설명에 "해제는 GitHub 웹(Settings › Danger Zone)에서 사람이 한다"를 명시한다. 삭제가 아니라 사람이 되돌릴 수 있고 사용자가 허락한 범위(gitlab과 같은 취지)라 실제 동작하는 툴로 만든다.
2. 이름: SDK `ArchiveRepo(ctx, client, owner, repo)`(`*github.Repository` 반환, `Repositories.Edit`에 `Archived: true`만 보낸다), CLI `repo archive <owner/repo>`, MCP `repo_archive`(입력은 `repo` + 기존 `climcp.ProfileInput`).
3. 결과 출력은 `repo view`와 같은 결과 변환을 쓴다. 이미 아카이브된 저장소는 GitHub 응답을 그대로 따른다.

## 작업 (의존 순서: 1 → 2 → 3)

1. **SDK** `/Volumes/Develop/workspace/devtools/go-integrations-sdk` — `pkg/github/repo.go`에 `ArchiveRepo`, 테스트, 그 저장소 관례의 변경 로그.
2. **CLI** `/Volumes/Develop/workspace/devtools/go-github-cli` — `internal/cli/repo/archive.go`, `repo.go`의 `AddCommand`·`Short`, README 명령 표(해제는 웹에서만이라는 문구 포함), `skills/` 안내(있으면), 변경 로그. SDK 새 함수는 커밋하지 않는 `go.work`/`replace`로 검증하고 go.mod 버전은 올리지 않는다.
3. **MCP** `/Volumes/Develop/workspace/devtools/go-mcp-server` — `services/github-mcp/internal/tools/repo.go`에 `repo_archive` 등록, 등록 테스트, `services/github-mcp/README.md`, `CHANGELOG.md`·`changelog/`. `GITHUB_CLI_VERSION`은 올리지 않는다.

## 완료 기준

각 저장소 빌드·테스트 통과와 커밋. 새 CLI로 `repo archive`가 동작하고(테스트용 저장소가 없으면 SDK 단위 테스트까지) MCP 툴 목록에 `repo_archive`가 나온다.

## 릴리스 (사람 결정)

SDK `pkg/github` 태그 → CLI SDK 의존 올림·태그 → `GITHUB_CLI_VERSION` 올림·MCP 태그. SDK 커밋이 `feat/aws-codedeploy` 같은 다른 기능 브랜치 위에 얹힐 수 있으니 태그 전에 확인한다(gitlab 작업에서 실제로 그랬다). gitlab 아카이브와 한 번에 묶어 올린다.

## 진행 상태

- [x] 1 SDK (71698cd, feat/aws-codedeploy 브랜치 위 — 태그 전 정리 필요)  - [x] 2 CLI (eea2dcd, feat/workflow-run 위 — go.mod SDK v0.8.0 그대로, 태그 뒤 올려야 함)  - [x] 3 MCP (94b6301)  - [x] 릴리스·설치 (20261020-archive-release.md)
