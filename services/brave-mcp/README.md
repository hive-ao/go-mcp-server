# brave-mcp

`brave-cli`(`go-platform-cli`의 `cli/brave`)를 MCP(Model Context Protocol) 서버로 감싼다. `brave-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

Brave Search API에는 쓰기·삭제가 없다 — 이 서버는 **읽기 전용**이고 항상-거부 툴이 없다. 닫혀 있는 것은 범용 `api` 툴의 POST·PUT·PATCH뿐이며, 사람이 `~/.config/hive-cli/allow.yaml`의 `brave-cli`에 `api POST`처럼 적어 둔 메서드만 열린다(DELETE는 허용 목록으로도 열리지 않는다). 허용 여부는 CLI가 판단하고, 막히면 CLI의 `not_allowed` 오류가 그대로 돌아간다.

## 사전 준비

`brave-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 소스를 체크아웃해 `cli/brave`에서 `./build.sh`로 직접 빌드
- `BRAVE_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

토큰은 Brave Search API 대시보드의 **구독 토큰**이다. 이 서버는 토큰을 다루지 않고 `brave-cli`가 읽게 둔다 — `BRAVE_CLI_TOKEN` 환경변수, `BRAVE_CLI_CONFIG_DATA`(설정 YAML 전체), `~/.brave-cli/config.yaml`(`token:`) 순. 하이브는 키 저장소의 값을 아래 `config` 명령으로 넣는다. 토큰을 쓰고 지우는 `auth login`·`auth logout`은 툴로 노출하지 않는다.

`brave-cli`에는 프로필이 없다(토큰 하나 = 설정 하나). 그래서 툴에 `profile` 입력이 없다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/brave-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다. `brave-cli`는 자동으로 받지 않는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "brave": {
      "command": "brave-mcp"
    }
  }
}
```

등록 절차·전역 등록·세션 재시작·동작 확인까지 전체 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

CLI 명령마다 툴 하나다(11개).

| 툴 | brave-cli | API | 비고 |
|---|---|---|---|
| `web_search` | `web` | `web/search` | 웹·뉴스·동영상 블록. `result_filter`·`goggles`·`units`·`extra_snippets`·`summary`. 결과 ≤20, `offset` ≤9 |
| `news_search` | `news` | `news/search` | 결과 ≤50 |
| `image_search` | `images` | `images/search` | 결과 ≤200. `safesearch`는 off·strict만 |
| `video_search` | `videos` | `videos/search` | 결과 ≤50 |
| `suggest` | `suggest` | `suggest/search` | `rich`(요금제가 허용할 때) |
| `spellcheck` | `spellcheck` | `spellcheck/search` | |
| `summarize` | `summarize` | `web/search`(summary) → `summarizer/search` | `query` 또는 `key` 중 하나. 요금제가 허용할 때 |
| `local_pois` · `local_descriptions` | `local pois` · `local descriptions` | `local/pois` · `local/descriptions` | `ids`(1~20개, 웹 검색 `locations` 결과의 id). 요금제가 허용할 때 |
| `api` | `api` | 임의 경로 | `path`·`method`(기본 GET)·`fields`(쿼리)·`body`(JSON). POST·PUT·PATCH는 허용 목록, DELETE 불가 |
| `auth_status` | `auth status` | — | 토큰의 출처와 끝 4자만. `verify`는 호출 1회를 쓴다 |

공통 검색 입력: `query`(필수) · `count` · `offset` · `country` · `search_lang` · `ui_lang` · `safesearch` · `freshness`(`pd`·`pw`·`pm`·`py` 또는 `YYYY-MM-DDtoYYYY-MM-DD`) · `spellcheck`. 생략하면 설정 파일의 `country`·`search_lang`·`ui_lang`·`safesearch`가 기본이다.

검색어는 `--` 뒤 위치 인자로 넘긴다 — `-site:example.com`처럼 `-`로 시작해도 CLI가 플래그로 읽지 않는다. 그래서 `--agent --json`은 `--` 앞에 둔다(`climcp.Run`이 아니라 `internal/tools/run.go`의 실행기를 쓰는 이유).

## 호출 한도(429)

요금제마다 초당·월간 호출 한도가 다르다. 넘으면 CLI가 `quota` 오류를 내고 이 서버는 그대로 툴 오류로 돌려준다: `quota: 요금제의 호출 한도를 넘었습니다 … 잠시 뒤 다시 시도하거나 요금제를 확인하세요`. 성공 결과의 `rate_limit`(limit·remaining·reset)이 남은 호출 수를 보여 준다. 요약·지역·추가 발췌처럼 요금제가 허용하지 않는 기능은 `auth`(403)·`invalid_argument`(422) 오류로 온다.

## 하이브 설정 표준 (`config` 명령)

`brave-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `brave-cli`의 설정 파일(`~/.brave-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `token`.
- 칸: `token`(secret, 필수) · `country` · `search_lang` · `ui_lang` · `safesearch`(off·moderate·strict) · `timeout`(초). 프로필이 없어 하나뿐인 프로필 `default`로 나온다(`schema`의 `profiles:false`).
- `brave-cli`는 키를 설정 파일 **최상위**에 둔다(`token:`, `country:` …) — `default:` 섹션이 아니다. `output`·`agent`·`base_url` 같은 스키마 밖의 키와 주석은 `apply` 뒤에도 그대로다.
- `config schema|get|export|apply`는 `brave-cli` 없이 동작한다. `config verify`만 `brave-cli web brave --count 1`을 실행해 토큰을 확인한다 — **요금제 호출 1회를 쓴다**. 토큰이 없거나 거절되면 `ok:false`와 안내이고 종료 코드는 0이다.
- `apply`: `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(토큰은 필수라 빈 값이면 오류). 새 설정에 토큰이 없으면 아무것도 쓰지 않고 오류다. 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
- `HIVE_CLI_CONFIG`(`apply` JSON 전체)를 환경 변수로 주면 파일을 쓰지 않고 시작할 때 한 번 `BRAVE_CLI_CONFIG_DATA`로 바꿔 `brave-cli`에 넘긴다. 이때 `config`는 `schema`만 돌고 나머지는 종료 코드 2(`env_config`)로 거절한다.

## 확인 상태

테스트는 가짜 `brave-cli`(셸 스크립트)와 httptest 가짜 API 기준이다. `BRAVE_MCP_CLI_BIN`에 실제 `brave-cli`를 주면 CLI 명령 목록 대조와 가짜 API 통합 테스트가 함께 돈다. 실계정 라이브 호출은 하지 않았다.
