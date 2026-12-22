# m365-mcp

`m365-cli`(`go-platform-cli`의 `cli/msgraph`)를 MCP 서버로 감싼다. 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행해 결과를 MCP 툴 응답으로 바꾼다. `m365-cli`는 Microsoft Graph v1.0으로 메일·캘린더·To Do·OneDrive·OneNote를 다룬다(개인·회사 계정).

## 툴 (53개 — CLI 48 + 항상-거부 5)

| 구분 | 툴 |
|---|---|
| 메일 | `mail_folders` · `mail_folder_create` · `mail_list` · `mail_view` · `mail_attachments` · `mail_draft_create` · `mail_draft_update` · `mail_reply` · `mail_mark` · `mail_move` |
| 캘린더 | `calendar_list` · `calendar_events` · `calendar_event_view` · `calendar_event_create` · `calendar_event_update` |
| To Do | `todo_lists` · `todo_list_create` · `todo_list_rename` · `todo_tasks` · `todo_task_view` · `todo_task_create` · `todo_task_update` · `todo_task_done` · `todo_task_reopen` |
| OneDrive | `drive_info` · `drive_ls` · `drive_view` · `drive_search` · `drive_mkdir` · `drive_upload` · `drive_download` · `drive_move` · `drive_permissions` |
| OneNote | `onenote_notebooks` · `onenote_notebook_create` · `onenote_sections` · `onenote_section_create` · `onenote_pages` · `onenote_page_view` · `onenote_page_create` · `onenote_page_append` |
| 범용 | `auth_status` · `api_get` · `api_write`(POST·PUT·PATCH, 기본 막힘) |
| 기본으로 막힘 | `mail_send` · `mail_draft_send` · `calendar_event_respond` · `calendar_event_create`(`attendees`가 있을 때) · `drive_share` · `drive_upload`(`overwrite: true`일 때) · `api_write` |
| 항상 거부 | `mail_delete` · `calendar_event_delete` · `todo_task_delete` · `drive_delete` · `onenote_delete` |

- 툴 하나가 `m365-cli` 명령 하나다. 목록 대조 테스트가 CLI 명령 전부에 툴이 있는지 지킨다.
- `auth login`(브라우저가 필요하다)·`auth logout`·`auth export`(리프레시 토큰이 출력된다)는 툴이 아니다. 로그인은 사람이 한다.
- `drive_download`는 CLI 메타데이터와 내용(base64)을 한 JSON으로 돌려준다.
- 삭제는 CLI에 명령이 없어 항상-거부 스텁이다(Graph의 `api`도 DELETE를 열지 않는다).

### 되돌릴 수 없는 툴 — 허용 목록

막힌 툴은 `m365-cli`가 `not_allowed`로 거절하고 그 메시지가 툴 오류로 돌아간다. 여는 것은 사람이 `~/.config/hive-cli/allow.yaml`의 `m365-cli` 목록에 명령 경로를 넣는 것뿐이다. 이 서버는 그 파일을 읽거나 우회하지 않고, 에이전트는 그 파일을 고치지 않는다.

```yaml
m365-cli:
  - mail send
  - mail draft send
  - calendar event respond
  - api POST
```

## 설정 — 하이브 설정 표준 `config`

`m365-mcp config schema|get|export|apply|verify`는 MCP 툴이 아니라 하이브 설정 표준 명령이다. `m365-cli`의 설정 파일(`~/.m365-cli/config.yaml`)을 읽고 쓴다.

| 칸 | 종류 | 설명 |
|---|---|---|
| `client_id` | text(필수) | Azure 앱 등록의 Application (client) ID. 공용 클라이언트(리디렉션 `http://localhost`)로 등록한다 |
| `client_secret` | secret | 공용 클라이언트면 비운다 |
| `tenant` | text | `common`(기본)·`organizations`·`consumers`·테넌트 ID·도메인 |
| `refresh_token` | secret | `m365-cli auth login`으로 받은 토큰(설정 파일의 `auth.refresh_token`) |

- `config schema`의 `auth`(계정을 잇는 방식): `key` 「직접 만든 키」 — `client_id`·`client_secret`·`refresh_token`.
- 프로필은 없다(`profiles:false`). `m365-cli`의 `--profile`은 토큰 파일을 고르는 값이다.
- `verify`: 토큰이 없으면 `ok:false`와 로그인 안내. 있으면 `mail folders --limit 1`로 확인한다. 회사 계정은 조직 관리자 동의가 필요할 수 있고, 그 오류는 CLI가 동의 요청 주소가 든 안내로 바꿔 `message`에 실린다.

### 리프레시 토큰 회전

Microsoft는 토큰을 쓸 때마다 새 리프레시 토큰을 줄 수 있고 옛 값은 무효가 된다. `m365-cli`는 새 값을 자기 토큰 파일에 쓰므로 설정 파일과 하이브 키 저장소의 값이 낡는다. 하이브가 다시 들여오는 길:

1. `config verify` 출력 맨 위에 하이브 표준 신호 `secrets_changed:true`가 있으면(내부적으로 `m365-cli auth status`의 `refreshTokenRotated`) 키 저장소의 값이 낡았다는 뜻이다. 회전이 없으면 이 칸이 없다. `detail.refresh_token_rotated`는 사람이 읽는 설명으로 함께 남는다.
2. 하이브는 `config export`를 불러 `secrets.refresh_token`을 받아 키 저장소 정본에 쓴다. `export`는 회전됐을 때 `m365-cli auth export`의 현재 값을, 아니면 설정 파일의 값을 낸다. `get`은 CLI를 부르지 않는다.
3. 그 뒤 `apply`가 설정 파일의 값을 정본으로 맞춘다(`m365-cli`는 시작값이 바뀐 것을 알아보고 새 값을 쓴다).

`config verify`·`export` 말고는 원본 CLI 없이 동작한다.

## 환경변수

| 이름 | 설명 |
|---|---|
| `M365_MCP_CLI_BIN` | `m365-cli` 실행 파일 경로(기본: PATH 또는 `~/.local/bin`) |

## 빌드

`./build.sh` — 이 서버를 빌드해 `~/.local/bin`에 둔다. `m365-cli`는 이 스크립트가 받지 않는다 — `go-platform-cli`의 `cli/msgraph`에서 빌드하거나 PATH에 둔다.
