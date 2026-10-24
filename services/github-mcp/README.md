# github-mcp

`github-cli`(`/Volumes/Develop/workspace/devtools/go-github-cli`)를 MCP(Model Context Protocol) 서버로 감싼다. `github-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

## 사전 준비

`github-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식) — `go-github-cli` 소스를 체크아웃해 직접 빌드하거나, 아래 "빌드 및 설치"의 다운로드 방식으로 설치
- `GITHUB_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`github-cli` 자체의 설정(`~/.github-cli/config.yaml` 또는 `GITHUB_CLI_*` 환경변수)이 이미 되어 있어야 한다 — 이 서버는 자격증명을 다루지 않는다.

`github-cli`는 연결 프로필(GitHub 계정 한 개 = 토큰 한 개 = 프로필 한 개, 프로필마다 github.com 또는 GitHub Enterprise `host`)을 여럿 둘 수 있다. 이 서버의 모든 툴(삭제 거부 스텁 제외)은 선택 입력 `profile`을 받아 CLI에 전역 플래그 `--profile <이름>`으로 넘긴다. 생략하면 `--profile`을 붙이지 않아 CLI의 기본 프로필을 쓴다. `profile_list` 툴이 설정된 프로필(이름·호스트·기본 여부)을 알려 준다. `--profile`은 `internal/tools` 각 입력 구조체가 `climcp.ProfileInput`을 임베드하면 `pkg/climcp`가 한 곳에서 붙인다. 프로필을 지원하는 `github-cli`(v0.3.0 이상)여야 동작한다(생략하면 구버전도 그대로 동작).

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/github-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

`github-cli`가 아직 설치되어 있지 않고 `GITLAB_PACKAGE_TOKEN` 환경변수(GitLab Personal Access Token, scope: `read_api`)가 설정되어 있으면, `go-github-cli` 소스 체크아웃 없이 GitLab Package Registry에서 `GITHUB_CLI_VERSION` 파일에 고정된 버전의 바이너리를 받아 `~/.local/bin/github-cli`에 함께 설치한다. 토큰이 없으면 이 단계를 건너뛰고 안내 메시지만 출력한다 — 이 경우 `go-github-cli` 저장소를 직접 체크아웃해 `build.sh`로 빌드해야 한다. `github-cli`가 이미 설치되어 있으면 버전과 무관하게 건너뛴다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "github": {
      "command": "/absolute/path/to/github-mcp"
    }
  }
}
```

PATH에 설치했다면 `"command": "github-mcp"`만으로 충분하다. 등록 절차·전역 등록·세션 재시작·동작 확인까지 전체 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`repo_list`, `repo_view`, `repo_create`, `repo_update`, `repo_archive`, `issue_list`, `issue_view`, `issue_create`, `issue_update`, `issue_close`, `issue_reopen`, `issue_comment_list`, `issue_comment_create`, `issue_comment_update`, `pr_list`, `pr_view`, `pr_diff`, `pr_create`, `pr_update`, `pr_close`, `pr_reopen`, `pr_merge`, `pr_comment_list`, `pr_comment_create`, `pr_comment_update`, `pr_review_list`, `pr_review_create`, `label_list`, `label_view`, `label_create`, `label_update`, `webhook_apply`, `file_get`, `workflow_list`, `run_list`, `run_view`, `run_jobs`, `run_job`, `run_rerun`, `run_cancel`, `run_job_rerun`, `run_job_log`, `variable_list`, `variable_get`, `variable_set`, `workflow_enable`, `workflow_disable`, `workflow_run`, `actions_permission_view`, `actions_permission_update`, `profile_list`

`pr_merge`(되돌릴 수 없는 병합), `repo_create`/`repo_update`(webhook·브랜치 보호 재적용 부수효과), `webhook_apply`(실제 webhook 등록)는 gitlab-mcp의 `mr_merge`/`project_create`/`update` 제외 판단과 달리 사용자 확인을 거쳐 포함했다(2026-07-13, `docs/mcp-design.md` 참고). `pr_merge`는 확인 프롬프트를 항상 `--yes`로 건너뛴다.

`repo_archive`는 저장소를 아카이브(읽기 전용)한다. GitHub API는 아카이브 해제를 지원하지 않으므로 해제 툴은 없다 — 해제는 GitHub 웹(Settings › Danger Zone)에서 사람이 한다.

`repo_delete`, `label_delete`, `variable_delete`도 툴 목록엔 있지만 **항상 거부한다** — `CLAUDE.md` 정책상 삭제는 절대 실제로 수행하지 않는다. 호출하면 CLI/API를 전혀 건드리지 않고 "사람이 직접 해야 한다"는 메시지만 돌아온다 (`internal/tools/delete.go`). `pr_delete`/`issue_delete`/`*_comment_delete`는 GitHub API 자체에 삭제 엔드포인트가 없어 대응 툴이 없다.

`variable_set`은 변수를 만들거나 덮어쓴다. `workflow_run`은 `workflow_dispatch`로 수동 실행하며 새 run ID를 돌려주지 않으므로 `run_list`로 찾는다. `actions_permission_update`는 지정한 필드만 바꾼다. 변수 삭제는 사람이 GitHub 저장소 Settings › Secrets and variables › Actions에서 한다. 동작하려면 이 명령을 지원하는 `github-cli`가 필요하다.

전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고한다. 새 CLI 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.
