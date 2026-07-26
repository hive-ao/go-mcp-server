# dooray-mcp

`dooray-cli`(`/Volumes/Develop/workspace/devtools/go-dooray-cli`)를 MCP(Model Context Protocol) 서버로 감싼다. `dooray-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

## 사전 준비

`dooray-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식, 예: `/usr/local/bin/dooray-cli`)
- `DOORAY_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`dooray-cli` 자체의 설정(`~/.config/dooray-cli/config.yaml` 또는 `DOORAY_CLI_*` 환경변수)이 이미 되어 있어야 한다 — 이 서버는 자격증명을 다루지 않는다.

**`dooray-cli`를 최신으로 유지한다.** `dooray-mcp`는 `post list`, `--agent` 등 최신 명령을 전제로 만들어졌다 — 오래된 `dooray-cli` 바이너리엔 이 서브커맨드 자체가 없어 모든 호출이 실패한다. `go-dooray-cli`의 `build.sh`는 `/usr/local/bin`에 설치하는데, macOS PATH에서 `/usr/local/bin`이 `~/.local/bin`보다 먼저 오므로 오래된 바이너리가 있으면 항상 그게 먼저 잡힌다. 문제가 있으면 `go-dooray-cli`에서 `./build.sh`를 다시 실행해 재설치한다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/dooray-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

`dooray-cli`가 아직 설치되어 있지 않고 `GITLAB_PACKAGE_TOKEN` 환경변수(GitLab PAT, scope: `read_api`)가 설정되어 있으면, `go-dooray-cli` 소스 체크아웃 없이 GitLab Package Registry에서 `DOORAY_CLI_VERSION` 파일에 고정된 버전의 바이너리를 받아 `~/.local/bin/dooray-cli`에 함께 설치한다. 토큰이 없으면 이 단계를 건너뛰고 안내 메시지만 출력한다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "dooray": {
      "command": "/absolute/path/to/dooray-mcp"
    }
  }
}
```

PATH에 설치했다면 `"command": "dooray-mcp"`만으로 충분하다. 등록 절차·전역 등록·세션 재시작·동작 확인까지 전체 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`project_list`, `project_get`, `post_list`, `post_get`, `post_children`, `post_create`, `post_update`, `post_done`, `post_workflow`, `post_comment_list`, `post_comment_get`, `post_comment_create`, `wiki_list`, `wiki_get`, `wiki_create`, `wiki_update`, `wiki_comment_list`, `wiki_comment_get`, `wiki_comment_create`, `messenger_send`, `messenger_dm`, `messenger_channel_list`, `messenger_channel_members`, `member_me`, `member_project_list`, `tag_list`, `tag_get`, `tag_create`, `tag_group_update`, `post_tag_set`, `workflow_list`, `milestone_list`, `milestone_get`, `milestone_create`, `milestone_update`

`post_delete`, `post_comment_delete`, `wiki_delete`, `wiki_comment_delete`, `tag_delete`도 툴 목록엔 있지만 **항상 거부한다** — `CLAUDE.md` 정책상 삭제는 절대 실제로 수행하지 않는다. 호출하면 CLI/API를 전혀 건드리지 않고 "사람이 직접 해야 한다"는 메시지만 돌아온다 (`internal/tools/delete.go`).

`member_project_list`로 담당자·참조자의 organization member ID를, `milestone_list`로 단계 ID를 조회한 뒤 업무 생성·수정에 사용한다. `post_children`은 직접 하위 업무 조회만 제공하며 관계 설정·변경, 첨부파일 목록·다운로드, 업무 템플릿, 프로젝트 간 이동은 노출하지 않는다.

`tag_list`로 태그/그룹 ID를 먼저 조회한 뒤 `tag_get`/`post_tag_set`/`tag_group_update`에 넘긴다. `tag_group_update`는 태그 그룹의 mandatory/selectOne만 바꿀 수 있다 — Dooray API 자체에 태그 이름·색상 수정 기능이 없어 `tag update`는 노출하지 않는다(CLI도 항상 거부하는 스텁). `workflow_list`로 워크플로 ID를 먼저 조회한 뒤 `post_workflow`에 넘긴다 — `post_list`/`post_get`은 워크플로 이름만 보여준다. `member list`/`member get`/`organization list`(Admin API 필요), `cache clear`, `project create`, `project update`는 이번 범위 밖이라 노출하지 않는다. `messenger_send`/`messenger_dm`은 실제로 메시지가 발송되는 되돌리기 어려운 동작이니 사용에 주의한다. 전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고. 새 CLI 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.

## 마크다운 기반 툴

`post_create`/`post_update`/`wiki_create`/`wiki_update`는 `dooray-cli`의 마크다운 파일 인자를 흉내 내기 위해, 입력받은 `subject`/`body`로 임시 마크다운 파일(`# subject\n\n{body}`)을 만들어 전달한 뒤 삭제한다 (`dooray-cli`의 `internal/mdparse`는 frontmatter 없이 첫 `# ` 줄을 subject로, 파일 전체를 body로 사용한다).
