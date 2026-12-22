# notion-mcp

`notion-cli`(`go-platform-cli`의 `cli/notion`)를 MCP(Model Context Protocol) 서버로 감싼다. `notion-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md), 기능 문서는 [`docs/features/notion-mcp.md`](../../docs/features/notion-mcp.md).

Notion 공식 원격 MCP(`mcp.notion.com`)와 별개로, 하이브가 제공하는 래퍼다. 인증은 노션에서 만든 **내부 통합(integration) 토큰**이고, 통합이 볼 페이지·데이터베이스는 노션에서 그 통합에 연결(공유)해야 한다.

## 사전 준비

`notion-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식) — `go-platform-cli` 소스를 체크아웃해 `cli/notion`에서 `./build.sh`로 직접 빌드
- `NOTION_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`notion-cli` 자체의 설정(`~/.notion-cli/config.yaml` 또는 `NOTION_CLI_*` 환경변수)이 되어 있어야 한다 — 이 서버는 토큰을 만들지도 읽지도 않는다. 토큰은 하이브 키 저장소에 두고 `config apply`·`HIVE_CLI_CONFIG`로 넣는다(아래).

`notion-cli`는 연결 프로필(Notion 워크스페이스 하나 = 통합 토큰 하나 = 프로필 하나)을 여럿 둘 수 있다. 이 서버의 모든 툴은 선택 입력 `profile`을 받아 CLI에 `--profile=<이름>`으로 넘긴다. 생략하면 기본 프로필이다. `notion-cli`에는 프로필 목록 명령이 없어 `profile_list` 툴이 설정(`NOTION_CLI_CONFIG_DATA` 또는 `~/.notion-cli/config.yaml`)을 직접 읽어 이름·기본 여부·API 주소·토큰 유무를 알려 준다 — 토큰 값은 내지 않는다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/notion-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "notion": {
      "command": "/absolute/path/to/notion-mcp"
    }
  }
}
```

PATH에 설치했다면 `"command": "notion-mcp"`만으로 충분하다. 등록 절차·세션 재시작·동작 확인은 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

CLI 명령마다 툴 하나다(`internal/tools/register_test.go`의 `cliCommands`가 대응표이고, 실제 CLI를 `NOTION_MCP_CLI_BIN`으로 주면 `--help` 명령 목록과 대조한다).

| 묶음 | 툴 |
|---|---|
| 검색 | `search`(제목 검색, `type`·`sort`·페이지 나누기) |
| 페이지 | `page_get` · `page_create` · `page_update` · `page_property` · `page_archive` · `page_restore` |
| 블록(페이지 본문) | `block_get` · `block_children` · `block_append` · `block_update` · `block_archive` · `block_restore` |
| 데이터베이스 | `database_get` · `database_query` · `database_add_row` · `database_create` · `database_update` · `database_archive` · `database_restore` |
| 댓글 | `comment_list` · `comment_create` |
| 사용자 | `user_list` · `user_get` · `user_me` |
| 범용 | `api`(Notion API 경로를 그대로 부른다) |
| 인증·프로필 | `auth_status` · `profile_list` |

- 목록을 읽는 툴(`search`·`block_children`·`database_query`·`comment_list`·`user_list`)은 `limit`(최대 100)·`all`(끝까지)·`cursor`(앞 응답의 `next_cursor`)를 받는다.
- 속성·본문·필터는 Notion API의 JSON 모양 그대로 문자열로 준다(`properties`·`children`·`content`·`filter`·`sorts`). 값이 객체·배열이 아니면 CLI를 부르기 전에 거절한다 — CLI가 `@파일`·`-`(표준 입력)로 읽는 값은 통과시키지 않는다.
- `auth login`·`auth logout`은 툴이 아니다. 토큰은 설정으로 넣는다.

### 기본으로 막힌 것

- `page_archive`·`block_archive`·`database_archive`(노션 휴지통으로 보냄)는 CLI의 허용 목록(`~/.config/hive-cli/allow.yaml`의 `notion-cli` 아래 `page archive` 등)에 사람이 적어야 실행된다. 막혀 있으면 CLI의 `not_allowed` 오류가 그대로 돌아온다. `*_restore`는 열려 있다.
- `api`의 POST·PUT·PATCH는 같은 파일의 `api POST`처럼 적혀 있을 때만, DELETE는 열리지 않는다. `search`·`database_query`는 POST지만 읽기라 허용 목록 없이 쓴다.
- `block_update`로 `content`에 `archived`·`in_trash`를 실어 보관하는 길도 막혀 있다 — 보관은 `block_archive`로만 한다.
- `database_update`가 속성을 `null`로 두어 지우는 것(모든 행의 그 값이 함께 사라짐)은 CLI 허용 목록 `database update --remove-property`(`notion-cli` 아래)에 사람이 적어야 실행된다. 막혀 있으면 CLI의 `not_allowed` 오류가 그대로 돌아온다.
- `database_update`의 속성 형 바꾸기는 `database update --change-type`, 지금 있는 선택지 빼기는 `database update --remove-option`이 허용 목록에 있어야 실행된다. 선택지를 고칠 때는 `options`에 지금 목록 전체와 새 것을 담아야 한다(빠뜨린 선택지는 노션이 지운다).

## 하이브 설정 표준 (`config` 명령)

`notion-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `notion-cli`의 설정 파일(`~/.notion-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `token`.
- 칸: `token`(secret, 필수 — 내부 통합 토큰), `url`(API 주소), `version`(Notion-Version), `timeout`(초).
- 프로필 `default`는 설정 파일의 `default:` 섹션이고 다른 프로필은 `profiles.<이름>`이다.
- `config schema|get|export|apply`는 `notion-cli` 없이 동작한다. `config verify [--profile <이름>]`만 `notion-cli user me`를 실행해 연결을 확인한다(토큰이 없거나 거절되면 `ok:false`와 CLI의 안내, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다. `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며, 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
- 하이브가 `HIVE_CLI_CONFIG`(같은 JSON)로 설정 전체를 넘기면 프로세스 안에서만 `NOTION_CLI_CONFIG_DATA`로 바꿔 CLI에 준다 — 파일에는 쓰지 않는다.
