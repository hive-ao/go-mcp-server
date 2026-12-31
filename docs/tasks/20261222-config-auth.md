# `config schema`의 인증 방식(`auth`)과 로그인 토큰 싣기 (2026-12-22)

원문 hive `#029a3172`(사람 승인), 이 저장소 몫 `#df5af70b`. 전체 계획의 정본은 hive 저장소 `docs/tasks/20261222-mcp-login-connections.md`(조각 F)다. 이 문서는 그 계약을 이 저장소에서 어떻게 구현하는지만 적는다.

## 요구 (사람 2026-12-22, 그대로)

- 「하이브에서 만든 mcp 들은 둘다 되도록 해야겟네 로그인이나 액세스키 사용」
- 「자동화 앱에서 비서 앱에서 하이브 세션에서 같은 것을 사용한다고 그렇게 개발해야한다」
- 「같은 계정은 아니야 앱마다 다를수있어 그레서 프로필이 있는거잖나」

아래는 모두 계획자 판단이다. 사람이 뒤집으면 바꾼다.

## 범위 (2026-12-22에 좁힘)

사람 지시(그대로, `#029a3172` 스레드 19778): 「우선 비서앱에 필요한 mcp 만 대상으로 해」. 비서 앱이 쓰는 것은 dooray와 google(지메일·구글 챗)이다. dooray는 지금 토큰 방식 그대로라 남은 일은 **google 로그인**뿐이다. youtube·m365·github·gitlab·ga4 로그인은 미룬다 — 아래 절은 다시 할 때 쓰도록 남긴다. 끝난 커밋은 되돌리지 않는다.

## 지금 (`2676710` 코드 확인)

- `ConfigSchema`(`pkg/climcp/config.go`)에 `auth`가 없다. `config`를 구현한 래퍼는 21개, 없는 stdio 래퍼는 7개(client·docker·git·quality·sqlite·sysman·terraform)다.
- `Schema()`를 직접 만드는 곳은 apple·dooray·diskman·sshman 넷이고 나머지는 `YAMLConfig.Schema()`다.
- youtube·google·m365는 `LayoutFlat`(`profiles:false`, 계정 하나)이다. 원본 CLI 설정에도 `profiles` 맵이 없고 `--profile`은 토큰 파일 이름만 바꾼다. 설정 값으로 받는 토큰은 하나뿐이라, 지금 구조로는 로그인 프로필과 키 프로필을 섞을 수 없다.
- youtube는 비밀 칸이 없고 `YOUTUBE_CLI_CONFIG_DATA`에도 토큰 자리가 없다. youtube·m365·ga4는 `env_config`도 내지 않는다.
- `YAMLConfig.desired`는 `Required` 칸이 비면 `apply`·`HIVE_CLI_CONFIG`를 거절한다. google은 `client_id`·`client_secret`·`refresh_token`이 모두 필수라, 공용 앱 로그인 프로필은 지금 규칙으로 넣을 수 없다.
- 되돌릴 수 없는 명령의 허용 목록은 CLI의 `pkg/guard`가 명령 경로로 판정한다. 인증 방식을 보지 않는다.

## 결정 1 — `auth`의 모양과 규칙

- `pkg/climcp`에 `ConfigAuth{method, id, label, fields, fills, ready}`를 두고 `ConfigSchema.Auth`로 낸다. `method`는 `login`·`key`. `id`는 같은 `method`가 둘 이상일 때만 적는다. `fields`는 늘 배열로, `auth`는 늘 배열로 낸다(계정이 없으면 `[]`, 키가 빠지지 않는다).
- `YAMLConfig`에 `Auth []ConfigAuth` 칸을 더하고 `Schema()`가 싣는다. 직접 만드는 네 어댑터는 자기 `Schema()`에서 싣는다.
- `fields`·`fills`에는 스키마에 있는 칸만 적는다. `fills`는 `kind:secret`만 된다. 이 둘은 `configtest`가 모든 래퍼에서 지킨다.
- 어느 방식에도 없는 칸(주소·기본 속성·표시 설정)은 방식과 무관한 공통 칸이다.
- **`required` 값은 바꾸지 않는다.** 옛 하이브는 지금 화면 그대로 검사한다.
- **래퍼의 필수 검사만 방식을 안다.** 필수 칸이 비었을 때, 그 칸을 `fields`에 넣지 않은 `ready:true` 로그인 방식이 있으면 통과한다. `fills` 칸도 같다. 그런 방식이 없으면 지금처럼 오류다. 어느 방식에도 없는 공통 칸(gitlab `host` 등)은 로그인이 준비돼도 계속 필수다. 로그인 전 프로필의 빈 토큰은 `apply`가 받고 `verify`가 `ok:false`로 알린다.
- `config`가 없는 7개에는 `config`를 새로 만들지 않는다. 카탈로그에서 설정 없음(`none`)이라 하이브가 `schema`를 부르지 않는다. 방식 표에 「계정 없음」으로 적는다.

