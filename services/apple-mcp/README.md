# apple-mcp

`apple-cli`(`go-platform-cli`의 `cli/apple`, 맥 전용)를 MCP 서버로 감싼다. 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행한다.

## 툴

| 영역 | 툴 |
|---|---|
| Mail | `mail_mailboxes` · `mail_list` · `mail_get` · `mail_send`(기본 막힘 — 허용 목록 `mail send`) |
| Notes | `notes_folders` · `notes_list` · `notes_get` · `notes_create` · `notes_append` |
| Calendar | `calendar_list` · `calendar_events_list` · `calendar_events_create` |
| iCloud 드라이브 | `drive_ls` · `drive_get` · `drive_put` (`force` 덮어쓰기는 기본 막힘 — 허용 목록 `drive get --force`·`drive put --force`) |
| 권한 | `permission_status` |
| 항상-거부 | `mail_delete` · `notes_delete` · `calendar_events_delete` · `drive_delete` (CLI에 삭제 명령이 없다 — 사람이 앱에서 직접) |

공개 HTTP API가 없어 SDK·범용 `api` 툴은 없다. 허용 목록은 사람이 `~/.config/hive-cli/allow.yaml`에 넣는다.

## 맥 권한 (계정 키 없음)

처음 쓸 때 macOS가 앱마다(Mail·Notes·Calendar) 「제어하려고 합니다」 허용 창을 띄운다. 거절했으면 시스템 설정 → 개인정보 보호 및 보안 → 자동화(캘린더는 '캘린더')에서 apple-mcp를 실행한 앱을 켠다. 다른 OS에서는 apple-cli가 「맥 전용」 오류를 낸다.

## 하이브 설정 표준

`apple-mcp config schema|get|export|apply|verify` (MCP 툴 아님). 계정 키가 없어 `schema`의 `fields`가 비어 있고 `get`은 프로필 `default`(빈 값, `secrets_set: []`)만 낸다. `apply`는 빈 상태만 받는다. `verify`는 `apple-cli verify`로 권한을 확인하고 거절이 있으면 `ok:false`와 허용 안내를 돌려준다.

- `config schema`의 `auth`(계정을 잇는 방식): `[]`. 저장할 계정 키가 없고 Mac 권한만 쓴다.

## 사전 준비·빌드

- `apple-cli`를 PATH에 두거나 `APPLE_MCP_CLI_BIN`으로 지정(go-platform-cli `cli/apple`에서 `./build.sh`).
- `./build.sh` — `~/.local/bin/apple-mcp`에 설치.
