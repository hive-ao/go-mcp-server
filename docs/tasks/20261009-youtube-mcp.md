# youtube-mcp — YouTube 업로드·조회·통계 MCP

## 배경

요구(사용자 2026-10-09, 그대로): "유투브 mcp 가 필요하것다. 이건 업로드 조회 통계 모든 기능을 제공하는 거다"

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **세 층 — SDK `go-integrations-sdk/pkg/youtube` → 새 저장소 `go-youtube-cli`(바이너리 `youtube-cli`) → `services/youtube-mcp`.** 회사에 의존하지 않는다(`CLAUDE.md` 「회사에 의존하지 않는다」).
2. **API**: YouTube Data API v3(`google.golang.org/api/youtube/v3`) + YouTube Analytics API v2(`google.golang.org/api/youtubeanalytics/v2`). `pkg/ga4`와 같은 `google.golang.org/api` 계열이라 버전도 맞춘다(v0.250.0).
3. **인증은 OAuth 사용자 동의** — 업로드·통계는 채널 소유자의 권한이 필요하고, 서비스 계정은 YouTube 채널에 쓸 수 없다.
   - 사람이 Google Cloud에서 「OAuth 클라이언트 ID(데스크톱 앱)」를 만들어 JSON을 `~/.youtube-cli/client_secret.json`에 둔다.
   - `youtube-cli auth login`이 브라우저를 열고 로컬 루프백(`http://127.0.0.1:<임의 포트>`)으로 코드를 받아 리프레시 토큰을 `~/.youtube-cli/token.json`(권한 600)에 저장한다. 이후 명령은 토큰을 자동 갱신한다. `auth status`·`auth logout`(토큰 파일 삭제 — 로컬 파일이라 되돌림은 다시 로그인).
   - 스코프: `youtube.upload`·`youtube`(관리)·`yt-analytics.readonly`·`youtube.force-ssl`(댓글·자막).
   - 프로필로 채널을 여럿 둘 수 있다(`--profile`, 프로필마다 토큰 파일).
4. **기능 범위 — "모든 기능"을 이렇게 정의한다**(삭제는 거부 스텁):

   | 영역 | CLI 명령 | MCP 툴 |
   |---|---|---|
   | 채널 | `channel view [--mine\|<id>]` | `channel_view` — 구독자·조회수·영상 수·업로드 재생목록 |
   | 영상 조회 | `video list [--mine] [--playlist] [--limit]`, `video view <id>` | `video_list`·`video_view` — 제목·설명·태그·공개 상태·통계 |
   | 검색 | `search <query> [--channel] [--type] [--limit]` | `search` |
   | 업로드 | `video upload <파일> --title [--description] [--tags] [--privacy private\|unlisted\|public] [--category] [--publish-at]` | `video_upload` — 파일 **경로**를 받는다(MCP가 로컬에서 돈다 — base64로 옮기지 않는다) |
   | 영상 수정 | `video update <id> [--title] [--description] [--tags] [--privacy] [--publish-at]` | `video_update` |
   | 썸네일 | `video thumbnail <id> <이미지파일>` | `video_thumbnail_set` |
   | 재생목록 | `playlist list [--mine]`, `playlist view <id>`, `playlist create`, `playlist update`, `playlist add <playlist> <video>` | `playlist_list`·`playlist_view`·`playlist_create`·`playlist_update`·`playlist_item_add` |
   | 댓글 | `comment list <video> [--limit]`, `comment reply <commentId> --text` | `comment_list`·`comment_reply` |
   | 자막 | `caption list <video>`, `caption upload <video> <파일> --language` | `caption_list`·`caption_upload` |
   | 통계 | `analytics report --metrics --dimensions --start --end [--video] [--filters] [--sort] [--limit]` | `analytics_report` — 조회수·시청 시간·평균 시청 시간·구독자 증감·좋아요·트래픽 소스·국가·기기 등(Analytics API `reports.query` 그대로의 지표·차원 이름) |
   | 삭제류 | — | `video_delete`·`playlist_delete`·`playlist_item_remove`·`comment_delete`·`caption_delete` 거부 스텁 |

5. **업로드 기본 공개 상태는 `private`.** 공개(`public`)는 호출자가 명시해야 한다 — 공개는 밖으로 나가는 행위라 AI가 기본값으로 공개하지 않게 한다. MCP 툴 설명에도 "public은 사용자가 명시했을 때만"을 적는다.
6. **업로드는 재개 가능한(resumable) 업로드**로 하고, 진행률은 CLI의 표준 오류로만 낸다(에이전트 JSON 출력은 결과 하나).
7. **쿼터 안내**: Data API 기본 하루 10,000단위, 업로드 1회 약 1,600단위, 검색 100단위. 쿼터 초과 오류는 코드 `quota`로 분류한다.
8. **토큰 절약**: 목록 기본 25건·최대 200, 설명(description)은 목록에서 200자로 자르고 `video_view`에서만 전체. 통계는 `limit` 기본 100.
9. **오류 코드**(`go-ga4-cli` 방식): `auth`(토큰 없음·만료·동의 철회 — `youtube-cli auth login` 안내), `quota`, `not_found`, `invalid_argument`, `forbidden`(채널 권한 없음), `error`.