### 1단계에서 싣는 값 (로그인 없음)

| 래퍼 | `auth` |
|---|---|
| github·gitlab·grafana·sonarqube·notion·brave | key: `token` |
| dooray | key: `token`·`admin_token` |
| slack | key: `bot_token` |
| cloudflare | key: `api_token` |
| aws | key: `access_key_id`·`secret_access_key` |
| mariadb | key: `user`·`password` (라벨 「계정·비밀번호」) |
| weather | key: `apikey` (선택 — 비워도 돈다) |
| ga4 | key: `credentials_file` (라벨 「서비스 계정 키」) |
| telegram | key: `bot_token` (라벨 「봇 토큰」), key `id:account`: `api_id`·`api_hash`·`session` (라벨 「계정 API」) |
| google | key: `client_id`·`client_secret`·`refresh_token` (라벨 「직접 만든 키」) |
| m365 | key: `client_id`·`client_secret`·`refresh_token` (라벨 「직접 만든 키」) |
| youtube | key: `client_secret_file` (라벨 「OAuth 클라이언트 파일」) |
| kafka·apple·diskman·sshman | `[]` |

- telegram 로그인은 터미널에서 전화번호·코드를 묻는 대화형이라 하이브 로그인 단추로 돌지 않는다. 그래서 `login`이 아니라 지금 길(세션 문자열)로 둔다. 표에 까닭을 적는다.
- google·m365·youtube는 2단계에서 `login` 방식으로 바뀐다. 1단계는 지금 되는 길을 그대로 말한다.

## 결정 2 — 로그인 방식 (2단계, CLI 뒤)

| 래퍼 | 방식 |
|---|---|
| youtube·google·m365 | `login`(공용 앱, `fields:[]`) + `login id:own`(`client_id`·`client_secret`), 둘 다 `fills:["refresh_token"]` |
| github | `login`(`fills:["token"]`) + key `token` |
| gitlab | `login`(`fills`에 접근 토큰과 갱신 토큰) + key `token`. 갱신은 하이브만 하고 래퍼는 CLI에 접근 토큰만 넘긴다 |

- **`ready`**: 공용 앱 방식은 원본 CLI에 물은 답을 쓴다. CLI가 없거나, 답을 모르는 옛 판이거나, 물음이 실패하면 `false`다. `schema`는 CLI가 없어도 성공해야 한다(계약). `own`과 `key`는 늘 `true`다.
- **프로필**: youtube·google·m365를 `profiles:true`로 바꾼다. 지금 파일의 `default` 구획 값은 프로필 `default`로 읽힌다. `YAMLField.Section`(m365 `auth.refresh_token`, google `default.scopes`)은 지금 `LayoutFlat`에서만 되므로 프로필 배치에서도 되게 넓힌다.
- **토큰 내보내기**: `config export`는 설정에 토큰이 없거나 CLI가 더 새 토큰을 가졌으면 CLI에서 받아 `refresh_token`에 싣는다. m365의 `rotatedToken`을 `pkg/climcp` 공용으로 올려 셋이 함께 쓴다. `config get`은 토큰 값을 내지 않는다.
- **youtube 이전**: 비밀 칸 `client_id`·`client_secret`·`refresh_token`을 더한다. `client_secret_file`·`profile` 칸은 남긴다 — 하이브에 저장된 옛 연결이 그 키를 보내고, 모르는 키는 `apply`가 거절하기 때문이다. `export`는 클라이언트 파일의 id·secret과 `token.json`(또는 `profile`이 가리키는 `token-<이름>.json`)의 토큰을 칸으로 옮겨 낸다.
- **`env_config:true`**: youtube·m365에 켠다. 값만으로 돌고 디스크에 쓰지 않는다. 예외는 m365다 — `m365-cli`가 회전된 토큰을 자기 토큰 파일에 두고, 래퍼가 그것을 `verify`·`export`로 되가져온다(지금 동작 그대로). ga4는 파일 칸이라 그대로 둔다.
- **비밀이 새는 길**: 토큰은 `export`의 표준 출력에만 있다. 오류 글·표준 오류·`verify`의 `message`·`detail`에 없다.

