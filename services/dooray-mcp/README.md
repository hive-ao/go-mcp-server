# dooray-mcp

`dooray-cli`(`go-platform-cli`의 `cli/dooray`)를 MCP(Model Context Protocol) 서버로 감싼다. `dooray-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

## 사전 준비

`dooray-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식, 예: `/usr/local/bin/dooray-cli`)
- `DOORAY_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`dooray-cli` 자체의 설정(`~/.config/dooray-cli/config.yaml` 또는 `DOORAY_CLI_*` 환경변수)이 이미 되어 있어야 한다 — 이 서버는 자격증명을 다루지 않는다.

**`dooray-cli`를 최신으로 유지한다.** `dooray-mcp`는 `post list`, `--agent` 등 최신 명령을 전제로 만들어졌다 — 오래된 `dooray-cli` 바이너리엔 이 서브커맨드 자체가 없어 모든 호출이 실패한다. `go-platform-cli/cli/dooray`의 `build.sh`는 `/usr/local/bin`에 설치하는데, macOS PATH에서 `/usr/local/bin`이 `~/.local/bin`보다 먼저 오므로 오래된 바이너리가 있으면 항상 그게 먼저 잡힌다. 문제가 있으면 `go-platform-cli/cli/dooray`에서 `./build.sh`를 다시 실행해 재설치한다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/dooray-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

`dooray-cli`가 아직 설치되어 있지 않으면 소스(`go-platform-cli`의 `cli/dooray`) 체크아웃 없이 공개 저장소 `hive-ao/hive-releases`의 GitHub Release에서 `DOORAY_CLI_VERSION` 파일에 고정된 버전의 바이너리를 인증 없이 받아 `~/.local/bin/dooray-cli`에 함께 설치한다. 받을 저장소는 `DOORAY_CLI_RELEASE_REPO` 환경변수로 바꿀 수 있다(기본값 `hive-ao/hive-releases`). `dooray-cli`가 이미 설치되어 있으면 버전과 무관하게 건너뛴다.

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

`dooray-cli`는 연결 프로필(토큰 한 개 = 사용자 한 명)을 여럿 둘 수 있다. 이 서버의 모든 툴(삭제 거부 스텁 제외)은 선택 입력 `profile`을 받아 CLI에 전역 플래그 `--profile <이름>`으로 넘긴다. 생략하면 `--profile`을 붙이지 않아 지금과 똑같이 CLI의 기본 프로필을 쓴다. `profile_list` 툴이 설정된 프로필(이름·호스트·기본 여부, 토큰 없음)을 알려 준다. 쓰기 툴(메신저·댓글·업무)은 선택한 프로필 토큰 주인의 이름으로 나가므로 헷갈리면 같은 `profile`로 `member_me`를 확인한다. `--profile`은 `internal/tools` 각 입력 구조체가 `climcp.ProfileInput`을 임베드하면 `pkg/climcp`가 한 곳에서 붙인다. 프로필을 지원하는 `dooray-cli` 버전이어야 동작한다(생략하면 구버전도 그대로 동작).

`project_list`, `project_get`, `post_list`, `post_get`, `post_children`, `post_create`, `post_update`, `post_done`, `post_workflow`, `post_comment_list`, `post_comment_get`, `post_comment_create`, `wiki_list`, `wiki_get`, `wiki_create`, `wiki_update`, `wiki_comment_list`, `wiki_comment_get`, `wiki_comment_create`, `messenger_send`, `messenger_dm`, `messenger_channel_list`, `messenger_channel_members`, `messenger_message_list`, `member_me`, `member_search`, `member_project_list`, `tag_list`, `tag_get`, `tag_create`, `tag_group_update`, `post_tag_set`, `workflow_list`, `milestone_list`, `milestone_get`, `milestone_create`, `milestone_update`, `drive_list`, `drive_get`, `drive_changes`, `drive_file_list`, `drive_file_get`, `drive_file_upload`, `drive_file_download`, `drive_file_update`, `drive_file_rename`, `drive_file_copy`, `drive_file_move`, `drive_folder_create`, `drive_shared_link_create`, `drive_shared_link_list`, `drive_shared_link_get`, `drive_shared_link_update`

`post_delete`, `wiki_delete`, `wiki_comment_delete`, `tag_delete`, `drive_file_delete`, `drive_shared_link_delete`도 툴 목록엔 있지만 **항상 거부한다**(`post_comment_delete`는 예외 — 아래) — `CLAUDE.md` 정책상 삭제는 절대 실제로 수행하지 않는다. 호출하면 CLI/API를 전혀 건드리지 않고 "사람이 직접 해야 한다"는 메시지만 돌아온다 (`internal/tools/delete.go`). `post_comment_delete`는 `dooray-cli post comment delete`를 부르며 기본으로 막혀 있다 — 사람이 `~/.config/hive-cli/allow.yaml`에 `dooray-cli: [post comment delete]`를 넣어야 실행되고, 아니면 CLI의 거절이 그대로 돌아온다. `drive_file_delete`/`drive_shared_link_delete`는 다른 항상-거부 툴과 달리 `dooray-cli` 자체에도 대응 커맨드가 없다 — SDK가 정책상 제공하지 않아서다.

`member_project_list`로 담당자·참조자의 organization member ID를, `milestone_list`로 단계 ID를 조회한 뒤 업무 생성·수정에 사용한다. `post_children`은 직접 하위 업무 조회만 제공하며 관계 설정·변경, 첨부파일 목록·다운로드, 업무 템플릿, 프로젝트 간 이동은 노출하지 않는다.

`drive_file_list`/`drive_file_upload`/`drive_folder_create`는 `project`(프로젝트 코드) 또는 `drive_id`(원시 ID) 중 하나가 필요하다 — 이미 존재하는 파일을 다루는 나머지 `drive_file_*`/`drive_shared_link_*` 툴은 `file_id`만으로 동작한다(내부적으로 `drive file get`을 한 번 더 호출해 드라이브ID를 조회). `drive_file_move`는 `dest_folder_id: "trash"`로 휴지통 이동이 가능하지만 이는 삭제가 아니라 되돌릴 수 있는 이동이다 — 영구삭제가 필요하면 `drive_file_delete`(항상 거부)가 아니라 사람이 Dooray 웹에서 직접 해야 한다.

`tag_list`로 태그/그룹 ID를 먼저 조회한 뒤 `tag_get`/`post_tag_set`/`tag_group_update`에 넘긴다. `tag_group_update`는 태그 그룹의 mandatory/selectOne만 바꿀 수 있다 — Dooray API 자체에 태그 이름·색상 수정 기능이 없어 `tag update`는 노출하지 않는다(CLI도 항상 거부하는 스텁). `workflow_list`로 워크플로 ID를 먼저 조회한 뒤 `post_workflow`에 넘긴다 — `post_list`/`post_get`은 워크플로 이름만 보여준다. `member list`/`member get`/`organization list`(Admin API 필요), `cache clear`, `project create`, `project update`는 이번 범위 밖이라 노출하지 않는다. `messenger_send`/`messenger_dm`은 실제로 메시지가 발송되는 되돌리기 어려운 동작이니 사용에 주의한다. 전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고. 새 CLI 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.

## 마크다운 기반 툴

`post_create`/`post_update`/`wiki_create`/`wiki_update`는 `dooray-cli`의 마크다운 파일 인자를 흉내 내기 위해, 입력받은 `subject`/`body`로 임시 마크다운 파일(`# subject\n\n{body}`)을 만들어 전달한 뒤 삭제한다 (`dooray-cli`의 `internal/mdparse`는 frontmatter 없이 첫 `# ` 줄을 subject로, 파일 전체를 body로 사용한다).

