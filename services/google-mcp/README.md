# google-mcp

`google-cli`(`go-platform-cli`의 `cli/google`)를 MCP 서버로 감싼다. 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행해 결과를 MCP 툴 응답으로 바꾼다. `google-cli`는 구글 워크스페이스 REST API — 지메일·챗·캘린더·드라이브·킵·문서·스프레드시트·프레젠테이션·할일·연락처·설문지·미트·서치콘솔 — 와 구글 광고(조회만)를 다룬다.

## 툴 (105개 — 전부 CLI 명령 하나에 하나)

| 구분 | 툴 |
|---|---|
| 지메일 | `gmail_profile` · `gmail_label_list\|view\|create\|update` · `gmail_message_list\|view\|modify\|trash\|untrash\|attachments\|attachment` · `gmail_thread_list\|view\|modify` · `gmail_draft_list\|view\|create\|update` |
| 챗 | `chat_space_list\|view\|create` · `chat_member_list` · `chat_message_list\|view` |
| 캘린더 | `calendar_list` · `calendar_event_list\|view\|create\|quick\|update` · `calendar_freebusy` |
| 드라이브 | `drive_about\|list\|view\|mkdir\|upload\|update_content\|update\|move\|copy\|trash\|untrash\|download\|export\|drives` · `drive_permission_list\|share\|update` |
| 킵 | `keep_note_list\|view\|create\|attachment` |
| 문서·스프레드시트·프레젠테이션 | `docs_view\|create\|append` · `sheets_view\|create\|read\|write\|append` · `slides_view\|create\|replace` |
| 할일·연락처 | `tasks_lists` · `tasks_list\|add\|done` · `contacts_list\|search\|view\|create\|update` |
| 설문지·미트·서치콘솔 | `forms_view\|responses\|create` · `meet_create\|view` · `meet_record_list\|view\|participants` · `searchconsole_sites\|query` |
| 광고(조회만) | `ads_accounts` · `ads_campaigns` · `ads_report` · `ads_query` |
| 범용 | `auth_status` · `api_get`(`api`: gmail·chat·calendar·drive·keep·docs·sheets·slides·tasks·contacts·forms·meet·searchconsole·ads — ads는 `api_get`만) · `api_write`(POST·PUT·PATCH, 기본 막힘) |
| 기본으로 막힘 | `gmail_send` · `gmail_draft_send` · `gmail_message_delete` · `gmail_draft_delete` · `gmail_label_delete` · `chat_message_send\|update\|delete` · `calendar_event_delete` · `calendar_event_create\|quick\|update\|respond`(`notify`가 `none`이 아닐 때) · `drive_delete` · `drive_empty_trash` · `drive_permission_delete` · `drive_permission_share`(`type` domain·anyone, `notify`일 때) · `keep_note_delete` · `tasks_delete` · `meet_create`(`access` open일 때) · `api_write` |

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

프로필 하나가 구글 계정 하나다(`profiles.<이름>`, 기본 프로필 이름은 `default.profile`, 프로필 `default`는 `default` 구획). 프로필마다 연결 방식이 달라도 되고, 한 프로필을 바꿔도 다른 프로필의 값은 그대로다.

| 칸 | 종류 | 설명 |
|---|---|---|
| `client_id` | text | 사용자가 자기 구글 클라우드 프로젝트에 만든 OAuth 클라이언트(데스크톱 앱) ID. 비우면 구글 로그인 |
| `client_secret` | secret | 그 클라이언트의 secret |
| `refresh_token` | secret | 로그인이 채운다. 직접 넣으려면 `google-cli auth login --print-refresh-token`의 토큰 |
| `scope_gmail` | choice | `readonly`·`compose`·`modify`·`write` — 로그인에서 동의받을 범위 |
| `scope_calendar` · `scope_chat` · `scope_keep` | choice | `readonly`·`write` |
| `scope_drive` | choice | `readonly`·`file`·`write` |
| `scope_ads` | choice | `readonly`만. 기본은 고르지 않음. 구글은 광고 권한을 읽기·쓰기로 나누지 않지만 하이브는 조회만 한다 |
| `scope_docs` · `scope_sheets` · `scope_slides` · `scope_tasks` · `scope_contacts` · `scope_forms` · `scope_meet` · `scope_searchconsole` | choice | `readonly`·`write` |

