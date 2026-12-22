# google-mcp

`google-cli`(`go-platform-cli`의 `cli/google`)를 MCP 서버로 감싼다. 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행해 결과를 MCP 툴 응답으로 바꾼다. `google-cli`는 구글 워크스페이스 REST API — 지메일·챗·캘린더·드라이브·킵 — 를 다룬다.

## 툴 (70개 — 전부 CLI 명령 하나에 하나)

| 구분 | 툴 |
|---|---|
| 지메일 | `gmail_profile` · `gmail_label_list\|view\|create\|update` · `gmail_message_list\|view\|modify\|trash\|untrash\|attachments\|attachment` · `gmail_thread_list\|view\|modify` · `gmail_draft_list\|view\|create\|update` |
| 챗 | `chat_space_list\|view\|create` · `chat_member_list` · `chat_message_list\|view` |
| 캘린더 | `calendar_list` · `calendar_event_list\|view\|create\|quick\|update` · `calendar_freebusy` |
| 드라이브 | `drive_about\|list\|view\|mkdir\|upload\|update_content\|update\|move\|copy\|trash\|untrash\|download\|export\|drives` · `drive_permission_list\|share\|update` |
| 킵 | `keep_note_list\|view\|create\|attachment` |
| 범용 | `auth_status` · `api_get`(`api`: gmail·chat·calendar·drive·keep) · `api_write`(POST·PUT·PATCH, 기본 막힘) |
| 기본으로 막힘 | `gmail_send` · `gmail_draft_send` · `gmail_message_delete` · `gmail_draft_delete` · `gmail_label_delete` · `chat_message_send\|update\|delete` · `calendar_event_delete` · `calendar_event_create\|quick\|update\|respond`(`notify`가 `none`이 아닐 때) · `drive_delete` · `drive_empty_trash` · `drive_permission_delete` · `drive_permission_share`(`type` domain·anyone, `notify`일 때) · `keep_note_delete` · `api_write` |

- 모든 툴은 `profile`(구글 계정 이름, `google-cli --profile`)을 받는다. 비우면 기본 계정이다.
- `auth login`(브라우저가 필요하다)·`auth logout`·`config`는 툴이 아니다. 로그인은 사람이 한다.
- `gmail_message_attachment`·`drive_download`·`drive_export`·`keep_note_attachment`는 CLI 메타데이터와 내용(base64)을 한 JSON으로 돌려준다.
- `drive_upload`·`drive_update_content`·`gmail_*_create`의 `attach`·`chat_message_send`의 `text_file`은 이 기계의 로컬 파일 경로를 받는다.
- 챗·킵 API는 워크스페이스(회사·학교) 계정에서만 되는 것으로 알려져 있다(실계정으로 확인하지 못한 추정). 개인 계정에서는 CLI가 `account_type` 오류와 계정 종류 안내를 낸다.
- 삭제도 CLI에 명령이 있어 항상-거부 스텁이 없다 — 막고 여는 것은 CLI의 허용 목록이다. `api`의 DELETE는 허용 목록으로도 열리지 않는다.
- 목록 대조 테스트(`internal/tools/register_test.go`)가 `google-cli` 명령 전부에 툴이 있는지, 툴마다 인자 조립이 맞는지 지킨다.

### 되돌릴 수 없는 툴 — 허용 목록

막힌 툴은 `google-cli`가 `not_allowed`로 거절하고 그 메시지가 툴 오류로 돌아간다. 여는 것은 사람이 `~/.config/hive-cli/allow.yaml`의 `google-cli` 목록에 명령 경로를 넣는 것뿐이다. 이 서버는 그 파일을 읽거나 우회하지 않고, 에이전트는 그 파일을 고치지 않는다. 항목 목록은 `go-platform-cli`의 `cli/google/README.md`.

```yaml
google-cli:
  - gmail send
  - gmail draft send
  - calendar event create --notify
  - drive permission share --public
  - api POST
```

## 설정 — 하이브 설정 표준 `config`

`google-mcp config schema|get|export|apply|verify`는 MCP 툴이 아니라 하이브 설정 표준 명령이다. `google-cli`의 설정 파일(`~/.google-cli/config.yaml`)을 읽고 쓴다. `HIVE_CLI_CONFIG`가 있으면 파일 대신 그 내용을 `GOOGLE_CLI_CONFIG_DATA`로 `google-cli`에 넘긴다(디스크에 쓰지 않음).

| 칸 | 종류 | 설명 |
|---|---|---|
| `client_id` | text(필수) | 사용자가 자기 구글 클라우드 프로젝트에 만든 OAuth 클라이언트(데스크톱 앱) ID |
| `client_secret` | secret(필수) | 그 클라이언트의 secret |
| `refresh_token` | secret(필수) | `google-cli auth login --print-refresh-token`으로 받은 토큰 |
| `scope_gmail` | choice | `readonly`·`compose`·`modify`·`write` — 로그인에서 동의받을 최소 범위(`default.scopes.gmail`) |
| `scope_calendar` · `scope_chat` · `scope_keep` | choice | `readonly`·`write` |
| `scope_drive` | choice | `readonly`·`file`·`write` |

- `config schema`의 `auth`(계정을 잇는 방식): `key` 「직접 만든 키」 — `client_id`·`client_secret`·`refresh_token`.
- 공용 앱을 심사받지 않는다 — 사용자가 만든 클라이언트를 하이브 키 저장소에 등록해 `$이름` 참조로 쓴다. 비밀 칸은 `kind:secret`이다.
- 범위를 바꾸면 `google-cli auth login`을 다시 해야 새 동의가 적용된다(비우면 전부 `write`).
- 프로필은 없다(`profiles:false`) — 계정은 `google-cli --profile`이 토큰 파일로 나눈다.
- `verify`: 클라이언트·시크릿·토큰 중 비어 있는 것이 있으면 `ok:false`와 `detail.missing`·로그인 안내. 모두 있으면 `google-cli auth status --verify`로 액세스 토큰을 실제로 받아 본다.

## 환경변수

| 이름 | 설명 |
|---|---|
| `GOOGLE_MCP_CLI_BIN` | `google-cli` 실행 파일 경로(기본: PATH 또는 `~/.local/bin`) |

## 빌드

`./build.sh` — 이 서버를 빌드해 `~/.local/bin`에 둔다. `google-cli`는 이 스크립트가 받지 않는다 — `go-platform-cli`의 `cli/google`에서 빌드하거나 PATH에 둔다.