## 바이너리 파일 기반 툴 (드라이브)

MCP 툴 입출력은 텍스트라 파일 내용은 base64로 주고받는다.

- `drive_file_upload`/`drive_file_update`: 입력의 `file_name`(그대로 Dooray 원격 파일명이 됨)·`content_base64`(디코드한 내용)로 정확히 그 이름의 임시 파일을 만들어 `dooray-cli`에 넘긴 뒤 삭제한다(`climcp.RunWithNamedFile`) — 마크다운 툴이 쓰는 고정 파일명(`climcp-*.md`) 방식과 달리, Dooray에 저장될 실제 파일명이 훼손되면 안 되기 때문이다.
- `drive_file_download`: `dooray-cli drive file download --output <임시경로>`를 실행한 뒤 그 파일을 다시 읽어 삭제하고, CLI의 메타데이터(`fileId`, `bytes` 등)와 base64 인코딩한 내용을 `{"meta": {...}, "content_base64": "..."}` 하나로 합쳐 반환한다(`climcp.RunWithOutputFile`) — `drive file download`는 실제 파일 내용을 stdout JSON에 담지 않고 로컬 경로에 저장만 하기 때문이다.

설계 배경은 `../../docs/mcp-design.md`의 "바이너리 파일 기반 명령 (Dooray 드라이브)" 절 참고.

## 하이브 설정 표준 (`config` 명령)

`dooray-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `dooray-cli`의 설정 파일(`~/.config/dooray-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

| 명령 | 하는 일 |
|---|---|
| `config schema` | `{standard:1, profiles:true, fields, lists:[]}` — 칸은 `host`(text, 기본 `https://api.dooray.com`)·`web`(text)·`token`(secret, 필수, `회사ID:토큰`)·`admin_token`(secret, 회사당 하나) |
| `config get` | 프로필마다 `{name, default, values{host,web}, secrets_set}` — 비밀 값 없음 |
| `config export` | `get`과 같고 프로필마다 `secrets{token, admin_token}` 포함 |
| `config apply` | 표준 입력의 상태 전체로 파일을 맞춘다 → `{changed:[…], backup:"<경로>"}` |
| `config verify [--profile <이름>]` | `dooray-cli member me`로 연결 확인 → `{ok, message, detail}`. 연결 실패는 `ok:false`, 종료 코드 0 |

`apply`의 규칙:

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `token`·`admin_token`.
- 들어온 프로필 집합이 곧 `profiles`다 — 없는 프로필은 지우고, 이름이 바뀐 것은 새 이름으로 쓴다(스키마 밖의 프로필 키, 예 `fileHost`는 이름을 바꾸면 따라가지 않는다). `default: true`인 프로필이 `default.profile`이 된다(없으면 기존 기본 유지).
- `secrets`에 키가 없으면 같은 이름 프로필의 기존 값을 유지한다. 새 프로필에 `token`이 없으면 아무것도 쓰지 않고 오류다. 빈 문자열은 지우라는 뜻이다(`admin_token`).
- `admin_token`은 토큰의 회사ID에 해당하는 `admins.<회사ID>.adminToken`에 쓴다. 같은 회사 프로필이 서로 다른 값을 보내면 오류다.
- 스키마 밖의 키(`output`·`agent`·`cache`·`fileHost`·`adminHost`·주석·다른 회사의 `admins`)는 그대로 둔다. 옛 단일 계정 파일(`dooray.host/token`)은 `profiles` 모양으로 옮겨 쓴다.
- 결과가 지금과 같으면 쓰지 않는다(`changed:[]`, `backup:""`). 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한 뒤 쓴다. 새 파일은 권한 600이다. `changed`는 바뀐 프로필·키 이름만 담고 값은 담지 않는다.
