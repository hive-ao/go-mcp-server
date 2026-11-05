---
name: slack-mcp
description: Use when the user needs to read or post Slack channel/thread messages, look up channels or users, or send a direct message through the slack MCP server — such as posting a deploy notification, replying in a thread, or checking who's in a channel. The server cannot receive events (no Socket Mode) and message_delete always refuses.
---

# slack-mcp

Slack 채널·스레드·사용자를 조회하고 메시지를 전송 전용 MCP tools로 다룬다.

## 사전 확인

`slack` MCP 서버가 연결되어 있는지 확인한다. `invalid_auth` 같은 인증 오류가 나면 토큰을
직접 바꾸려 하지 말고, 서버 운영자에게 `~/.slack-cli/config.yaml`의 `bot_token`을
확인하도록 안내한다.

## 워크스페이스(프로필) 고르기

Slack 워크스페이스가 여럿일 수 있다. 모든 tool(삭제 거부 스텁 제외)은 선택 입력
`profile`을 받고, 생략하면 기본 프로필이다. 사용자가 다른 워크스페이스를 말하면 먼저
`profile_list`로 이름을 확인해 `profile`에 넣는다. 송신 tool은 엉뚱한 워크스페이스로
보내면 취소할 수 없으니 프로필을 확인하고 보낸다. 목록에 없는 워크스페이스면 설정을
대신 만들지 말고 운영자에게 프로필 추가를 안내한다.

## tool 선택

- 채널: `channel_list`, `channel_view`, `channel_members`
- 메시지: `message_list`, `message_send`, `message_reply`, `message_update`
- 스레드: `thread_view`
- 사용자: `user_list`, `user_view`
- DM: `dm_send`
- 프로필: `profile_list`
- `message_delete`는 항상 거부된다 — 삭제가 필요하면 사람이 Slack 클라이언트에서
  직접 하도록 안내한다.

## 안전 경계

`message_send`/`message_reply`/`dm_send`는 **전송 후 취소할 수 없다.** 사용자가 명시적으로
요청했을 때만 호출한다 — 대화 맥락에서 다음 단계로 추론해 자동으로 보내지 않는다.
`message_update`로 내용을 고칠 수는 있지만 이미 알림을 받은 사람에게는 이미 전달된 것이다.

## 대표 워크플로우

### 배포 알림 전송

1. `channel_list`로 대상 채널을 찾는다(이름을 모르면 사용자에게 확인한다).
2. `message_send`로 알림을 보낸다. 후속 세부사항이 있으면 반환된 `timestamp`로
   `message_reply` 스레드 답글을 단다.

### 스레드 찾기·읽기

토큰을 아끼려면 좁혀서 읽는다. `channel`은 ID 대신 이름(`#general`)도 된다.

1. `message_list`에 `threads_only`(답글 달린 메시지만)·`query`(본문 키워드)·`oldest`(예: `2d`)·작은 `limit`을
   준다. 결과의 `reply_count`/`latest_reply`로 스레드 규모를 안다.
2. `thread_view`로 읽는다 — 기본은 부모 + 최근 20개 답글(오래된 순)이다. **첫 원소는 부모 메시지**이고 그
   `reply_count`가 전체 답글 수다 — 받은 답글이 그보다 적으면 이전 답글이 남아 있다. 더 이전은 받은 가장
   오래된 답글의 ts를 `latest`로 주어 거슬러 읽는다.
3. 본문은 `max_chars`(기본 500)로 잘리고 잘린 메시지에는 `truncated: true`가 붙는다. 전문이 필요한 메시지만
   `max_chars: 0`으로 다시 읽는다.
4. 사용자가 요청했을 때만 `message_reply`로 스레드에 답한다.
