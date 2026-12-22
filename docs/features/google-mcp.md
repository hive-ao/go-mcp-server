# google-mcp — 구글 워크스페이스(지메일·챗·캘린더·드라이브·킵) MCP

## 📌 업무 지침

- 계정은 프로필마다 고른다. 연결 방식은 공용 앱 로그인(지메일·챗·캘린더), 내 클라이언트 로그인, 키 직접 입력 셋이고 한 설정에 섞을 수 있다. 공용 앱의 id·비밀은 이 저장소에 두지 않는다(`google-cli`가 가진다). `client_secret`·`refresh_token`은 비밀 값 — 하이브 키 저장소가 정본이고 설정 칸은 `kind:secret`이다.
- 서비스 API를 넓게 덮는다(CLI 명령 전부 + 범용 `api`). 되돌릴 수 없는 명령은 CLI 허용 목록이 막는다.
- 챗·킵은 워크스페이스 계정 전용으로 추정 — 개인 계정이면 CLI가 `account_type` 오류와 안내를 낸다.
- 동의 범위는 제품별 칸(`scope_*`)으로 최소 범위를 고른다.

## 구조

`go-platform-cli/pkg/google`(API 클라이언트) → `go-platform-cli/cli/google` → `services/google-mcp`(`pkg/climcp`). 툴 목록은 `services/google-mcp/README.md`, 목록 대조 시험은 `internal/tools/register_test.go`.

## ✅ 결과

- 툴 70개, `config` 표준 구현·시험 통과(`go vet`·`go test`). 목록 대조 시험이 `google-cli` 명령 전부를 덮는다.
- 2026-12-22 프로필과 로그인 방식: 가짜 토큰·대역 CLI 시험과 실제 `google-cli`(go-platform-cli `ef32d2f50`) 확인까지 했다. 방식 표는 `services/google-mcp/README.md`.
- 라이브 확인(실계정 OAuth 로그인)은 사람 계정이 있어야 하므로 이 단계에 넣지 않았다.
