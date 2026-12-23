---
name: youtube-mcp
description: Use when the user wants to work with their YouTube channel through the youtube MCP server — look at channel/videos/playlists/comments/captions, upload or edit a video, manage playlists, reply to comments, upload captions, or pull analytics (views, watch time, subscribers by day/country/traffic source). It cannot delete anything.
---

# youtube-mcp

YouTube 채널을 조회하고, 업로드·수정하고, 통계를 본다.

## 사전 확인

`youtube` MCP 서버가 연결되어 있는지 확인한다. `auth` 오류가 나면 로그인이 없거나 만료된 것이다 — 로그인은 브라우저가 필요해 툴로 할 수 없다. 사용자에게 설정 화면의 「구글 로그인」이나 터미널의 `youtube-cli auth login --profile <이름>`을 안내한다(키·클라이언트 ID 없이 된다). 채널이 여럿이면 `profile`로 고른다.

## tool 선택

- 내 채널: `channel_view`, 내 영상 `video_list`(설명은 200자까지) → 상세·전체 설명은 `video_view`
- 검색: `search` — 호출당 쿼터 100단위라 자기 영상은 `video_list`를 쓴다.
- 업로드·수정: `video_upload`, `video_update`, `video_thumbnail_set`
- 재생목록: `playlist_list`·`playlist_view`·`playlist_create`·`playlist_update`·`playlist_item_add`
- 댓글·자막: `comment_list`·`comment_reply`, `caption_list`·`caption_upload`
- 통계: `analytics_report` — 지표(`views`·`estimatedMinutesWatched`·`averageViewDuration`·`subscribersGained`·`likes`)와 차원(`day`·`video`·`country`·`deviceType`·`insightTrafficSourceType`)은 API 이름 그대로.

## 규칙

- 업로드·재생목록 생성은 기본 `private`이다. `public`은 사용자가 공개하라고 명시했을 때만 쓴다. `video_update`로 `public`으로 바꾸는 것도 같다.
- 업로드·수정·답글은 밖으로 나가는 행위다 — 제목·공개 상태·답글 문구를 사용자와 확인한 뒤 부른다. 업로드는 쿼터 약 1,600단위(하루 기본 10,000)라 반복 호출하지 않는다.
- `video_update`에서 `description`·`tags`를 생략하면 그대로 두고, 빈 값으로 주면 비운다.
- 삭제류 툴(`video_delete` 등)은 항상 거부된다 — 거부 메시지를 그대로 전하고 우회하지 않는다.
