# cloudflare-mcp

`cloudflare-cli`(`go-platform-cli`의 `cli/cloudflare`)를 MCP(Model Context Protocol) 서버로 감싼다. `cloudflare-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

조회 전용 툴 6개와 쓰기 툴 하나(`dns_record_create`, 추가 전용 — 같은 타입·이름이 있으면 만들지 않고 오류)를 노출한다. 레코드 수정·삭제는 없고 `dns_record_delete`는 항상 거부된다.

## 사전 준비

`cloudflare-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 저장소를 clone해 `cli/cloudflare`에서 `./build.sh`로 빌드
- `CLOUDFLARE_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`cloudflare-cli` 자체의 설정(`~/.cloudflare-cli/config.yaml` 또는 `CLOUDFLARE_CLI_*` 환경변수)이 되어 있어야 한다. API 토큰 발급과 필요한 권한은 `go-platform-cli`의 `cli/cloudflare/README.md`를 따른다. 이 서버는 자격증명을 다루지 않는다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처를 감지해 `~/.local/bin/cloudflare-mcp`에 설치한다 (sudo 불필요). 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "cloudflare": {
      "command": "cloudflare-mcp"
    }
  }
}
```

전체 등록 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`zone_list`, `zone_view`, `dns_record_list`, `dns_record_create`, `worker_list`, `pages_project_list`, `pages_deployment_list`, `dns_record_delete`(항상 거부)

모든 툴은 `profile`(CLI 프로필 = 계정)을 받고, 비우면 기본 프로필을 쓴다. `zone`은 존 ID 또는 도메인 이름이다. 목록은 `limit` 기본 50·최대 500(배포는 기본 10)이다.
