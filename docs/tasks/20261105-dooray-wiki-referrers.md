# dooray-mcp wiki_create·wiki_update 참조자 인자

- 할일: #eca764e8 (선행: dooray-cli 참조자 옵션 — #a13110ff)
- 상태: 계획 확정, CLI 선행 대기

## 요구 (사람, 2026-11-05)

- 「참조는 구은회로 해라」 · 「참조자를 채우지 못하는 이유가 뭐냐?」
- 지금 `wiki_create`는 project·parent·subject·body, `wiki_update`는 page_id·project·subject·body만 받아 참조자를 지정할 수 없다.

## 결정

| 항목 | 결정 | 근거 |
|---|---|---|
| 인자 | `wiki_create`·`wiki_update`에 `referrers []string`(organizationMemberId 목록, 생략 가능) | 논의 세션 결정. 두레이 API가 id를 받는다 |
| 이름·이메일 | 받지 않는다(계획자 판단) — AI가 `member_search`로 id를 찾아 넘긴다. 툴 설명(jsonschema)에 그 순서를 적는다 | `member_search`가 이미 있다. 이름 해석을 MCP에 넣으면 CLI와 두 벌이 된다 |
| CLI 옵션 | dooray-cli에 생긴 옵션을 그대로 넘긴다(id마다 반복 플래그 등, 이름은 CLI `wiki create --help`가 기준) | 어댑터형 서비스는 CLI를 감싼다(`CLAUDE.local.md`) |
| update 의미 | CLI가 정한 의미(덮어쓰기/추가)를 그대로 따르고 툴 설명에 적는다 | MCP가 의미를 따로 정하지 않는다 |
| CLI 고정 버전 | `services/dooray-mcp/DOORAY_CLI_VERSION`을 참조자 옵션이 든 dooray-cli 릴리스 태그로 올린다 | 옵션 없는 CLI를 받으면 툴이 실패한다 |

## 의존 순서

1. go-platform-cli `cli/dooray` — `wiki create`·`wiki update`에 참조자 옵션 추가 후 `dooray-cli/vX.Y.Z`가 hive-releases에 공개 (#a13110ff. 현행 CLI 소스는 go-platform-cli 모노레포다 — 옛 go-dooray-cli 저장소가 아니다)
2. 이 저장소 — 위 결정대로 `wiki.go` 인자·플래그 전달, `DOORAY_CLI_VERSION` 갱신

## 소유 파일

- `services/dooray-mcp/internal/tools/wiki.go`
- `services/dooray-mcp/internal/tools/register_test.go` (또는 wiki 툴 테스트)
- `services/dooray-mcp/DOORAY_CLI_VERSION`
- `services/dooray-mcp/README.md` 툴 표가 있으면 그 줄
- `CHANGELOG.md`·`changelog/YYYYMMDD.md`

## 완료 기준

- `referrers`를 주면 CLI에 참조자 옵션이 id마다 넘어가고, 생략하면 지금과 같은 인자가 넘어간다(테스트로 확인).
- `services/dooray-mcp`에서 `go vet ./... && go test ./... && go build ./...` 통과.
- 브랜치는 `origin/main`에서 `feat/dooray-wiki-referrers`로 따고 push까지. PR·머지는 계획자가 사람 허락으로 한다.
