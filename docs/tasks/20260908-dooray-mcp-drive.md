# dooray-mcp 드라이브(Drive) 툴 추가

## 배경

사용자가 두레이 드라이브 연동을 SDK·CLI·MCP 세 저장소 모두에 요청(2026-09-08). `go-integrations-sdk`(`pkg/dooray/drive.go`, `docs/tasks/20260908-dooray-drive-sdk.md`) → `go-dooray-cli`(`drive`/`drive file`/`drive folder`/`drive shared-link`, `docs/tasks/20260908-dooray-drive-cli.md`) 순서로 먼저 구현된 뒤, 이 저장소(`dooray-mcp`)에 MCP 툴로 노출했다.

## 범위 — 추가한 툴

`internal/tools/drive.go`(신규) 16개 + `internal/tools/delete.go`에 항상-거부 2개 추가. 매핑은 `services/dooray-mcp/README.md`의 "노출 툴" 절, 근거는 `docs/mcp-design.md`의 "dooray-mcp" 절(2026-09-08 항목) 참고.

## 설계 결정 — 바이너리 파일 전송 헬퍼가 새로 필요했던 이유

기존 `climcp.RunWithTempFile`(마크다운 전용)은 두 가지를 못 한다: (1) 고정 파일명(`climcp-*.md`)이라 업로드 시 Dooray에 저장될 실제 파일명이 훼손되고, (2) 다운로드는 "CLI에 파일을 써서 넘기는" 방향이 아니라 "CLI가 쓴 파일을 다시 읽어야" 하는 반대 방향이라 표현할 방법이 없다.

- `pkg/climcp/namedfile.go`(`RunWithNamedFile`) + `RegisterCLIToolWithNamedFile`: 지정한 파일명 그대로 임시 파일을 만들어 넘긴다. `drive_file_upload`/`drive_file_update`가 사용.
- `pkg/climcp/outputfile.go`(`RunWithOutputFile`) + `RegisterCLIToolWithOutputFile`: `--output <임시경로>`를 자동으로 붙여 실행한 뒤 그 파일을 다시 읽어 삭제, CLI 메타데이터 + base64 내용을 하나의 JSON으로 합쳐 반환. `drive_file_download`가 사용.
- 둘 다 Dooray 전용이 아니라 `pkg/climcp`(공유 패키지)에 두었다 — 파일 경로를 주고받는 CLI 래핑은 다른 서비스에도 재발할 수 있는 일반적인 상황이다.
- MCP 입출력은 텍스트뿐이라 파일 내용은 양방향 모두 base64로 오간다(`content_base64` 필드).

## 오픈 이슈 (SDK/CLI 쪽에서 상속)

SDK가 아직 실 Dooray 토큰으로 검증되지 않아(`go-integrations-sdk/docs/tasks/20260908-dooray-drive-sdk.md`의 "오픈 이슈"), 이 저장소의 드라이브 툴 검증도 fake-CLI 셸 스크립트 기반 단위 테스트로만 했다 — 실제 `dooray-cli` 바이너리·Dooray API를 대상으로 한 종단 검증은 남아 있다.

## 작업 순서

- [x] `pkg/climcp`: `RunWithNamedFile`/`RegisterCLIToolWithNamedFile`, `RunWithOutputFile`/`RegisterCLIToolWithOutputFile` 추가 + 단위 테스트
- [x] `services/dooray-mcp/internal/tools/drive.go` 신설 — 16개 툴 등록
- [x] `internal/tools/delete.go`에 `drive_file_delete`/`drive_shared_link_delete` 항상-거부 스텁 추가
- [x] `internal/tools/register.go`에 `registerDrive` 등록, `register_test.go`의 `wantCount`(40→58) 갱신 + 업로드/다운로드 서브테스트 추가
- [x] `go build`/`go vet`/`gofmt`/`go test` — `pkg/climcp`, `services/dooray-mcp` 및 저장소 전체(`make build`/`make test`) 통과
- [x] `services/dooray-mcp/README.md`, 루트 `README.md`, `docs/mcp-design.md` 갱신
- [ ] 실 `dooray-cli` 바이너리 + 실 Dooray 토큰으로 종단 검증 — SDK 오픈 이슈 확정 후 진행
