# telegram-mcp — 텔레그램 봇 API·계정 API MCP

## 📌 업무 지침

- 구조: `go-platform-cli/pkg/telegram`(클라이언트) → `go-platform-cli/cli/telegram`(`telegram-cli`) → `services/telegram-mcp`(`pkg/climcp`). MCP는 SDK를 import하지 않고 CLI를 서브프로세스로 부른다.
- 비밀(봇 토큰·api id·api hash·로그인 세션)의 정본은 하이브 키 저장소다. `config schema`가 4칸을 `kind:secret`으로 선언한다. 계정 첫 로그인(전화번호·코드·2단계 비밀번호)은 대화형이라 사람이 터미널에서 `telegram-cli auth login`을 한 번 하고, 하이브가 `config export`로 세션을 들여온다.
- 되돌릴 수 없는 `bot_delete`·`auth_logout`은 CLI의 허용 목록(`~/.config/hive-cli/allow.yaml`)이 기본으로 막는다. 범용 `api`는 `get*`만 열려 있고 나머지는 허용 목록에 `api <메서드>`가 있어야 한다.
- 계정 API를 자동화에 쓰면 텔레그램이 계정을 제한할 수 있다. 보내기 간격·FLOOD_WAIT 대기는 `telegram-cli`가 지킨다.

## 구조

툴 목록·입력은 `services/telegram-mcp/README.md`, CLI 명령 대조 시험은 `internal/tools/register_test.go`, `config`는 `internal/config`.

## ✅ 결과

- 툴 29개, `config` 표준 구현·시험 통과(`go vet`·`go test`). `telegram-cli`는 go-platform-cli `cli/telegram`(할일 #3f30f553)에 있다.
- 라이브 확인(실제 봇 토큰·계정 로그인)은 사람 계정이 필요해 완료 조건에 넣지 않았다.
