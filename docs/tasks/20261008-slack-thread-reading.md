# slack-mcp — 채널·스레드를 적게 읽고 정확히 찾기

## 배경

요구(사용자 2026-10-08, 그대로): "특정 채널을 읽고 해당 채널에 스레드를 찾고 스레드에 메시지를 남기거나 읽게하고 채널이나 스레드는 최근 몇개까지만 읽어야 토큰 낭비가 없겠지 뭐 이런것들이 구현되어있나? 없으면 계획해라"

## 지금 있는 것 (조사 2026-10-08)

| 하려는 일 | 툴 | 상태 |
|---|---|---|
| 채널 메시지 최근 N개 읽기 | `message_list`(`limit`, 기본 20) | ✅ |
| 스레드 읽기 | `thread_view` | ⚠️ 답글을 **전부** 가져온다(`ListThreadReplies`가 끝까지 페이지 순회) — 긴 스레드는 토큰 낭비 |
| 스레드에 답글 | `message_reply`(`thread_ts`) | ✅ |
| 채널에 글쓰기·수정·DM | `message_send`·`message_update`·`dm_send` | ✅ |
| 채널을 이름으로 지정 | — | ❌ 모든 툴이 채널 ID만 받는다. 이름을 알려면 `channel_list`로 워크스페이스 전체 채널을 받아야 한다 |
| 어느 메시지가 스레드인지 알기 | — | ❌ `Message`에 `reply_count`·`latest_reply`가 없다. 답글 달린 메시지를 구분 못 한다 |
| 스레드 찾기(키워드·기간) | — | ❌ 시간 범위(`oldest`/`latest`)도, 내용 필터도 없다 |
| 누가 썼는지 | — | ⚠️ `user_id`만. 이름을 보려면 사용자마다 `user_view` |
| 긴 메시지 | — | ⚠️ 본문을 자르지 않는다 |

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **순서는 SDK(`go-integrations-sdk/pkg/slack`) → CLI(`go-slack-cli`) → MCP(`services/slack-mcp`)**(`CLAUDE.local.md`). 저장소마다 할일 하나, `--depends-on`으로 잇는다.
2. **채널은 ID 또는 이름(`#` 있든 없든)을 받는다.** CLI가 `^[CGD][A-Z0-9]{8,}$`면 ID로, 아니면 이름으로 보고 `conversations.list`에서 정확히 일치하는 채널을 찾는다(없으면 비슷한 이름 후보를 오류에 담는다). MCP 입력 설명을 "channel ID or name"으로 바꾼다. `channel_list`에는 `query`(이름 부분 일치)와 `limit`을 둔다.
3. **메시지에 스레드 정보를 싣는다** — `reply_count`·`latest_reply`·`thread_ts`. `message_list`에 `threads_only`(답글 있는 메시지만)를 둔다.
4. **스레드 찾기는 받아 온 창 안에서 거른다** — `message_list`에 `oldest`·`latest`(Slack ts 또는 `2h`·`3d`·RFC3339), `query`(본문 부분 일치, 대소문자 무시). 이때 `limit`은 **거른 뒤** 개수이고, 스캔은 최대 1000개(`scan_limit`)로 막는다. Slack `search.messages`는 봇 토큰으로 못 쓰고 사용자 토큰이 필요해 쓰지 않는다.
5. **`thread_view`는 부모 + 최근 N개 답글**(`limit`, 기본 20, 0이면 전부). 응답에 `total_replies`와 잘렸는지(`truncated`)를 싣는다. 더 이전 답글은 `latest`(이 ts보다 이전)로 거슬러 읽는다.
6. **본문 자르기**: MCP의 `message_list`·`thread_view`에 `max_chars`(기본 500, 0이면 자르지 않음). 잘린 메시지는 `truncated: true`. CLI는 `--max-chars`(기본 0 — 사람이 쓰는 CLI는 자르지 않음).
7. **작성자 이름**: CLI가 결과에 나온 서로 다른 user_id만 `users.info`로 조회해(한 번 실행 안에서 캐시) `user_name`을 붙인다. 기본으로 켠다. 본문 속 `<@U…>` 멘션도 같은 캐시로 `@이름`으로 바꾼다.
8. **봇이 채널 멤버가 아니면 읽지 못한다**(`not_in_channel`). 이 오류는 "봇을 채널에 초대해야 한다"로 바꿔 보여 준다 — 우회(자동 join)는 하지 않는다. 채널 가입은 밖으로 보이는 행위다.
9. **브랜치**: 저장소마다 main에서 로컬 `feat/slack-thread-reading`. 푸시·PR·태그는 사람. CLI는 SDK 태그 전이라 `go.work`(커밋 금지)로 `../go-integrations-sdk/pkg/slack`을 오버레이한다(드라이브·두레이 구성원 검색과 같은 방식).

## 할일별 작업

### 1. SDK — `/Volumes/Develop/workspace/devtools/go-integrations-sdk`

소유 파일: `pkg/slack/message.go`, `pkg/slack/channel.go`, `pkg/slack/*_test.go`, `pkg/slack/README.md`(있으면 해당 절)

