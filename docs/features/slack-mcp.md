# slack-mcp — Slack MCP 서버

> CLI는 `go-platform-cli` 모노레포로 옮겼다(2026-11-04) — `go-grafana-cli` → `go-platform-cli/cli/grafana`·`go-slack-cli` → `go-platform-cli/cli/slack`. 아래 이력의 옛 저장소 이름은 그때 기록 그대로다.

AI가 Slack으로 메시지를 보내고 채널·스레드·사용자를 조회할 수 있게 하는 기능. `go-integrations-sdk/pkg/slack` → `go-slack-cli` → `services/slack-mcp` 3계층으로 구현한다.

이 문서가 이 기능의 **유일한 진입점**이다. 저장소 3곳에 작업이 걸쳐 있다.

## 📌 업무 지침

- **API(송신·조회)만 만든다. 수신은 범위 밖이다** (2026-08-23 사용자 지시). Socket Mode(WebSocket 상시 연결)는 daemon형 서비스가 할 일이고 stdio 어댑터가 할 일이 아니다. SDK·CLI·MCP 어디에도 수신 코드를 넣지 않는다.
- **Telegram은 구현하지 않는다** (2026-08-23 사용자 결정). 근거는 아래 "Notes" 참고 — 다시 논의하지 않는다.
- **삭제는 SDK에 만들지 않고 MCP에 거부 스텁만 둔다.** `go-integrations-sdk`의 저장소 고유 지침(삭제 미제공)이 최상위 제약이다.
- **navi(`/Volumes/Develop/workspace/github/navi`, `github.com/syakuis/my-agent`)는 기능·구조 참고용이다.** 어떤 기능이 필요한지와 어떻게 추상화했는지만 참고한다 — **코드도, 라이브러리 선택도, 버전도 그대로 물려받지 않는다.** 그 저장소는 `develop` 브랜치 기준이며 이 기능 작업으로 수정하지 않는다.
- **계획 문서는 별도 커밋.** CLI 저장소 신규 생성은 사용자 승인 후.

## 🎯 Why

- AI가 Slack으로 결과를 보내거나 채널·스레드를 조회할 수단이 없다. 현재 메신저 연동은 `dooray-mcp`의 `messenger_*` 툴뿐이다.
- navi가 이미 Slack 송신을 구현해 **필요한 기능과 토큰 종류가 검증돼 있다** — 그 지식을 SDK로 승격시킨다.
- 기존 MCP 5종과 동일한 stdio 어댑터 구조를 쓴다 — 새 서비스 형태를 만들지 않는다 ([mcp-design.md](../mcp-design.md)).

## ⚠️ 확인할 것 (Brain Dump)

- **봇 토큰(`xoxb-`)만 필요하다.** 앱 토큰(`xapp-`)은 Socket Mode(수신) 전용이라 이 범위에서는 쓰지 않는다 — navi가 둘 다 요구하는 것과 다르다 (`navi/services/messenger-relay/internal/messenger/slack.go:70`).
- **라이브러리는 `slack-go/slack` v0.29.0.** Slack 공식 Go SDK는 존재하지 않고 이게 사실상 표준이다(`nlopes/slack`은 이 저장소로 이관된 뒤 deprecated). `pkg/github`(go-github)·`pkg/gitlab`(go-gitlab)이 서드파티 래퍼를 쓰는 것과 같은 방식이다.
- 🔴 **`slack-go/slack`은 아직 v0.x라 마이너 릴리스에서 하위 호환이 깨질 수 있다**(저장소가 명시). `go.mod`에 정확한 버전을 고정하고 올릴 때 변경 로그를 본다. navi는 v0.15.0에 머물러 있어 현행과 14 마이너 차이가 나므로 **navi 코드의 호출 시그니처를 그대로 믿지 않는다.**
- **읽기는 요청 시점 조회다.** `conversations.history`·`conversations.replies`로 과거 메시지를 가져올 수 있으므로 수신 없이도 AI가 채널 내용을 읽는다. 못 하는 것은 "새 메시지가 오면 AI가 자동으로 깨어나는 것"뿐이다.
- **코드블록 전송은 별도 커맨드로 만들지 않는다.** `--code` 플래그로 처리한다. navi는 `SendCode`/`ReplyCode`로 메서드를 나눴지만 CLI에서는 플래그가 자연스럽다.
- **툴 이름이 `dooray-mcp`와 의미상 겹친다** (`messenger_channel_list`, `messenger_send`, `messenger_dm`). `slack-mcp`는 서비스 자체가 분리돼 있으므로 접두어 없이 `channel_list`·`message_send`로 둔다.

## 🔥 Priority To Do

- [x] **1단계 SDK**: `go-integrations-sdk/pkg/slack`
- [x] **2단계 CLI**: `go-slack-cli` 신규 저장소
- [x] **3단계 MCP**: `services/slack-mcp`

## 🛠 Task Breakdown

- **1단계 SDK**: 송신·조회 함수 12개 + `APIError`. 수신·삭제 없음 → [작업 문서](../../../go-integrations-sdk/docs/work-20260823-slack-sdk.md)
- **2단계 CLI**: `go-grafana-cli` 구조를 따른다 → [작업 문서](../../../go-platform-cli/cli/slack/docs/work-20260823-slack-cli.md)
- **3단계 MCP**: 툴 12개 (읽기 7 + 쓰기 4 + 거부 스텁 1) → [작업 문서](../work-20260823-slack-mcp.md)