### 연결 방식 (`config schema`의 `auth`)

| 방식 | 넣는 칸 | 되는 서비스 |
|---|---|---|
| `login` 「구글 로그인」 | 없음 | `ready_services`에 있는 것(킵 제외) |
| `login` `id:own` 「내 클라이언트로 로그인」 | `client_id`·`client_secret` | 전부 |
| `key` 「직접 만든 키」 | `client_id`·`client_secret`·`refresh_token` | 전부 |

- **구글 로그인**은 하이브 클라우드를 거치는 로그인이다 — 키도 클라이언트 ID도 없다. 준비 여부는 `google-cli auth builtin`이 답한다: `ready:true`면 `ready_services`(지금 로그인할 수 있는 서비스), 아니면 `not_ready_reason`(`preparing` 아직 열리지 않음 · `unreachable` 하이브 클라우드에 닿지 않음). CLI가 없거나 옛 판이면 `ready:false`다. CLI가 `webReturn`을 답하면 구글 로그인에만 `web_return: true`가 붙는다(다른 기기 브라우저에서 로그인을 끝낼 수 있는 판이라는 뜻, `ready`와 무관).
- 이 로그인으로 받은 토큰의 프로필은 `builtin_client: true`로 적는다(CLI가 하이브 클라우드로만 갱신한다). 로그인이 닫혀 있어도 토큰이 이미 있는 설정은 그대로 적히고, 그때는 CLI에 묻지 않는다. `client_id`를 채우면 지운다.
- 받을 서비스는 권한 칸(`scope_*`)으로 고른다. 하나도 안 고르면 **캘린더만** 받는다. 킵은 자기 클라이언트로만 된다.
- 로그인은 `google-cli auth login --profile <이름>`(브라우저). 그 뒤 `config export`가 토큰을 그 프로필의 `refresh_token`에 싣는다. 설정이 이름 붙이지 않은 클라이언트(`client_secret.json`)로 받은 토큰은 옮겨도 쓸 수 없어 싣지 않는다. `config get`은 토큰을 내지 않는다.
- `verify`: 고른 프로필만 본다. 비어 있는 칸이 있으면 `ok:false`와 `detail.missing`·로그인 안내(구글 로그인 프로필은 클라이언트 칸을 세지 않는다). 모두 있으면 `google-cli auth status --verify`로 액세스 토큰을 실제로 받아 본다. 확인되면 계정 이메일을 `detail.email`로 알린다 — `gmail profile` → `calendar list`의 기본 캘린더 → `drive about` 차례로 읽고, 어느 것도 이메일을 주지 않거나 시간(명령 3초·전체 6초·확인 시작부터 15초)이 지나면 칸만 빠지고 `ok`는 그대로다.
- 범위를 바꾸면 다시 로그인해야 새 동의가 적용된다.
- 필요한 `google-cli`: 하이브 클라우드 로그인과 새 서비스 명령이 있는 판(go-platform-cli의 2026-12-23 변경 이후). 광고 도구는 `ads` 명령이 든 판(go-platform-cli `3651ec4` 이후)이 필요하다.

## 환경변수

| 이름 | 설명 |
|---|---|
| `GOOGLE_MCP_CLI_BIN` | `google-cli` 실행 파일 경로(기본: PATH 또는 `~/.local/bin`) |

## 빌드

`./build.sh` — 이 서버를 빌드해 `~/.local/bin`에 둔다. `google-cli`는 이 스크립트가 받지 않는다 — `go-platform-cli`의 `cli/google`에서 빌드하거나 PATH에 둔다.
