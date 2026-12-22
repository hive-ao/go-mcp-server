# gitlab-mcp

`gitlab-cli`(`go-platform-cli`의 `cli/gitlab`)를 MCP(Model Context Protocol) 서버로 감싼다. `gitlab-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

## 사전 준비

`gitlab-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식)
- `GITLAB_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`gitlab-cli` 자체의 설정(`~/.gitlab-cli/config.yaml` 또는 `GITLAB_CLI_*` 환경변수)이 이미 되어 있어야 한다 — 이 서버는 자격증명을 다루지 않는다. 토큰을 아직 발급하지 않았다면 [go-platform-cli `cli/gitlab` README의 "Personal Access Token 발급"](https://github.com/hive-ao/go-platform-cli/blob/main/cli/gitlab/README.md#personal-access-token-발급)을 참고한다 — 이 스택 어디에도 토큰 발급 기능은 없다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/gitlab-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

`gitlab-cli`가 아직 설치되어 있지 않으면 소스(`go-platform-cli`의 `cli/gitlab`) 체크아웃 없이 공개 저장소 `hive-ao/hive-releases`의 GitHub Release에서 `GITLAB_CLI_VERSION` 파일에 고정된 버전의 바이너리를 인증 없이 받아 `~/.local/bin/gitlab-cli`에 함께 설치한다. 받을 저장소는 `GITLAB_CLI_RELEASE_REPO` 환경변수로 바꿀 수 있다(기본값 `hive-ao/hive-releases`). `gitlab-cli`가 이미 설치되어 있으면 버전과 무관하게 건너뛴다.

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

## 호스트가 여럿일 때 (profile)

`gitlab-cli`는 연결 프로필(호스트·토큰 한 쌍)을 여럿 둘 수 있다. 이 서버의 모든 툴(삭제 거부 스텁 제외)은 선택 입력 `profile`을 받아 CLI에 전역 플래그 `--profile <이름>`으로 넘긴다. 생략하면 CLI의 기본 프로필을 쓴다. `profile_list` 툴이 설정된 프로필(이름·호스트·기본 여부, 토큰 없음)을 알려 준다. `--profile`은 `internal/tools` 각 입력 구조체가 `climcp.ProfileInput`을 임베드하면 `pkg/climcp`의 `Register*CLITool`이 한 곳에서 붙인다. 프로필은 `gitlab-cli`가 프로필을 지원하는 버전이어야 동작한다.

## 노출 툴

`profile_list`, `mr_list`, `mr_view`, `mr_diff`, `mr_create`, `mr_update`, `mr_close`, `mr_reopen`, `mr_approve`, `mr_merge`, `mr_time_get`, `mr_time_estimate`, `mr_time_reset_estimate`, `mr_time_spend`, `mr_time_reset_spend`, `mr_events`, `pipeline_list`, `pipeline_view`, `pipeline_jobs`, `pipeline_job`, `pipeline_create`, `pipeline_retry`, `pipeline_cancel`, `pipeline_job_retry`, `pipeline_job_cancel`, `pipeline_job_play`, `pipeline_job_trace`, `pipeline_schedule_list`, `pipeline_schedule_view`, `pipeline_schedule_create`, `pipeline_schedule_update`, `pipeline_schedule_run`, `comment_list`, `comment_create`, `comment_update`, `discussion_list`, `discussion_create`, `discussion_resolve`, `project_list`, `project_view`, `project_archive`, `project_unarchive`, `project_ci_view`, `project_ci_update`, `project_trigger_list`, `project_trigger_create`, `project_variable_list`, `project_variable_set`, `group_list`, `file_get`, `file_tree`, `issue_list`, `issue_view`, `issue_create`, `issue_update`, `issue_close`, `issue_reopen`, `issue_comment_list`, `issue_comment_create`, `issue_comment_update`, `issue_time_get`, `issue_time_estimate`, `issue_time_reset_estimate`, `issue_time_spend`, `issue_time_reset_spend`, `issue_events`, `label_list`, `label_view`, `label_create`, `label_update`, `milestone_list`, `milestone_view`, `milestone_create`, `milestone_update`, `search_issues`, `search_mrs`, `search_commits`, `search_projects`, `commit_list`, `commit_view`, `commit_compare`, `commit_comment_list`, `commit_comment_create`, `commit_status_list`, `commit_status_set`, `release_list`, `release_view`, `release_create`, `release_update`

`mr_merge`는 2026-07-13에 "되돌릴 수 없다"는 이유로 제외했다가 2026-08-23에 포함으로 전환했다 — 병합은 커밋을 추가할 뿐이고 revert로 되돌릴 수 있어 코드·히스토리를 파괴하지 않는다(`docs/mcp-design.md`의 `mr_merge` 문단 참고). `--agent` 모드가 CLI 확인 프롬프트를 생략하므로 호출하면 그 즉시 병합되니, **병합할 준비가 됐는지는 리뷰어의 판단**이라는 점만 지킨다 — 사용자가 요청했을 때 부른다.

`project_delete`, `group_delete`, `mr_delete`, `comment_delete`, `discussion_delete`, `label_delete`, `pipeline_schedule_delete`, `project_variable_delete`, `project_trigger_delete`도 툴 목록엔 있지만 **항상 거부한다** — `CLAUDE.md` 정책상 삭제는 절대 실제로 수행하지 않는다. 호출하면 CLI/API를 전혀 건드리지 않고 "사람이 직접 해야 한다"는 메시지만 돌아온다 (`internal/tools/delete.go`). 전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고. 새 CLI 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.

## 하이브 설정 표준 (`config` 명령)

`gitlab-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `gitlab-cli`의 설정 파일(`~/.gitlab-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `token`.
- 칸: `host`(text, 필수)·`token`(secret, 필수).
- 프로필은 `profiles.<이름>`이고, `profiles.default`가 없으면 `default.host`·`default.token`이 프로필 `default`다. 기본 프로필은 `default.profile`.
- `config schema|get|export|apply`는 `gitlab-cli` 없이 동작한다. `config verify [--profile <이름>]`만 `gitlab-cli group list --per-page 1`를 실행해 연결을 확인한다(실패는 `ok:false`, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다(없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다). `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 새 프로필에 필수 값이 없으면 아무것도 쓰지 않고 오류다. 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