### google 로그인에서 정한 것 (`#df5af70b`)

- **배치**: CLI는 `profiles.<이름>`에 `client_id`·`client_secret`·`refresh_token`·`builtin_client`·`scopes`를 둔다. `profiles.default`가 있으면 `default` 구획보다 먼저다. 기본 프로필 이름은 `default.profile`이다. 범위 칸은 `Section: "default.scopes"`, `ProfileSection: "scopes"`다.
- **공용 앱 프로필은 `builtin_client: true`로 적는다.** 새 스키마 칸을 만들지 않고 래퍼가 정한다: `client_id`가 빈 프로필이면 `true`를 쓰고, 채워져 있으면 지운다. 적지 않으면 CLI가 `default` 구획의 사용자 클라이언트를 물려받아 엉뚱한 앱으로 로그인한다. 공용 앱이 준비되지 않았으면 `client_id`는 지금처럼 필수라 이 경우가 생기지 않는다.
- **토큰이 아직 없는 공용 앱 프로필도 프로필로 읽는다.** `builtin_client: true`가 있으면 칸이 모두 비어도 `get`·`export` 목록에 나온다. 그래야 로그인 뒤 `export`가 토큰을 실을 자리가 있다. 설정에 아무것도 없으면 프로필을 만들어 내지 않는다(1.5단계 동작 그대로).
- **토큰 싣기**: `CLIToken.Export`를 `profiles: true`로 쓴다. 다시 로그인한 토큰은 CLI의 `refreshTokenRotated`로 안다(`#46ddd244` 스레드에 요청).
- **`verify`**는 고른 프로필만 본다. 공용 앱 프로필은 클라이언트 칸을 빠진 것으로 세지 않는다. 토큰이 없으면 로그인하라고 알린다.
- **준비 여부**는 `google-cli auth builtin`의 `builtinClientReady`로 묻는다. 명령이 없거나 실패하면 `false`다.
- 공용 앱은 지메일·챗·캘린더만 된다. 드라이브·킵은 자기 클라이언트로 한다.

### CLI에서 와야 하는 것 (`#a2286936`에 알림)

이름과 플래그는 go-platform-cli가 정한다. 2단계 작업자는 그 저장소 README의 확정된 이름을 쓴다.

1. youtube·google·m365 설정의 `profiles.<이름>` — 프로필마다 클라이언트·토큰. `<NAME>_CLI_CONFIG_DATA`로도 같다.
2. 프로필의 지금 갱신 토큰을 JSON으로 내는 명령(m365의 `auth export`와 같은 모양).
3. 공용 앱이 준비됐는지 JSON으로 답하는 명령 — 네트워크·설정 없이.
4. 설정을 값으로 받았을 때(`…_CONFIG_DATA`) 토큰을 디스크에 쓰지 않음(m365의 회전 토큰 파일은 예외).
5. gitlab·github 설정에서 로그인 접근 토큰을 넣는 자리(gitlab은 개인 토큰과 헤더가 다르다).

### 틀 먼저 (1.5단계, CLI와 무관)

CLI가 정한 설정 모양은 `profiles.<이름>`이고 지금 `default` 구획은 프로필 `default`로 읽힌다(`#46ddd244`). 프로필 안에서 토큰·범위가 놓이는 자리 이름은 아직 없다. 그래서 틀은 이름을 정하지 않고 값으로 받는다.

- `YAMLField`가 `default` 프로필의 자리(지금 `Section`, 문서 뿌리 기준)와 이름 있는 프로필 안의 자리(`profiles.<이름>` 기준, 비면 프로필 바로 아래)를 따로 받는다. 프로필이 있는 배치에서 읽기·쓰기·지우기가 모두 된다.
- m365의 `rotatedToken`·`rotated`를 `pkg/climcp` 공용으로 옮긴다. 프로필을 받아 CLI에 `--profile`로 넘길 수 있고, 설정에 토큰이 없을 때도 CLI의 토큰을 싣는다. m365가 이 공용을 쓰고, 토큰이 설정에 있을 때의 동작은 지금과 같다.
- 서비스의 배치·칸·`auth`는 바꾸지 않는다(2단계 몫).

## 결정 3 — GA4 로그인

