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

## 하이브 설정 표준 (`config` 명령)

`cloudflare-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `cloudflare-cli`의 설정 파일(`~/.cloudflare-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `api_token`.
- 칸: `api_token`(secret, 필수)·`account_id`(text).
- 프로필은 `profiles.<이름>`만이다. 기본 프로필은 `default.profile`.
- `config schema|get|export|apply`는 `cloudflare-cli` 없이 동작한다. `config verify [--profile <이름>]`만 `cloudflare-cli zone list`를 실행해 연결을 확인한다(실패는 `ok:false`, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다(없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다). `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 새 프로필에 필수 값이 없으면 아무것도 쓰지 않고 오류다. 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
