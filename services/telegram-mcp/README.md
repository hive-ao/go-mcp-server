# telegram-mcp

`telegram-cli`(`go-platform-cli`의 `cli/telegram`)를 MCP 서버로 감싼다. 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행해 결과를 MCP 툴 응답으로 바꾼다.

텔레그램을 두 갈래로 덮는다.

| 갈래 | 인증 | 툴 |
|---|---|---|
| 봇 API | 봇 토큰(@BotFather) | `bot_*`, `api` |
| 계정 API(MTProto) | api id·api hash·로그인 세션 | `user_*`, `auth_status` |

## 노출 툴 (29개)

- 봇: `bot_me`, `bot_send`, `bot_send_file`, `bot_edit`, `bot_forward`, `bot_action`, `bot_pin`, `bot_unpin`, `bot_delete`(기본 막힘), `bot_updates`, `bot_webhook_set`, `bot_webhook_info`, `bot_chat_info`, `bot_chat_members_count`, `bot_chat_admins`, `bot_chat_member`, `bot_file_info`, `bot_file_download`
- 계정: `user_me`, `user_dialogs`, `user_history`, `user_send`, `user_search`, `user_contacts`, `user_resolve`
- 범용·기타: `api`(봇 API 메서드를 이름으로 — `get*`만 열림), `auth_status`, `auth_logout`(기본 막힘), `profile_list`

모든 툴은 선택 입력 `profile`을 받는다(생략하면 CLI의 기본 프로필). chat·peer 인자는 음수 id(그룹 `-id`, 채널·슈퍼그룹 `-100…`)도 받는다 — 서버가 `--` 뒤에 위치 인자를 넘긴다.

툴이 아닌 것: `auth login`(전화번호·코드·2단계 비밀번호를 묻는 대화형이라 사람이 터미널에서 한 번), `config init`(비밀을 쓴다).

## 되돌릴 수 없는 동작

`bot_delete`(메시지 삭제)·`auth_logout`(서버의 로그인 세션 폐기)는 CLI를 그대로 부르고, CLI가 `~/.config/hive-cli/allow.yaml`의 허용 목록으로 기본 거부한다(code `not_allowed`). `api`는 `get*` 외 메서드를 `api <메서드>` 허용이 있을 때만 보내고 `delete*`·`logOut`·`close`는 허용 목록으로도 열리지 않는다. 에이전트는 허용 목록 파일을 고치지 않는다.

## 계정 API의 위험

계정 API를 자동화에 쓰면 텔레그램이 계정을 제한하거나 정지할 수 있다. `telegram-cli`가 보내기 사이 최소 간격을 두고 FLOOD_WAIT를 존중(30초 상한)하지만, 대량 전송·무작위 호출은 하지 않는다. 로그인 세션 문자열은 계정 비밀번호와 같으니 남에게 보이지 않는다. MTProto 구현은 `telegram-cli`가 gotd/td(순수 Go, 활발히 유지되는 MTProto 라이브러리)로 한다 — 이 서버는 MTProto를 직접 다루지 않는다.

## 하이브 설정 표준 (`config` 명령)

`telegram-mcp config schema|get|export|apply|verify` (MCP 툴 아님).

- `config schema`의 `auth`(계정을 잇는 방식): `key` 「봇 토큰」 — `bot_token` / `key` `id:account` 「계정 API」 — `api_id`·`api_hash`·`session`. 계정 API 로그인은 터미널에서 전화번호·코드를 묻는 대화형이라 `login`이 아니라 세션 문자열(`key`)이다.
- 비밀 칸 4개 — `bot_token`·`api_id`·`api_hash`·`session` — 가 모두 `kind:secret`이다. 정본은 하이브 키 저장소이고 `get`은 `secrets_set`에 키 이름만 낸다.
- `apply`는 `~/.telegram-cli/config.yaml`(또는 `--config`)에 쓴다. 프로필·주석·스키마 밖 키(`output`·`agent`·`timeout`)는 보존한다.
- `verify`는 `auth status`로 설정 여부를 보고 봇 토큰은 `bot me`, 계정은 로그인 여부로 확인한다. 키가 없거나 부분 설정이거나 세션이 만료됐으면 `ok:false`와 안내(`my.telegram.org`·`auth login`)를 돌려준다.
- 계정 첫 로그인은 사람이 터미널에서 `telegram-cli auth login`을 한 번 하고, 하이브가 `config export`로 세션을 들여온다. `HIVE_CLI_CONFIG`가 있으면 `TELEGRAM_CLI_CONFIG_DATA`로 CLI에 넘긴다(디스크에 쓰지 않음).

## 사전 준비·빌드

- `telegram-cli`를 PATH에 두거나 `TELEGRAM_MCP_CLI_BIN`으로 지정(go-platform-cli `cli/telegram`에서 `./build.sh`).
- `./build.sh` — `~/.local/bin/telegram-mcp`에 설치.

```json
{ "mcpServers": { "telegram": { "command": "telegram-mcp" } } }
```