- 구글 문서는 GA4 Data API를 사용자 계정으로도 인증한다고 적는다: 「You can authenticate with a user account or service account」([빠른 시작](https://developers.google.com/analytics/devguides/reporting/data/v1/quickstart-client-libraries)). 범위는 `analytics.readonly`다.
- 그 문서의 사용자 계정 길은 gcloud ADC다. 데스크톱 앱 로그인을 따로 적지 않았고, 범위의 검증 등급도 적지 않았다. 등급은 콘솔에서 확인해야 한다.
- `ga4-cli`에는 로그인 명령이 없고 SDK도 서비스 계정 파일과 ADC만 받는다. 그래서 되는 일이지만 CLI가 먼저다 — go-platform-cli에 백로그로 넘기고, 래퍼 몫은 그 뒤 할일로 잇는다. 1·2단계는 ga4를 `key`로 둔다.

## 할일

| 단계 | 할일 | 선행 |
|---|---|---|
| 1 | `auth` 틀과 전 래퍼의 지금 방식 | 없음 |
| 1.5 | `pkg/climcp` 프로필 안 구획·토큰 되가져오기 공용 | 1단계 |
| 2 | google 로그인(`#df5af70b`) | 1.5단계, `#46ddd244` |
| 끝 | youtube·ga4 로그인(`#39b08c8e`) | 없음 |
| 미룸 | m365·github·gitlab 로그인(원 요구 `#029a3172`가 갖는다) | gitlab만 go-platform-cli `#5fe55b3c` |

## 릴리스 (`#4c855e11`)

- **절차**: `origin/main`에 push하면 `.github/workflows/release.yml`이 다음 태그와 공개 Release를 만든다. 따로 태그를 달지 않는다. 이 작업은 `v0.19.0`으로 나갔다. push가 곧 게시라 사람 허락을 받는다. 자산은 저장소의 모든 서비스가 함께 나간다.
- **순서**: 프로필별 토큰이 있는 google-cli가 먼저 릴리스돼야 한다(`#5c32f91a` — 공용 앱 id가 빈 판). 공용 앱 id가 든 판(`#085220e2`)은 구글 검증 뒤에 나가고 이 릴리스는 그것을 기다리지 않는다. 그 전까지 공용 앱 로그인은 `ready:false`이고 자기 클라이언트 로그인과 키는 된다. `cli/google/v0.1.0`은 `profiles`를 읽지 않고 `--profile`이 무엇이든 `default.refresh_token`을 쓴다(그 태그의 `internal/cli/cliutil/client.go`). 새 google-mcp는 계정을 `profiles.<이름>`에 나눠 적으므로, 옛 CLI와 만나면 고른 프로필이 아닌 계정으로 메일·챗이 나갈 수 있다.
- 그래서 google-mcp `v0.19.0`부터는 google-cli `v0.2.0` 이상과 함께 쓴다.
- **brew**: google-mcp는 패키지 서비스다. Release 뒤 `scripts/release/tap-sync.sh google-mcp`로 탭의 formula를 맞춘다.

## 완료 기준

### 1단계

- `config`가 있는 21개 래퍼의 `config schema`가 위 표의 `auth`를 낸다. 계정이 없는 넷은 `"auth":[]`다.
- `auth`를 뺀 나머지 `schema` 출력은 바꾸기 전과 같다(옛 하이브 호환).
- `auth`의 칸 이름이 스키마에 없거나 `fills`가 비밀 칸이 아니면 시험이 실패한다.
- 준비된 로그인 방식이 있을 때만 그 방식에 없는 필수 칸이 비어도 `apply`·`Render`가 통과한다. 준비되지 않았거나 없으면 지금처럼 거절한다.

### 1.5단계

- 프로필이 있는 배치에서 구획 칸이 있는 두 프로필 가운데 하나만 바꿔 `apply`하면 다른 프로필의 값과 모르는 키·주석이 그대로다. `default`와 이름 있는 프로필 모두 그렇다.
- 프로필을 지우거나 구획 칸을 비우면 그 프로필의 값만 사라진다.
- CLI가 없거나 실패하면 `export`는 설정 값을 그대로 내고, 토큰은 오류 글에 없다. 설정에 토큰이 없고 CLI에 있으면 `export`에 실린다.
- 기존 서비스 시험이 고치지 않고 통과한다.

### 2단계 (google만)

- 한 설정에 공용 앱 프로필·자기 클라이언트 프로필·`default`를 넣고 하나만 바꿔 `apply`하면 나머지 값이 그대로다.
- 토큰 없는 공용 앱 프로필을 `apply`하고 대역 CLI로 로그인한 뒤 `export`하면 그 프로필에만 토큰이 실린다. 그 출력을 빈 `HOME`의 `HIVE_CLI_CONFIG`로 넣으면 지메일·챗 도구가 고른 프로필의 토큰으로 나가고 `HOME`에 새 파일이 없다.
- 설정에 옛 토큰이 있는 프로필에서 다시 로그인하면 `export`가 새 토큰을 낸다.
- 바꾸기 전 모양의 `apply` 입력(프로필 `default` 하나)과 지금 설정 파일이 그대로 읽히고 통과한다.
- 공용 앱이 없거나 CLI가 없거나 옛 판이면 `ready:false`이고 `schema`는 종료 코드 0이다.
- 같은 되돌릴 수 없는 도구가 두 방식의 프로필에서 똑같이 `not_allowed`로 막힌다.
- 토큰 값이 `get`·`verify`·오류 출력에 없다.

### 미룬 로그인 (다시 할 때)


- 한 설정에 로그인 프로필과 키 프로필을 함께 넣고 한쪽만 바꿔 `apply`하면 다른 프로필의 값이 그대로다.
- youtube: 옛 `token.json`과 클라이언트 파일만 있는 상태에서 `export` 한 번에 값이 모두 나오고, 그 출력을 빈 `HOME`의 `HIVE_CLI_CONFIG`로 넣으면 도구 호출이 그 토큰으로 나간다. 끝난 뒤 `HOME`에 새 파일이 없다. google도 같다. m365는 회전된 토큰 파일만 예외다.
- 바꾸기 전 모양의 `apply` 입력(youtube의 `client_secret_file`·`profile`, google·m365의 프로필 하나)이 그대로 통과한다.
- 공용 앱이 없거나 CLI가 없으면 `ready:false`이고 `schema`는 종료 코드 0이다.
- 같은 되돌릴 수 없는 도구가 로그인 프로필과 키 프로필에서 똑같이 `not_allowed`로 막힌다.
- 토큰 값이 `get`·`verify`·오류 출력에 없다.
- 방식 표(래퍼·로그인·키·하나만 되는 까닭)를 `#029a3172` 스레드에 남겼다.

## 진행 상태

- [x] 1단계 — `85fb6c7`(`#86989e28`, 2026-12-22). 하이브 설정 화면과의 연동 확인은 하이브 조각 A 몫
- [x] 1.5단계 — `4a65ee1`(`#ca60b7df`, 2026-12-22)
- [x] 2단계 google — `7692fae`(`#df5af70b`, 2026-12-22). 실계정 로그인은 공용 앱 등록 뒤
- [x] 릴리스 — google-mcp `v0.19.0`(`7fbbb5c`, `#4c855e11`, 2026-12-22), 탭 formula 0.19.0. 짝은 google-cli `v0.2.0`(`#5c32f91a`). 공용 앱 로그인은 `#085220e2` 뒤에 열린다
- [x] youtube·ga4 로그인 — `4053377`(`#39b08c8e`, 2026-12-23), `v0.20.0`에 실렸다. ga4는 하이브 클라우드 로그인과 서비스 계정 키 둘이다(`ga4-cli`에 「내 클라이언트로 로그인」이 없다)
- [ ] 다른 기기 브라우저 로그인 표시(`web_return`) — 코드는 `3f57faf`(`#9caeb45e`, 2026-12-31)로 끝났고 릴리스 전이다. 릴리스 허락은 결정 `67add20b`(이 변경에 한함)로 받았다. 차례: hive-cloud 운영 배포 → google·youtube·ga4 CLI 릴리스(go-platform-cli 계획자, `#f48f842d` — 코드는 병합됨) → 이 저장소 릴리스(이 경로 계획자). CLI 릴리스 소식은 `#f48f842d` 스레드로 온다. 내기 직전에 `git log origin/main..main`으로 다른 변경이 섞였는지 잰다
- 미룸: m365·github·gitlab — 사람이 다시 하자고 하면 「결정 2」와 「완료 기준 › 미룬 로그인」으로 새 할일을 `#029a3172`에서 잇는다. 본보기는 `pkg/climcp/hivelogin.go`와 `services/youtube-mcp/internal/config/config.go`. gitlab은 `#5fe55b3c`(gitlab-cli 로그인)가 먼저다
