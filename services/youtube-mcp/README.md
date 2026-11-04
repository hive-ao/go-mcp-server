# youtube-mcp

`youtube-cli`(`go-platform-cli`의 `cli/youtube`)를 MCP(Model Context Protocol) 서버로 감싼다. `youtube-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

채널·영상·재생목록·댓글·자막 조회, 영상 업로드·수정·썸네일, 재생목록 생성·수정·항목 추가, 댓글 답글, 자막 업로드, 통계(YouTube Analytics) 조회를 노출한다. 삭제류 5개(`video_delete`·`playlist_delete`·`playlist_item_remove`·`comment_delete`·`caption_delete`)는 항상 거부된다. 업로드·재생목록 생성의 기본 공개 상태는 `private`이고, `public`은 사용자가 명시했을 때만 쓴다.

## 사전 준비

`youtube-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 저장소를 clone해 `cli/youtube`에서 `./build.sh`로 빌드
- `YOUTUBE_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`youtube-cli` 자체의 설정과 로그인이 되어 있어야 한다 — 아래 「OAuth 준비」. 이 서버는 자격증명을 다루지 않고, 브라우저가 필요한 `auth login`은 툴로 노출하지 않는다. 툴이 `auth` 오류를 내면 사람이 터미널에서 `youtube-cli auth login`을 실행해야 한다.

## OAuth 준비 (사람이 한 번)

업로드·통계는 채널 소유자의 권한이 필요해 서비스 계정이 아니라 OAuth 사용자 동의로 인증한다.

### 1. Google Cloud — OAuth 클라이언트 만들기 (https://console.cloud.google.com)

1. 프로젝트를 고르거나 새로 만든다.
2. 「API 및 서비스 › 라이브러리」에서 **YouTube Data API v3**와 **YouTube Analytics API**를 각각 「사용」으로 켠다.
3. 「API 및 서비스 › OAuth 동의 화면」을 설정한다. 테스트 상태면 「테스트 사용자」에 채널 소유 Google 계정을 추가한다.
4. 「사용자 인증 정보 › 사용자 인증 정보 만들기 › OAuth 클라이언트 ID」 — 애플리케이션 유형은 **데스크톱 앱**. 만든 뒤 JSON을 내려받는다.

### 2. 이 PC에 설정하고 로그인하기

```bash
mkdir -p ~/.youtube-cli && chmod 700 ~/.youtube-cli
mv ~/Downloads/<받은파일>.json ~/.youtube-cli/client_secret.json
chmod 600 ~/.youtube-cli/client_secret.json
youtube-cli config init --client-secret-file ~/.youtube-cli/client_secret.json
youtube-cli auth login     # 브라우저가 열린다. 채널 소유 계정으로 동의
youtube-cli channel view   # 채널 정보가 나오면 성공
```

- 채널을 여럿 쓰면 `--profile <이름>`으로 프로필마다 로그인한다. MCP 툴은 `profile` 입력으로 고른다.
- Data API 기본 쿼터는 하루 10,000단위다. 업로드 1회 약 1,600, 검색 100단위라 하루 업로드는 6건 안팎이다. 초과하면 `quota` 오류가 난다.
- 클라이언트 JSON과 토큰(`~/.youtube-cli/token.json`)은 메신저·저장소에 올리지 않는다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처를 감지해 `~/.local/bin/youtube-mcp`에 설치한다 (sudo 불필요). 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "youtube": {
      "command": "youtube-mcp"
    }
  }
}
```

전체 등록 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

- 조회: `channel_view`, `video_list`, `video_view`, `search`, `playlist_list`, `playlist_view`, `comment_list`, `caption_list`, `analytics_report`
- 쓰기: `video_upload`, `video_update`, `video_thumbnail_set`, `playlist_create`, `playlist_update`, `playlist_item_add`, `comment_reply`, `caption_upload`
- 항상 거부: `video_delete`, `playlist_delete`, `playlist_item_remove`, `comment_delete`, `caption_delete`

모든 툴은 `profile`을 받고, 비우면 기본 프로필을 쓴다. 파일을 받는 툴(`video_upload`·`video_thumbnail_set`·`caption_upload`)은 MCP 서버가 도는 PC의 절대 경로를 받는다. 목록은 `limit` 기본 25·최대 200, 통계는 기본 100행·최대 1000행이다.
