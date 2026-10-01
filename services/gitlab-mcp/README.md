# gitlab-mcp

`gitlab-cli`(`/Volumes/Develop/workspace/devtools/go-gitlab-cli`)를 MCP(Model Context Protocol) 서버로 감싼다. `gitlab-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

## 사전 준비

`gitlab-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식)
- `GITLAB_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`gitlab-cli` 자체의 설정(`~/.gitlab-cli/config.yaml` 또는 `GITLAB_CLI_*` 환경변수)이 이미 되어 있어야 한다 — 이 서버는 자격증명을 다루지 않는다. 토큰을 아직 발급하지 않았다면 [go-gitlab-cli README의 "Personal Access Token 발급"](https://gitlab.frefins.link/frefins/go-gitlab-cli/-/blob/main/README.md#personal-access-token-발급)을 참고한다 — 이 스택 어디에도 토큰 발급 기능은 없다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/gitlab-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

`gitlab-cli`가 아직 설치되어 있지 않고 `gh`(GitHub CLI)가 인증되어 있으면(`gh auth login` 또는 `GH_TOKEN` 환경변수), `go-gitlab-cli` 소스 체크아웃 없이 GitHub Release(`hive-ao/go-gitlab-cli`)에서 `GITLAB_CLI_VERSION` 파일에 고정된 버전의 바이너리(`gitlab-cli-darwin-arm64`/`gitlab-cli-darwin-amd64`)를 받아 `~/.local/bin/gitlab-cli`에 함께 설치한다. `gh`가 없거나 인증되어 있지 않으면 이 단계를 건너뛰고 안내 메시지만 출력한다 — 이 경우 `go-gitlab-cli` 저장소를 직접 체크아웃해 `build.sh`로 빌드해야 한다. 다운로드에 실패하면(해당 버전의 Release가 없거나 권한이 없으면) 오류를 출력하고 종료한다. 저장소는 `GITLAB_CLI_GITHUB_REPO` 환경변수로 바꿀 수 있다. `gitlab-cli`가 이미 설치되어 있으면 버전과 무관하게 건너뛴다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "gitlab": {
      "command": "/absolute/path/to/gitlab-mcp"
    }
  }
}
```

PATH에 설치했다면 `"command": "gitlab-mcp"`만으로 충분하다. 등록 절차·전역 등록·세션 재시작·동작 확인까지 전체 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`mr_list`, `mr_view`, `mr_diff`, `mr_create`, `mr_update`, `mr_close`, `mr_reopen`, `mr_approve`, `mr_merge`, `mr_time_get`, `mr_time_estimate`, `mr_time_reset_estimate`, `mr_time_spend`, `mr_time_reset_spend`, `mr_events`, `pipeline_list`, `pipeline_view`, `pipeline_jobs`, `pipeline_job`, `pipeline_retry`, `pipeline_cancel`, `pipeline_job_retry`, `pipeline_job_cancel`, `pipeline_job_play`, `pipeline_job_trace`, `comment_list`, `comment_create`, `comment_update`, `discussion_list`, `discussion_create`, `discussion_resolve`, `project_list`, `project_view`, `group_list`, `file_get`, `file_tree`, `issue_list`, `issue_view`, `issue_create`, `issue_update`, `issue_close`, `issue_reopen`, `issue_comment_list`, `issue_comment_create`, `issue_comment_update`, `issue_time_get`, `issue_time_estimate`, `issue_time_reset_estimate`, `issue_time_spend`, `issue_time_reset_spend`, `issue_events`, `label_list`, `label_view`, `label_create`, `label_update`, `milestone_list`, `milestone_view`, `milestone_create`, `milestone_update`, `search_issues`, `search_mrs`, `search_commits`, `search_projects`, `commit_list`, `commit_view`, `commit_compare`, `commit_comment_list`, `commit_comment_create`, `commit_status_list`, `commit_status_set`, `release_list`, `release_view`, `release_create`, `release_update`

`mr_merge`는 2026-07-13에 "되돌릴 수 없다"는 이유로 제외했다가 2026-08-23에 포함으로 전환했다 — 병합은 커밋을 추가할 뿐이고 revert로 되돌릴 수 있어 코드·히스토리를 파괴하지 않는다(`docs/mcp-design.md`의 `mr_merge` 문단 참고). `--agent` 모드가 CLI 확인 프롬프트를 생략하므로 호출하면 그 즉시 병합되니, **병합할 준비가 됐는지는 리뷰어의 판단**이라는 점만 지킨다 — 사용자가 요청했을 때 부른다.

`project_delete`, `group_delete`, `mr_delete`, `comment_delete`, `discussion_delete`, `label_delete`도 툴 목록엔 있지만 **항상 거부한다** — `CLAUDE.md` 정책상 삭제는 절대 실제로 수행하지 않는다. 호출하면 CLI/API를 전혀 건드리지 않고 "사람이 직접 해야 한다"는 메시지만 돌아온다 (`internal/tools/delete.go`). 전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고. 새 CLI 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.
