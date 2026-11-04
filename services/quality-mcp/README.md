# quality-mcp

`quality-cli`(`go-platform-cli`의 `cli/quality`)를 MCP(Model Context Protocol) 서버로 감싼다. `quality-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

이미 만들어진 커버리지 보고서(JaCoCo XML·Cobertura XML·lcov·Go coverprofile)를 읽기만 한다. 테스트를 실행하지 않으므로 보고서는 프로젝트의 평소 명령으로 먼저 만든다(`go test -coverprofile=cover.out ./...`, `./gradlew test jacocoTestReport`, `vitest --coverage` 등).

## 사전 준비

`quality-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 저장소를 clone해 `cli/quality`에서 `./build.sh`로 빌드
- `QUALITY_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`quality-cli`는 설정 파일이 없고 자격증명도 쓰지 않는다. `git`이 PATH에 있어야 바뀐 줄을 계산한다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처를 감지해 `~/.local/bin/quality-mcp`에 설치한다 (sudo 불필요). 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "quality": {
      "command": "quality-mcp"
    }
  }
}
```

전체 등록 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`coverage_summary`, `coverage_uncovered_changes`

두 툴 모두 대상 저장소의 절대 경로 `path`가 필수다. `reports`를 비우면 흔한 위치에서 보고서를 찾고, 못 찾으면 보고서를 먼저 만들라는 오류를 낸다. `coverage_uncovered_changes`는 `base`(기본 `origin/main`) 대비 커밋·미커밋·추적 전 새 파일의 바뀐 줄 중 실행되지 않은 줄을 파일별 범위로 돌려준다. 소스 본문은 싣지 않는다.
