# google-mcp — 구글 워크스페이스(지메일·챗·캘린더·드라이브·킵) MCP

## 📌 업무 지침

- OAuth 클라이언트는 사용자가 자기 구글 클라우드 프로젝트에 만든 것을 쓴다(공용 앱 심사 안 함). `client_secret`·`refresh_token`은 비밀 값 — 하이브 키 저장소가 정본이고 설정 칸은 `kind:secret`이다.
- 서비스 API를 넓게 덮는다(CLI 명령 전부 + 범용 `api`). 되돌릴 수 없는 명령은 CLI 허용 목록이 막는다.
- 챗·킵은 워크스페이스 계정 전용으로 추정 — 개인 계정이면 CLI가 `account_type` 오류와 안내를 낸다.
- 동의 범위는 제품별 칸(`scope_*`)으로 최소 범위를 고른다.

## 구조

`go-platform-cli/pkg/google`(API 클라이언트) → `go-platform-cli/cli/google` → `services/google-mcp`(`pkg/climcp`). 툴 목록은 `services/google-mcp/README.md`, 목록 대조 시험은 `internal/tools/register_test.go`.

## ✅ 결과

- 툴 70개, `config` 표준 구현·시험 통과(`go vet`·`go test`). 목록 대조 시험이 `google-cli` 명령 전부를 덮는다.
- 라이브 확인(실계정 OAuth 로그인)은 사람 계정이 있어야 하므로 이 단계에 넣지 않았다.
