# gitlab·github 아카이브 릴리스 (SDK → CLI → MCP)

요구(사용자 2026-10-20 13:57, 결정 답 "추천대로"): gitlab·github 아카이브를 한 번에 릴리스·설치한다 — SDK 태그, 두 CLI의 SDK 의존 올림과 태그, `GITLAB_CLI_VERSION`·`GITHUB_CLI_VERSION` 올림과 MCP 태그, 설치. 태그 전에 기능 브랜치 정리 방법도 확인한다. 배경은 `20261020-gitlab-project-archive.md`·`20261020-github-repo-archive.md`.

## 조사 (2026-10-20)

- SDK(`go-integrations-sdk`): `origin/main`(ccf67a0)에 `feat/aws-codedeploy`가 PR #12로 이미 병합됐다. 아카이브 커밋 77f9448(pkg/gitlab)·71698cd(pkg/github)는 로컬 `feat/aws-codedeploy` 위에 얹혀 있고 푸시 안 됐다. 최신 태그 `pkg/gitlab/v0.12.4`; `pkg/github`는 CLI가 v0.8.0을 쓴다. `go.work.sum` 미커밋 변경은 남의 것.
- `go-gitlab-cli`: 커밋 7d8777d가 `feat/pipeline-create` 위, 최신 태그 v0.5.1, go.mod SDK `pkg/gitlab v0.12.0`.
- `go-github-cli`: 커밋 eea2dcd가 `feat/workflow-run` 위, 최신 태그 v0.3.0, go.mod SDK `pkg/github v0.8.0`.
- MCP: 커밋 bd867f5·94b6301이 `feat/kafka-mcp-profile` 위. `GITLAB_CLI_VERSION`=v0.3.1, `GITHUB_CLI_VERSION`=v0.2.0(현재 값이 최신 태그보다 낮을 수 있다 — 그대로 둔 이유가 없으면 새 CLI 태그로 올린다). go-mcp-server는 저장소 태그 하나(`vX.Y.Z`)가 Release를 만든다(`20261009-mcp-release.md`).

## 결정 (계획자 판단)

- 기능 브랜치 정리 = **main 기준 새 브랜치에 아카이브 커밋만 cherry-pick해 PR로 병합**한다. 남의 기능 브랜치 커밋(pipeline-create 등)을 끌고 가지 않는다. 그 브랜치가 이미 main에 병합됐는지는 작업자가 `git branch -r --contains`로 확인한다.
- 병합은 PR(GitHub)로, 태그는 병합된 main 커밋에 붙인다. 태그 이름은 저장소의 기존 규칙(SDK `pkg/<모듈>/vX.Y.Z` 패치/마이너 +1, CLI `vX.Y.Z` 마이너 +1)을 따른다.
- 순서: ① SDK → ② 두 CLI(병렬) → ③ MCP → ④ 설치 확인 후 abfi-organization 계획자(9bc23fb3)에 알림(계획자 몫).

## 진행 상태

- [x] ① SDK (PR #13 병합 be6fee3, 태그 pkg/gitlab/v0.13.0·pkg/github/v0.9.0)  - [x] ② gitlab CLI (PR #6 병합 f199285, 태그 v0.6.0, Release 통과)  - [x] ② github CLI (PR #5 병합 7d2e806, 태그 v0.4.0, Release 통과)  - [x] ③ MCP (PR #20 병합 cffd400, 태그 v0.8.0, gitlab-cli v0.6.0·github-cli v0.4.0)  - [x] ④ 설치·알림 (카탈로그 gitlab·github v0.8.0, CLI v0.6.0·v0.4.0 설치, abfi-organization 계획자 9bc23fb3에 알림 2026-10-20)