## 할일별 작업

### 1. SDK — `/Volumes/Develop/workspace/devtools/go-integrations-sdk`
브랜치: `origin/main`에서 로컬 `feat/youtube-sdk`.
소유 파일: `pkg/youtube/`(신규 — 독립 `go.mod`·`auth.go`(OAuth 설정·토큰 저장소 인터페이스)·`channel.go`·`video.go`·`upload.go`·`playlist.go`·`comment.go`·`caption.go`·`analytics.go`·`*_test.go`·`README.md`), 루트 `go.work`(`use` 한 줄), `docs/design.md`(pkg 표 한 줄), `.github/workflows/ci.yml`·`Makefile`(모듈 목록), `CHANGELOG.md`·`changelog/20261009.md`
- 위 표의 API를 감싼다. 토큰 저장은 인터페이스로 두고 파일 구현은 CLI 몫. 완료 기준: httptest(`option.WithEndpoint`·`option.WithHTTPClient`)로 요청·응답 변환·업로드 요청 형태·오류 분류 검증, `go vet`·`go test` 통과, 커밋 `feat: pkg/youtube YouTube Data·Analytics 클라이언트 추가`.

### 2. CLI — `/Volumes/Develop/workspace/devtools/go-youtube-cli`(신규, 로컬 저장소는 계획자가 만들어 둔다)
참고 구조: `/Volumes/Develop/workspace/devtools/go-ga4-cli`. 소유 파일: 저장소 전체.
- 위 표의 명령 전부 + `auth login|status|logout`, `config init [--profile]`(client_secret 경로). 실측은 하지 않는다 — 🔴 실제 업로드·수정·댓글 금지. `client_secret.json`·토큰 없이 실행했을 때 `auth` 오류와 안내 문구까지만 확인. 완료 기준: 빌드·vet·테스트 통과, README(OAuth 클라이언트 만드는 법·`auth login`·쿼터), 커밋 `feat: youtube-cli — YouTube 업로드·조회·통계 CLI 신설`.

### 3. MCP — `/Volumes/Develop/workspace/devtools/go-mcp-server`
브랜치: `feat/youtube-mcp`(계획 문서가 커밋돼 있다).
소유 파일: `services/youtube-mcp/`(신규, `ga4-mcp` 구조), 루트 `go.work`·`Makefile`(`SVCS`)·`.github/workflows/ci.yml`(모듈 목록), `services/README.md`·루트 `README.md`, `docs/mcp-design.md`(서비스 절), `skills/youtube-mcp/`(다른 서비스에 있으면), `CHANGELOG.md`·`changelog/20261009.md`
- 위 표의 툴 + 거부 스텁 5개, 모든 툴 `profile` 입력. `auth login`은 브라우저가 필요해 MCP 툴로 노출하지 않는다 — `auth` 오류면 "사람이 터미널에서 `youtube-cli auth login`" 안내. README에 OAuth 준비 절차(사람용)를 `ga4-mcp` README처럼 적는다. 완료 기준: fake-CLI 테스트(툴 개수·인자 조립·업로드 기본 private), `make build`·`make test` 통과, 커밋 `feat: youtube-mcp 신설`.

## 범위 밖

- 사람 — OAuth 클라이언트 ID 만들기·`auth login`, GitHub 저장소 생성·푸시·태그, 하이브 카탈로그 등록. 실측 할일은 로그인한 뒤.
- 라이브 스트리밍, 커뮤니티 게시물, 수익(Reporting API 대량 보고서), 쇼츠 전용 기능.

## 진행 상태

- [x] 1. SDK — #c5d8b041, go-integrations-sdk `a85dcf6`(feat/youtube-sdk). 8MiB보다 작은 파일은 라이브러리가 multipart 한 번으로 보내 진행률 콜백이 없다(큰 파일만 재개 가능 업로드+진행률)
- [x] 2. CLI — #53497ff0, go-youtube-cli `1428b58`(main). 상태 디렉터리는 `YOUTUBE_CLI_HOME`(기본 `~/.youtube-cli`), `forbidden`은 종료 코드 7. 자격증명 없음 → `auth`(2)+안내. `go.mod`는 `pkg/youtube` v0.1.0 — 태그 전엔 go.work replace
- [x] 3. MCP — #2a52ad30, `35ba552`. 툴 22개(조회 9·쓰기 8·거부 5), 업로드·재생목록 생성 기본 private, 모든 툴 `profile`
- [x] 배포(사용자 승인 2026-10-09) — SDK PR #7 → `pkg/youtube/v0.1.0`, `hive-ao/go-youtube-cli`(비공개) `main`(`60e88e9`)·`v0.1.0`, go-mcp-server PR #8 병합