## 2단계 상세 — go-slack-cli

계획이 [`go-slack-cli/docs/work-20260823-slack-cli.md`](../../../go-platform-cli/cli/slack/docs/work-20260823-slack-cli.md)로 이동했다 (2026-08-23 저장소 생성).

## ✅ 결과

**AS-IS → TO-BE**
- AS-IS: AI가 Slack으로 결과를 보내거나 채널·스레드를 조회할 수단이 없었다
- TO-BE: `slack` MCP 서버(툴 12개)로 채널·스레드·사용자 조회와 메시지 송신(전송·답글·수정·DM)을 한다

**결정**
- `message_send`/`message_reply`/`dm_send`를 별도 위험 등급 논의 없이 포함했다 — 전송 후
  취소할 수 없는 쓰기지만, `mr_merge`처럼 코드·히스토리를 되돌릴 수 없게 만드는 게 아니라
  "메시지가 전달됐다"는 사회적 사실만 남긴다. Description에 "전송 후 취소할 수 없다"만 명시했다
- `message list`/`thread view`가 공유하는 결과 타입을 CLI의 형제 커맨드 패키지가 아니라
  `cliutil`에 뒀다 — 패키지 경계 원칙(상위→하위, 형제 간 직접 참조 금지)을 지키기 위해서다
- `go-integrations-sdk/pkg/slack`가 slack-go의 타입을 공개 API에 노출하지 않는다 —
  slack-go가 아직 v0.x라 마이너 업그레이드가 CLI까지 전파되지 않게 한다

**변경**
- `go-integrations-sdk/pkg/slack` 신설(slack-go 기반, 함수 12개), `go-slack-cli` 신설(커맨드
  12개), `services/slack-mcp` 신설(툴 12개)
- 세 저장소 모두 실제 바이너리로 검증했다: CLI는 가짜 봇 토큰으로 실제 Slack API에 호출해
  12개 커맨드 전부 `invalid_auth` 정상 전달까지, MCP는 stdio로 실제 바이너리에 연결해 툴
  목록·`channel_list`·`message_delete` 호출까지

**핵심 팩트**
- **(2026-08-23) 실제 봇 토큰으로 쓰기 경로까지 검증 완료.** `message send` → `message reply` →
  `thread view` → `message update`를 실제 채널(private, 멤버 2명) 대상으로 순서대로 실행해
  전부 성공을 확인했다. `dm send`는 상대가 실제 사람이라 별도 승인 없이는 보내지 않아 미검증.
  `user list`/`user view`는 이 토큰에 `users:read` 스코프가 없어 `missing_scope` 에러 확인 —
  코드 문제가 아니라 Slack 앱 쪽에 스코프 추가 후 재설치가 필요하다는 뜻이다(스코프 표는
  `go-slack-cli/README.md` 참고). 🔴 검증에 쓴 봇 토큰이 대화 채팅에 평문으로 노출된 뒤라
  사용자가 재발급(rotate)할 예정이다.
- `go-integrations-sdk/pkg/slack/v0.1.0` 태그를 발행·push했다(2026-08-23) — `go-slack-cli`의
  committed `go.mod`가 이제 이 버전을 `require`하며 로컬 `go.work` 없이도 빌드된다. 다만
  `go-slack-cli` 저장소 자신은 아직 태그가 없어, `services/slack-mcp/build.sh`가 GitLab
  Package Registry에서 `slack-cli` 바이너리를 자동으로 받는 경로는 여전히 없다 — 소스를
  clone해 `./build.sh`로 직접 빌드해야 한다

## 📝 Notes

- 🔴 **Telegram을 제외한 이유 (2026-08-23 사용자 결정 — 재논의하지 않는다).** Telegram Bot API에는 **대화 이력 조회 API가 없다.** `getUpdates`는 저장된 메시지 조회가 아니라 봇의 미수신 업데이트 큐를 비우는 것이고, 한 번 가져가면 영구 삭제되며 안 가져가도 24시간 후 버려진다. 그룹에서는 privacy mode면 멘션·명령어만 들어온다. 즉 Telegram에서 메시지를 읽으려면 **상시 daemon이 받아서 우리 저장소에 쌓아야** 하고(조회 대상이 Telegram이 아니라 우리 DB가 된다), 그건 "api만"의 범위를 넘는다. 개인 계정 MTProto API는 이력 조회가 되지만 봇이 아니라 사용자 계정 로그인이라 성격·리스크가 다르다.
- **navi는 이 기능과 역할이 다르다.** navi는 수신까지 하는 relay(메신저 → Redis Stream → AI → 메신저)이고, 이 기능은 AI가 능동적으로 호출하는 송신·조회 도구다. 나중에 수신이 필요해지면 `*-webhook-mcp`/`*-poll-mcp` 계열(daemon형)로 별도 검토한다.
- Slack `chat.delete`는 SDK에 함수를 만들지 않으므로 CLI에도 노출 경로가 없다. MCP의 거부 스텁만 존재한다.
- **파일 업로드·리액션·핀 고정은 제외한다.** 첫 버전은 텍스트 송신과 조회로 한정한다. 필요해지면 SDK부터 별도 작업으로 채운다.
