# ga4-mcp

`ga4-cli`(`go-ga4-cli`)를 MCP(Model Context Protocol) 서버로 감싼다. `ga4-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

`ga4-cli`의 내부 SDK(`go-integrations-sdk/pkg/ga4`)가 조회 전용이라 노출 툴 전부 읽기 전용이다.

## 사전 준비

`ga4-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-ga4-cli` 소스를 체크아웃해 `./build.sh`로 빌드
- `GA4_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`ga4-cli` 자체의 설정(`~/.ga4-cli/config.yaml` 또는 `GA4_CLI_*` 환경변수)이 되어 있어야 한다. 서비스 계정 키 준비·GA 속성에 뷰어로 추가하는 절차는 `go-ga4-cli`의 README를 따른다. 이 서버는 자격증명을 다루지 않는다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처를 감지해 `~/.local/bin/ga4-mcp`에 설치한다 (sudo 불필요). 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "ga4": {
      "command": "ga4-mcp"
    }
  }
}
```

전체 등록 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`account_summaries`, `property_view`, `metadata`, `report_run`, `realtime_report`, `compatibility_check`

모든 툴은 `property`(숫자 또는 `properties/숫자`)를 받고, 비우면 CLI의 기본 속성을 쓴다. 보고서는 `limit` 기본 100·최대 1000이며 응답에 `row_count`(전체 행 수)와 `truncated`가 담긴다.