- `Message`에 `ReplyCount int`·`LatestReply string`(json `reply_count`·`latest_reply`, omitempty).
- `ListMessagesOptions{Limit, Oldest, Latest, Cursor}` + `ListMessagesPage(channelID, opts) ([]Message, nextCursor string, error)` — 기존 `ListMessages`·`ListMessagesSince`는 그대로 둔다(호출처가 있다: slack-poll-mcp 등).
- `ListThreadRepliesOptions{Limit, Latest}` + `ListThreadRepliesLatest(channelID, ts, opts) (parent Message, replies []Message, total int, error)` — 부모 + 최근 N개.
- `FindChannelByName(name) (*Channel, error)` — `#` 제거, 정확히 일치. 없으면 sentinel 오류.
- 완료 기준: 단위 테스트, `go vet`·`go test` 통과, 커밋 `feat: pkg/slack 스레드 정보·기간 조회·최근 답글·채널 이름 조회 추가`.

### 2. CLI — `/Volumes/Develop/workspace/devtools/go-slack-cli`

소유 파일: `internal/cli/cliutil/`(채널 해석·사용자 이름 캐시·본문 자르기 — 새 파일 가능), `internal/cli/message/list.go`, `internal/cli/thread/view.go`, `internal/cli/channel/list.go`, 채널 인자를 받는 나머지 명령(`message send/reply/update`, `channel view/members`), `README.md`, `skills/`(있으면 명령 표), `CHANGELOG.md`·`changelog/20261008.md`

- 결정 2~8을 CLI 플래그로: `message list --oldest --latest --query --threads-only --scan-limit --max-chars`, `thread view --limit --latest --max-chars`, `channel list --query --limit`. 채널 인자 전부 이름 허용.
- **실측**(실 토큰, 읽기 전용): 이름으로 채널 지정, `--threads-only`, `--query`, `thread view --limit 3`이 부모+최근 3개를 주는지, 봇이 없는 채널의 오류 문구. 결과를 done 메모에. 🔴 메시지 전송 금지.
- 완료 기준: 빌드·테스트 통과, 실측 메모, 커밋 `feat: 채널 이름 지정·스레드 찾기·최근 답글만 읽기`.

### 3. MCP — `/Volumes/Develop/workspace/devtools/go-mcp-server`

소유 파일: `services/slack-mcp/internal/tools/{message,thread,channel,args}.go`, `services/slack-mcp/internal/tools/register_test.go`, `services/slack-mcp/README.md`, `skills/slack-mcp/`(있으면), `docs/features/slack-mcp.md`(체크리스트만), `CHANGELOG.md`·`changelog/20261008.md`

- 새 입력: `message_list`(`oldest`·`latest`·`query`·`threads_only`·`max_chars` 기본 500), `thread_view`(`limit` 기본 20·`latest`·`max_chars` 기본 500), `channel_list`(`query`·`limit`). 모든 `channel` 설명을 "channel ID or name".
- 툴 설명에 사용 흐름을 적는다: "스레드 찾기 = `message_list`(threads_only·query·oldest) → `thread_view`(limit) → `message_reply`".
- 완료 기준: fake-CLI 테스트로 인자 조립 검증, `make build`·`make test` 통과, 커밋 `feat: slack-mcp 채널 이름·스레드 찾기·읽기 범위 제한`.

## 범위 밖

- 사람 — 세 저장소 푸시·PR·머지, SDK `pkg/slack/v0.3.0` 태그, CLI `go.mod` 갱신.
- 워크스페이스 전체 검색(`search.messages`, 사용자 토큰 필요).
- 하이브의 슬랙 릴레이(`messenger-relay`)·`slack-poll-mcp` 수신 쪽 변경.

## 진행 상태

- [x] 1. SDK — #6864a440, go-integrations-sdk `83396dc`(feat/slack-thread-reading). `ListThreadRepliesLatest`는 전 페이지를 읽고 최근 N개만 남김, total=부모 reply_count, `Latest`는 배타
- [x] 2. CLI — #9820c62f, go-slack-cli `e570600`(feat/slack-thread-reading). 작성자 이름 기본 켬, `thread view` 잘림 안내는 stderr
- [ ] 2-1. 실측 미수행 — 이 기계에 Slack 봇 토큰이 없다(`~/.slack-cli/config.yaml` 없음, `SLACK_CLI_*` 없음). 사람이 설정한 뒤 읽기 전용으로: 이름으로 채널 지정, `--threads-only`, `--query`, `thread view --limit 3`, 봇이 없는 채널의 오류 문구. 필요한 봇 권한: `channels:read`·`groups:read`·`channels:history`·`groups:history`·`users:read`·`chat:write`
- [x] 3. MCP — #8d83321d, `ad5360d`. `max_chars` 생략 시 500, `thread_view` `limit` 생략 시 CLI 기본 20
- [ ] 실측 할일 #5f5d4b47(backlog) — 사람이 `~/.slack-cli/config.yaml`에 봇 토큰을 설정하면 todo로 올린다(사용자 결정 2026-10-08)
