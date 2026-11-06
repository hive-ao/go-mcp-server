# 하이브 설정 표준 접점 — `config` 명령 (2026-11-05)

상태: G1 할일 등록(`#aa59659a`, 원문 hive `#952d5285` 사람 승인). 계약 정본은 hive 저장소 `docs/design-mcp-cli-standard.md` 「표준 접점 — `config` 명령」이다. 이 문서는 그 계약을 이 저장소에서 어떻게 구현하는지만 적는다.

## 요구 (사람 원문 그대로)

- 「mcp 나 cli 는 하이브에 대해 모른다. 그냥 능력을 제공할 뿐이다.」
- 「2. [하이브 설정] -> [하이브 표준 -> 표준 준수 구현 랩핑 [원본 mcp cli]]」 — 사람 결정: 공식 프로그램은 2번(각 `*-mcp` 래퍼가 표준을 구현한다).
- 「해당 프로그램이 설정을 가지고있지만 이것을 하이브 설정에서 제어하고 보관할수있도록」

## 지금 상태 (origin/main `111071a` 실측)

- `*-mcp`의 `cmd/main.go`는 인자 없이 MCP stdio 서버만 띄운다. 하위 명령이 없다.
- `dooray-cli`(go-platform-cli `cli/dooray`)의 설정은 `~/.config/dooray-cli/config.yaml`이다. 모양은 `default.profile` + `profiles.<이름>.{host,token,web,adminHost,adminToken,fileHost}` + 회사(테넌트)별 `admins.<테넌트>.{adminToken,adminHost}` + 전역 `output`·`agent`·`cache`. 옛 단일 계정(`dooray.host/token`)도 읽힌다. 테넌트는 API 토큰의 `:` 앞부분이다.
- `dooray-cli`의 설정 명령은 `config init`(프로필 하나 쓰기, 다른 키 보존)과 `config profile list`(비밀 없음)뿐이다. 프로필 지우기·비밀 내보내기는 없다.
- 하이브 카탈로그(`hive-node-packages/mcp/dooray.json`)는 `method: init` + 칸 `host`·`token`·`admin_token`이다.

## 결정 (계획자 판단)

1. **진입점**: `dooray-mcp config <schema|get|export|apply|verify>`. 첫 인자가 `config`이면 표준 명령을 실행하고 끝난다. 아니면 지금처럼 MCP stdio 서버를 띄운다. 🔴 `config` 명령은 MCP 도구로 내놓지 않는다(계약 원칙 7).
2. **공통 틀은 `pkg/climcp`에 둔다**(새 파일, 예: `config.go`). 틀이 맡는 것: 하위 명령 분기, JSON 한 덩어리 표준 출력, `apply` 입력을 표준 입력에서 읽기, 오류는 종료 코드 ≠ 0 + `{"error":{"code","message"}}`, `schema`의 `standard: 1`, 원본 파일 백업(`<경로>.bak-<YYYYMMDDHHMMSS>`) 도우미. 서비스는 어댑터만 단다 — 스키마, 원본 설정 읽기(비밀 포함 여부), 상태 전체 적용(바뀐 것·백업 경로), 연결 확인. 틀은 YAML 같은 파일 형식을 모른다.
3. **dooray 어댑터는 원본 YAML을 직접 읽고 쓴다** — `dooray-cli config init`을 부르지 않는다. 이유: `apply`는 프로필 지우기, `export`는 비밀 읽기가 필요한데 CLI에 둘 다 없다. CLI에 넣으면 go-platform-cli 변경·릴리스가 먼저 필요하다. 계약 원칙 3도 래퍼가 「원본 CLI 설정을 읽고 쓰는 일을 맡는다」로 정했다. 대가로 파일 형식 지식이 CLI와 래퍼 두 곳에 생긴다. 그래서 시험 기준 파일은 `cli/dooray/config.yaml.example`의 모양을 따른다.
   - 경로: 기본 `~/.config/dooray-cli/config.yaml`. 시험·다른 경로용으로 `config` 명령에 `--config <경로>`를 둔다.
   - YAML은 `yaml.v3` 노드 트리로 고친다. 스키마 밖의 키(`fileHost`·`adminHost`·`output`·`agent`·`cache`·주석·다른 테넌트의 `admins`)는 그대로 둔다. 파일은 새로 만들면 권한 600이다.
4. **dooray 스키마**: `profiles: true`. 칸은 지금 카탈로그와 같은 넷이다 — `host`(text, 필수, 기본 `https://api.dooray.com`), `web`(text, 선택), `token`(secret, 필수, 「형식 테넌트ID:토큰」), `admin_token`(secret, 선택, 회사당 하나). `lists`는 없다.
5. **dooray 값의 매핑**
   - `get`·`export`: 프로필마다 `values{host,web}`를 낸다. `default`는 `default.profile`(없으면 옛 `dooray.profile`, 그것도 없으면 `default`)과 같은 프로필이다. `secrets_set`에는 `token`(값이 있으면), `admin_token`(그 프로필 토큰의 테넌트에 `admins` 항목이 있으면)이 들어간다. `export`만 비밀 값을 담는다. 옛 단일 계정 파일은 프로필 `default` 하나로 읽는다.
   - `apply`: 들어온 프로필 집합이 곧 `profiles`가 된다 — 없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다. `default.profile`은 `default: true`인 프로필로 쓴다. `admin_token`은 그 프로필 토큰의 테넌트 `admins.<테넌트>.adminToken`에 쓴다.
   - 비밀 값이 입력에 없으면(키 자체가 빠지면) 같은 이름 프로필의 기존 값을 유지한다. 새 프로필인데 필수 비밀이 없으면 아무것도 쓰지 않고 오류를 낸다. 🔴 이 「빠진 비밀은 유지」는 계약에 적혀 있지 않은 해석이다 — 구현하며 hive `#952d5285` 스레드에 알린다.
   - 옛 단일 계정 파일에 `apply`하면 `profiles` 모양으로 옮겨 쓴다(백업 후).
   - **멱등**: 결과가 지금 파일과 같으면 쓰지 않는다. 그때 `changed: []`·`backup: ""`이다. 바뀌면 백업한 뒤 쓴다. `changed`는 바뀐 프로필·키 이름만 담고 비밀 값은 담지 않는다.
