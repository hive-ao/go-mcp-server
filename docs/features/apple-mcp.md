# apple-mcp — 맥 Mail·Notes·Calendar·iCloud 드라이브 MCP

## 📌 업무 지침

- 계정 키가 없다 — 인증은 맥 권한이다. 비밀 칸·SDK·범용 `api` 툴을 만들지 않는다(공개 HTTP API 없음).
- 되돌릴 수 없는 동작(메일 보내기·드라이브 덮어쓰기)은 CLI 허용 목록이 막고, 삭제는 항상-거부 스텁이다.
- 캘린더는 CLI가 osascript로 처리한다(EventKit·cgo 없음 — 맥 앱 제어 권한 하나로 통일).

## 구조

`go-platform-cli/cli/apple` → `services/apple-mcp`(`pkg/climcp`). 툴 목록은 `services/apple-mcp/README.md`, 목록 대조 시험은 `internal/tools/register_test.go`.

## ✅ 결과

- 툴 16개 + 거부 스텁 4개, `config` 표준 구현·시험 통과(`go vet`·`go test`).
- 라이브 확인(실제 맥 권한 창)은 맥 실기에서 사람이 한다.
