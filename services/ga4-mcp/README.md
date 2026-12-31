# ga4-mcp

`ga4-cli`(`go-platform-cli`의 `cli/ga4`)를 MCP(Model Context Protocol) 서버로 감싼다. `ga4-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

`ga4-cli`의 내부 SDK(`go-integrations-sdk/pkg/ga4`)가 조회 전용이라 노출 툴 전부 읽기 전용이다.

## 사전 준비

`ga4-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 소스를 체크아웃해 `cli/ga4`에서 `./build.sh`로 빌드
- `GA4_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`ga4-cli` 자체의 설정(`~/.ga4-cli/config.yaml` 또는 `GA4_CLI_*` 환경변수)이 되어 있어야 한다 — 아래 「자격증명 준비」. 이 서버는 자격증명을 다루지 않는다.

`ga4-cli`는 연결 프로필(구글 계정 로그인 또는 서비스 계정 키 + 기본 속성 한 묶음 = 프로필 한 개)을 여럿 둘 수 있다. 이 서버의 모든 툴은 선택 입력 `profile`을 받아 CLI에 전역 플래그 `--profile <이름>`으로 넘긴다. 생략하면 `--profile`을 붙이지 않아 CLI의 기본 프로필을 쓴다. `profile_list` 툴이 설정된 프로필(이름·기본 여부)을 알려 준다. `--profile`은 `internal/tools` 각 입력 구조체가 `climcp.ProfileInput`을 임베드하면 `pkg/climcp`가 한 곳에서 붙인다. 프로필을 지원하는 `ga4-cli`(v0.2.0 이상)여야 동작한다(생략하면 구버전도 그대로 동작).

## 자격증명 준비

가장 간단한 길은 「구글 로그인」이다 — 하이브 클라우드를 거쳐 조회 권한에 동의하고 키는 만들지 않는다(설정 화면에서 로그인하거나 `ga4-cli auth login --profile <이름>`). 아래 서비스 계정 키는 이미 만든 연결이나 사람 계정 없이 도는 곳을 위한 길이다.

### 서비스 계정 키


GA4 API는 서비스 계정 키(JSON)로 인증한다. 그 서비스 계정을 GA4 속성에 「뷰어」로 추가해야 데이터가 보인다.

### 1. Google Cloud — 서비스 계정과 키 만들기 (https://console.cloud.google.com)

1. 프로젝트를 고르거나 새로 만든다.
2. 「API 및 서비스 › 라이브러리」에서 **Google Analytics Data API**와 **Google Analytics Admin API**를 각각 「사용」으로 켠다.
3. 「IAM 및 관리자 › 서비스 계정 › 서비스 계정 만들기」 — 이름은 예를 들어 `ga4-reader`. 프로젝트 역할은 주지 않아도 된다.
4. 만든 서비스 계정 › 「키 › 키 추가 › 새 키 만들기 › JSON」 — JSON 파일이 내려받아진다. 이것이 키다.
5. 서비스 계정 이메일(`ga4-reader@<프로젝트>.iam.gserviceaccount.com`)을 복사해 둔다.

키 만들기가 막히면 조직 정책(`iam.disableServiceAccountKeyCreation`)이 키 생성을 금지한 경우다. 정책 관리자에게 예외를 요청하거나, 정책이 없는 프로젝트에서 서비스 계정을 만든다 — GA4 권한은 이메일로 주는 것이라 서비스 계정이 어느 프로젝트에 있든 상관없다.

### 2. GA4 — 권한 주기 (https://analytics.google.com)

1. 「관리 › 속성 › 속성 액세스 관리」 › 「+ › 사용자 추가」.
2. 서비스 계정 이메일을 넣고 역할을 **뷰어**로 준다.
3. 「관리 › 속성 설정」에서 **속성 ID**(숫자)를 확인한다.

### 3. 이 PC에 설정하기

```bash
mkdir -p ~/.ga4-cli && chmod 700 ~/.ga4-cli
mv ~/Downloads/<받은파일>.json ~/.ga4-cli/key.json
chmod 600 ~/.ga4-cli/key.json
ga4-cli config init --credentials-file ~/.ga4-cli/key.json --property <속성ID>
ga4-cli account summaries   # 계정·속성이 나오면 성공
```

- `account summaries`가 `auth` 오류면 키 경로·API 사용 설정을, 결과가 비면 GA4 속성에 서비스 계정을 뷰어로 추가했는지 확인한다.
- 키 파일은 메신저·저장소에 올리지 않는다. 다른 PC에서는 키를 옮기기보다 그 PC용 키를 새로 만드는 편이 낫다.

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

`account_summaries`, `property_view`, `metadata`, `report_run`, `realtime_report`, `compatibility_check`, `profile_list`

`profile_list`를 뺀 모든 툴은 `profile`(생략하면 기본 프로필)을 받는다. `account_summaries`·`profile_list`를 뺀 툴은 `property`(숫자 또는 `properties/숫자`)를 받고, 비우면 CLI의 기본 속성을 쓴다. 보고서는 `limit` 기본 100·최대 1000이며 응답에 `row_count`(전체 행 수)와 `truncated`가 담긴다.

## 하이브 설정 표준 (`config` 명령)

`ga4-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `ga4-cli`의 설정 파일(`~/.ga4-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `login` 「구글 로그인」(넣는 칸 없음) · `key` 「서비스 계정 키」(`credentials_file`). 로그인의 `ready`·`ready_services`·`not_ready_reason`은 `ga4-cli auth builtin`의 답이다. CLI가 `webReturn`을 답하면 구글 로그인에만 `web_return: true`가 붙는다(다른 기기 브라우저에서 로그인을 끝낼 수 있는 판이라는 뜻, `ready`와 무관).
- 칸: `credentials_file`(file — 있으면 로그인보다 먼저 쓴다)·`default_property`(text)·`refresh_token`(secret, 로그인이 채운다).
- 프로필은 `profiles.<이름>`이고, `profiles.default`가 없으면 `default` 구획의 칸이 프로필 `default`다. 기본 프로필은 `default.profile`.
- 로그인 토큰의 프로필은 `builtin_client: true`로 적는다. `HIVE_CLI_CONFIG`가 있으면 파일 대신 그 내용을 `GA4_CLI_CONFIG_DATA`로 `ga4-cli`에 넘긴다(디스크에 쓰지 않음). `config export`는 `ga4-cli`가 가진 토큰을 프로필마다 싣고, `config get`은 토큰을 내지 않는다.
- `config get|apply`는 `ga4-cli` 없이 동작한다(로그인 준비 여부와 `export`의 토큰만 CLI에 묻는다). `config verify [--profile <이름>]`만 `ga4-cli account summaries`를 실행해 연결을 확인한다(실패는 `ok:false`, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다(없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다). `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 새 프로필에 필수 값이 없으면 아무것도 쓰지 않고 오류다. 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