6. **`verify [--profile <이름>]`**: `dooray-cli --profile <이름> member me`를 기존 `climcp.Run` 경로로 부른다. 성공하면 `{ok:true, message, detail}`(detail에 이름 정도)를 낸다. 실패하면 `ok:false`와 CLI 오류 메시지를 낸다. 연결 실패는 종료 코드 0이다 — 명령 자체가 실패한 것이 아니다.
7. **범위**: 이번 할일은 `pkg/climcp` 틀과 dooray-mcp 하나다(계약의 「dooray로 틀을 굳힌다」). 나머지 서비스와 sshman-mcp(터널 = `lists`, `ai_writable:false`, go-sshman `--agent` 계약 위)는 이 할일이 끝난 뒤 계획자가 `--from`으로 잇는다.
8. **릴리스**: 이 저장소 태그(`mcp/v…`)는 버전 올리기라 사람 몫이다. 작업자는 커밋과 작업 브랜치 push까지만 한다.

## 작업 — G1 (`#aa59659a`)

- 브랜치: `feat/config-standard`(origin/main에서 땄다).
- 소유 파일: `pkg/climcp`의 새 config 파일과 그 시험, `services/dooray-mcp/cmd/main.go`, `services/dooray-mcp/internal/config/`(새 어댑터), `services/dooray-mcp/go.mod`·`go.sum`(yaml.v3), `services/dooray-mcp/README.md`(「하이브 설정 표준」 절), `CHANGELOG.md`·`changelog/20261105.md`.
- 완료 기준:
  - [ ] `dooray-mcp config schema|get|export|apply|verify`가 계약 표의 입출력 모양대로 동작한다(시험).
  - [ ] `apply` 뒤 스키마 밖의 키·주석·다른 테넌트 `admins`가 보존된다. 같은 입력을 두 번 넣으면 두 번째는 `changed: []`이고 백업이 없다(시험).
  - [ ] `get` 출력에 비밀 값이 없다. `export`에만 있다(시험).
  - [ ] 프로필 삭제·이름 바꾸기·기본 바꾸기·옛 단일 계정 파일 옮기기가 시험으로 확인된다.
  - [ ] MCP 도구 목록에 config 관련 도구가 없다(`register_test` 등 기존 시험 통과).
  - [ ] 계약과 어긋나는 점(결정 5의 비밀 유지 해석 포함)을 hive `#952d5285`에 `hivectl todo thread`로 알렸다.
  - [ ] `make build test`(또는 저장소의 빌드·시험 명령)가 통과한다. CI는 꺼져 있어 로컬로 검증한다.

## 다음 (G1 뒤)

- 나머지 `*-mcp`의 표준 구현과 sshman-mcp 터널 목록 — 할일로 잇는다.
- 릴리스 태그는 사람 결정 뒤. 그 다음 hive-node-packages N1(`#06ec2bf6`)이 명세를 `method: standard`로 바꾼다.

## 작업 — G5 실바이너리 스모크 (`#0900ff9d`)

feat/config-standard 17c816b 기준으로 빌드한 `*-mcp` 13개(`~/.cache/go-mcp-smoke/bin/`)에 `config schema|get|verify`를 돌렸다. 실제 설정은 읽기만 했고 `apply`는 돌리지 않았다. 어댑터 코드는 고치지 않았다.

| 서비스 | verify | 비고 |
|---|---|---|
| dooray | ok | detail에 id·name·userCode. 프로필 default·syaku, get에 token은 `secrets_set`로만 |
| aws | ok | `whoami`의 detail 키는 `account`·`arn`이라 어댑터 해석과 맞다 |
| sshman | ok | 터널 14개, 호스트는 `lists.hosts`로 나온다 |
| github | ok | detail에 login·name |
| gitlab | ok | |
| grafana | ok | |
| sonarqube | ok | |
| ga4 | ok | 자격증명 파일 경로만 values에 나온다(내용 아님) |
| cloudflare | 건너뜀 | 이 기계에 설정 없음(`get`이 빈 프로필). verify 실패는 CLI의 「api_token 없음」 — 외부 원인 |
| kafka | 건너뜀 | 설정 없음(bootstrap 서버 미설정) |
| youtube | 건너뜀 | 설정 없음(OAuth 클라이언트 파일 없음) |
| slack | 건너뜀 | 설정 없음(봇 토큰 없음) |
| mariadb | 건너뜀 | 설치된 `mariadb-cli`가 `--json`을 모르고 설정 파일도 읽지 않는 옛 버전(`unknown flag: --json`). 어댑터 오류가 아니라 설치본이 표준 접점 이전 버전 — 새 `mariadb-cli`를 설치한 뒤 다시 확인 |

- 모든 `get` 출력에 비밀 값이 없다(`secrets_set`에 키 이름만).
- 후속: 새 `mariadb-cli` 설치 뒤 mariadb verify 재스모크, 설정이 생기는 cloudflare·kafka·youtube·slack는 그때 재스모크.
