# notion-mcp — Notion MCP 서버

AI가 Notion 워크스페이스의 페이지·블록·데이터베이스·댓글·사용자를 읽고 쓰게 하는 기능. `go-platform-cli/pkg/notion` → `go-platform-cli/cli/notion`(`notion-cli`) → `services/notion-mcp` 3계층이다. 이 저장소는 마지막 층만 소유한다. 사용법·툴 표는 [`services/notion-mcp/README.md`](../../services/notion-mcp/README.md)가 갖는다.

## 📌 업무 지침

- **툴은 CLI 명령마다 하나다.** 새 CLI 명령이 생기면 툴을 더하고 `internal/tools/register_test.go`의 `cliCommands`에 대응을 적는다 — 실제 `notion-cli`를 `NOTION_MCP_CLI_BIN`으로 주면 `--help` 목록과 대조해 빠진 명령을 알린다.
- **삭제 성격의 일은 CLI 허용 목록이 정한다.** `page|block|database archive`는 `~/.config/hive-cli/allow.yaml`에 사람이 적어야 열리고 MCP는 허용 목록을 읽지도 우회하지도 않는다(`CLAUDE.md` 「MCP 툴 노출 원칙」). 에이전트는 그 파일을 고치지 않는다.
- **토큰은 하이브 키 저장소가 정본이다.** `config schema`가 `token`을 `kind:secret`으로 내고 하이브가 `config apply`·`HIVE_CLI_CONFIG`로 넣는다. MCP는 토큰을 읽지도 로그에 남기지도 않는다.
- **테스트는 실계정 없이 한다.** 가짜 `notion-cli`(셸 스크립트) 기준이며 라이브 호출은 완료 조건이 아니다.
- **공식 원격 MCP(`mcp.notion.com`)는 쓰지 않는다** — 사람이 하이브 제공 래퍼로 정했다.

## 🎯 Why

- 비서 앱이 노션을 MCP로 쓰게 한다 — 다른 `*-mcp`와 같은 stdio 어댑터 모양이다([mcp-design.md](../mcp-design.md)).
- 타입 명령이 덮지 않는 API는 범용 `api` 툴이 받는다(GET·HEAD는 열림, POST·PUT·PATCH는 허용 목록, DELETE는 없음).

## ⚠️ 확인할 것 (Brain Dump)

- **오류 봉투는 표준 오류로 나온다.** `notion-cli`는 `--agent` 실패를 stderr에 쓴다. `internal/tools/run.go`의 실행기와 `climcp.Run`(`config verify`가 쓴다)이 모두 stdout→stderr 순으로 봉투를 읽는다.
- **자유 텍스트(검색어·댓글)는 `--` 뒤로 넘긴다.** `-draft` 같은 글이 플래그로 읽히지 않게 `--agent --json`을 `--` 앞에 둔다. `climcp.Run`은 뒤에 붙여 쓸 수 없어 이 서비스가 실행기를 따로 둔다(`brave-mcp`도 같다).
- **JSON 인자는 종류를 확인하고 넘긴다.** CLI는 `@파일`·`-`를 파일·표준 입력으로 읽으므로, 객체(`{`)·배열(`[`)인지 보지 않고 넘기면 에이전트가 로컬 파일을 읽게 할 수 있다.
- **`database_update`의 속성 삭제(`null`)는 CLI 허용 목록 `database update --remove-property`로 기본 막힘.** MCP는 거절하지 않고 CLI를 그대로 부른다 — 막히면 CLI의 `not_allowed`가 돌아오고, 사람이 `allow.yaml`에 문을 적으면 열린다.
- **`database_update`의 형 바꾸기·선택지 빼기도 CLI 허용 목록으로 기본 막힘** — `database update --change-type`·`database update --remove-option`. 선택지를 고칠 때는 `options`에 지금 목록 전체를 담아야 한다(빠진 선택지는 노션이 지운다) — 툴 설명이 이를 안내한다.
- **`block_update`는 `content`·`type`에 `archived`·`in_trash`를 실을 수 없다.** Notion API는 블록 보관을 내용 수정과 같은 PATCH의 최상위 `archived`로 받으므로, 막지 않으면 `block_archive`의 허용 목록을 우회한다. CLI의 `block update --content`에도 같은 구멍이 있어 CLI 쪽에서도 막는 것이 맞다.
- **`profile_list`는 CLI 명령이 아니라 설정 파일을 직접 읽는다.** `notion-cli`에 프로필 목록 명령이 없다. 같은 규칙(`NOTION_CLI_CONFIG_DATA` 우선, 없으면 `~/.notion-cli/config.yaml`)을 따르고 토큰 값은 내지 않는다.
- **`notion-cli`는 아직 병합 전이다.** `go-platform-cli`의 작업 브랜치 `hive/topic/ffdc6ed0`에 있고 `develop`에 올라가기 전에는 PATH에 설치된 바이너리가 없다.

## 🔥 Priority To Do

- [x] `go-platform-cli/cli/notion`·`pkg/notion` — 작업 브랜치 `hive/topic/ffdc6ed0`(병합 전)
- [x] `services/notion-mcp` — 툴 28개(CLI 명령 29개 중 `auth login|logout`을 뺀 27개 + `profile_list`), `config` 표준, 목록 대조·가짜 CLI 테스트
- [ ] 실계정 라이브 확인 — 사람 계정이 필요해 완료 조건 밖
- [ ] 카탈로그 등록(`hive-node-packages`)·릴리스 — 배포 할일 몫
