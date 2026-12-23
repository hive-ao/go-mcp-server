# go-mcp-server

여러 MCP(Model Context Protocol) 서버를 한 저장소에서 개발하는 Go 모노레포다. 공통 코드는 `pkg/`에서 공유해 보일러플레이트를 줄이고, 각 MCP 서버는 `services/` 아래 독립 배포 단위로 관리한다.

## 구조

```
go-mcp-server/
├── pkg/           서비스 간 공유 라이브러리 (독립 go.mod)
├── services/      MCP 서버별 독립 배포 단위 (독립 go.mod)
├── deployments/   여러 서비스 통합 배포 정의 (docker-compose.yml)
├── go.work        워크스페이스 정의
├── Makefile       모듈 순회 build/test/tidy/lint
└── Procfile       로컬 다중 서비스 동시 실행 정의
```

모듈을 추가하는 규칙은 `pkg/README.md`, `services/README.md`를 참고한다. 구성 원칙 전체는 `~/.claude/guidelines/go-monorepo.md`를 따른다.

## 서비스

| 서비스 | 감싸는 대상 | 설명 |
|---|---|---|
| [`services/gitlab-mcp`](./services/gitlab-mcp) | `gitlab-cli` (서브프로세스) | GitLab MR·코멘트·디스커션 등을 MCP 툴로 노출 |
| [`services/dooray-mcp`](./services/dooray-mcp) | `dooray-cli` (서브프로세스) | Dooray 프로젝트·업무(post)·위키·드라이브·메신저·내 정보를 MCP 툴로 노출 |
| [`services/git-mcp`](./services/git-mcp) | `git-cli` (서브프로세스) | 여러 git 저장소의 status/log/diff/pull/fetch/checkout/clone을 MCP 툴로 노출 |
| [`services/github-mcp`](./services/github-mcp) | `github-cli` (서브프로세스) | GitHub 저장소·이슈·PR·라벨·webhook·Actions를 MCP 툴로 노출 |
| [`services/grafana-mcp`](./services/grafana-mcp) | `grafana-cli` (서브프로세스) | Grafana 대시보드·폴더·데이터소스, Loki 로그, Prometheus 메트릭, 알림·annotation·Tempo 트레이스 조회를 MCP 툴로 노출 (읽기 전용) |
| [`services/youtube-mcp`](./services/youtube-mcp) | `youtube-cli` (서브프로세스) | YouTube 채널·영상·재생목록·댓글·자막 조회, 업로드·수정·재생목록·답글·자막 업로드, 통계(Analytics) 조회를 MCP 툴 17개로 노출 (기본 공개 상태 `private`, 삭제는 항상-거부 스텁 5개) |
| [`services/quality-mcp`](./services/quality-mcp) | `quality-cli` (서브프로세스) | 테스트 커버리지 보고서(JaCoCo·Cobertura·lcov·Go) 요약과 바뀐 줄 중 테스트가 안 지나간 줄 조회를 MCP 툴 2개로 노출 (전부 읽기 전용) |
| [`services/aws-mcp`](./services/aws-mcp) | `aws-ro-cli` (서브프로세스) | AWS 계정 확인·EC2·ECS·CloudWatch Logs·S3·RDS·SSM 조회를 MCP 툴 8개로 노출 (전부 읽기 전용, 삭제는 항상-거부 스텁) |
| [`services/cloudflare-mcp`](./services/cloudflare-mcp) | `cloudflare-cli` (서브프로세스) | Cloudflare 존·DNS 레코드·Workers·Pages 조회와 DNS 레코드 추가(추가 전용)를 MCP 툴 7개로 노출 (삭제는 항상-거부 스텁) |
| [`services/ga4-mcp`](./services/ga4-mcp) | `ga4-cli` (서브프로세스) | Google Analytics(GA4) 계정·속성·차원/측정항목·보고서·실시간 보고서 조회와 프로필 목록을 MCP 툴 7개로 노출 (전부 읽기 전용) |
| [`services/sonarqube-mcp`](./services/sonarqube-mcp) | `sonar-cli` (서브프로세스) | SonarQube(자체 설치형·Cloud) 품질 게이트·이슈·지표·커버리지·규칙 조회를 MCP 툴 7개로 노출 (전부 읽기 전용) |
| [`services/kafka-mcp`](./services/kafka-mcp) | `kafka-cli` (서브프로세스) | Kafka 클러스터·토픽·컨슈머 그룹 조회와 그룹 미가입 메시지 조회를 MCP 툴로 노출 (거의 전부 읽기 전용, `topic_delete`만 항상-거부 스텁) |
| [`services/slack-mcp`](./services/slack-mcp) | `slack-cli` (서브프로세스) | Slack 채널·스레드·사용자 조회와 메시지 송신(전송·답글·DM)을 MCP 툴로 노출 (`message_delete`만 항상-거부 스텁) |
| [`services/apple-mcp`](./services/apple-mcp) | `apple-cli` (서브프로세스, 맥 전용) | 맥 Mail·Notes·Calendar(osascript)와 iCloud 드라이브 조회·쓰기를 MCP 툴로 노출. 계정 키 없이 맥 권한(자동화·캘린더·파일)만 쓴다. 삭제 툴 4개(`mail_delete` 등)는 항상-거부 스텁 |
| [`services/m365-mcp`](./services/m365-mcp) | `m365-cli` (서브프로세스) | Microsoft 365 메일·캘린더·To Do·OneDrive·OneNote와 범용 Graph `api`를 MCP 툴 53개로 노출 (보내기·초대 응답·공유 링크·덮어쓰기·`api` 쓰기는 기본 막힘, 삭제는 항상-거부 스텁) |
| [`services/telegram-mcp`](./services/telegram-mcp) | `telegram-cli` (서브프로세스) | 텔레그램 봇 API(보내기·편집·전달·고정·업데이트·웹훅·채팅·파일)와 사용자 계정 API(MTProto — 대화·메시지 읽기·보내기·검색·연락처), 범용 `api` 툴을 MCP 툴 29개로 노출. 메시지 삭제·세션 폐기는 CLI 허용 목록이 막는다. 비밀(봇 토큰·api id/hash·로그인 세션)은 하이브 키 저장소 |
| [`services/google-mcp`](./services/google-mcp) | `google-cli` (서브프로세스) | 구글 지메일·챗·캘린더·드라이브·킵·문서·스프레드시트·프레젠테이션·할일·연락처·설문지·미트·서치콘솔·광고(조회만)와 범용 `api`를 MCP 툴 105개로 노출 (보내기·삭제·공유·알림 나가는 일정 변경·`api` 쓰기는 기본 막힘) |
| [`services/brave-mcp`](./services/brave-mcp) | `brave-cli` (서브프로세스) | Brave Search 웹·뉴스·이미지·동영상 검색, 자동완성·맞춤법·요약·지역 장소 조회와 범용 `api`를 MCP 툴 11개로 노출 (읽기 전용, 요금제 한도 429는 `quota` 오류로 안내) — [기능 문서](./docs/features/brave-mcp.md) |
| [`services/weather-mcp`](./services/weather-mcp) | `weather-cli` (서브프로세스) | Open-Meteo 날씨 예보·대기질·과거 관측·지명 찾기와 범용 `api`를 MCP 툴 5개로 노출 (키 없이 동작·읽기 전용, 상업 키는 선택 칸) — [기능 문서](./docs/features/weather-mcp.md) |
| [`services/notion-mcp`](./services/notion-mcp) | `notion-cli` (서브프로세스) | Notion 검색·페이지·블록·데이터베이스·댓글·사용자 조회와 쓰기, 범용 `api`를 MCP 툴 28개로 노출 (보관(archive) 3종과 `api`의 POST·PUT·PATCH는 CLI 허용 목록이 열어야 실행, DELETE 없음) — [기능 문서](./docs/features/notion-mcp.md) |
| [`services/gitlab-webhook-mcp`](./services/gitlab-webhook-mcp) | GitLab 웹훅 (수신) | GitLab 프로젝트 웹훅 이벤트를 수집해 `list_events`/`wait_for_event`로 노출 |
| [`services/dooray-webhook-mcp`](./services/dooray-webhook-mcp) | Dooray 웹훅 (수신) | Dooray 프로젝트 웹훅 이벤트를 수집해 `list_events`/`wait_for_event`로 노출 |
| [`services/github-poll-mcp`](./services/github-poll-mcp) | GitHub (폴링) | 이슈·PR·워크플로우 실행 변경을 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — 웹훅을 받을 수 없는 환경의 대안 |
| [`services/gitlab-poll-mcp`](./services/gitlab-poll-mcp) | GitLab (폴링) | 이슈·MR 변경을 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — `gitlab-webhook-mcp`와 같은 목적, 웹훅 대신 폴링 |
| [`services/dooray-poll-mcp`](./services/dooray-poll-mcp) | Dooray (폴링) | 업무(post) 변경을 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — `dooray-webhook-mcp`와 같은 목적, 웹훅 대신 폴링 |
| [`services/slack-poll-mcp`](./services/slack-poll-mcp) | Slack (폴링) | 채널 메시지를 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — Slack은 웹훅형이 없다(Socket Mode는 상시 연결이 필요해 이 저장소의 웹훅/폴링 모양과 달라 채택하지 않음) |

앞의 일곱 서비스(`gitlab-mcp`/`dooray-mcp`/`git-mcp`/`github-mcp`/`grafana-mcp`/`kafka-mcp`/`slack-mcp`)는 CLI 소스를 재사용하지 않고 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행하는 stdio 기반 무상태 어댑터다 — Claude Code·Codex 같은 AI 코딩 호스트가 세션마다 spawn한다. `git-mcp`는 여러 저장소를 한 번에 다루는 `git-cli`의 특성상 결과가 저장소별 배열로 온다는 점이 다른 것들과 다르다. `grafana-mcp`는 감싸는 CLI(`grafana-cli`)의 내부 SDK가 조회 전용이라 노출 툴 전부가 읽기 전용이고, 항상-거부 삭제 스텁이 없다. `kafka-mcp`도 내부 SDK가 조회 전용이지만 예외가 하나 있다 — `topic_delete` 항상-거부 스텁을 둔다(CLI에 삭제 커맨드가 없어도, 토픽 삭제 요청이 실제로 들어올 개연성이 높다고 판단해서다). `slack-mcp`는 이 중 유일하게 쓰기(메시지 송신)가 존재 이유인 서비스다 — `message_delete`만 kafka-mcp와 같은 이유로 항상-거부 스텁이다. 설계 배경은 [`docs/mcp-design.md`](./docs/mcp-design.md) 참고.

뒤의 여섯 서비스(`gitlab-webhook-mcp`/`dooray-webhook-mcp`/`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`/`slack-poll-mcp`)는 성격이 다르다 — 범용 MCP client를 대상으로 하며, 웹훅 수신·폴링이 클라이언트 접속 여부와 무관하게 계속 동작해야 하므로 Streamable HTTP로 상시 구동되는 daemon이다. 이벤트는 `pkg/eventmcp`(bbolt)에 영속화된다. `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`는 MCP 호스트가 서버가 아니라 웹훅을 받을 수 없는 환경을 위한 폴링 대안이다 — GitLab/Dooray는 이미 웹훅 수신형 서비스가 있지만, 웹훅을 받을 수 없는 네트워크 환경(방화벽 등)에서는 폴링만이 유일한 선택지다. `slack-poll-mcp`는 웹훅형 짝이 아예 없다 — Slack 자체의 수신 메커니즘(Socket Mode)이 상시 WebSocket 연결을 전제해 이 저장소의 웹훅/폴링 두 모양과 다르기 때문이다. 설계 배경은 [`docs/event-mcp-design.md`](./docs/event-mcp-design.md) 참고, 사용법은 아래 "이벤트 수집 서비스 실행" 참고.

## mcp.json 등록 및 사용

### 1. 사전 준비

- `gitlab-cli`, `dooray-cli`, `git-cli`, `github-cli`, `grafana-cli`, `kafka-cli`, `slack-cli`가 설치되어 있고 각자 설정이 끝나 있어야 한다 (`~/.gitlab-cli/config.yaml`, `~/.config/dooray-cli/config.yaml`, `~/.git-cli/config.yaml`(clone에만 필요), `~/.github-cli/config.yaml`, `~/.grafana-cli/config.yaml`, `~/.kafka-cli/config.yaml`, `~/.slack-cli/config.yaml` 또는 해당 환경변수). `git-cli`는 `--agent --json` 모드를 지원하는 버전이어야 한다(`go-git-cli`의 `docs/work-20260713-2.md` 이후). 이 MCP 서버들은 자격증명을 다루지 않고 그대로 서브프로세스로 위임한다.
- 바이너리를 PATH에서 못 찾으면 `GITLAB_MCP_CLI_BIN`/`DOORAY_MCP_CLI_BIN`/`GIT_MCP_CLI_BIN`/`GITHUB_MCP_CLI_BIN`/`GRAFANA_MCP_CLI_BIN`/`KAFKA_MCP_CLI_BIN`/`SLACK_MCP_CLI_BIN` 환경변수로 경로를 직접 지정할 수 있다.
- `gitlab-mcp`·`dooray-mcp`·`ga4-mcp`·`grafana-mcp`·`kafka-mcp`·`slack-mcp`·`github-mcp`의 모든 툴은 선택 입력 `profile`을 받아 CLI의 `--profile`로 넘기고(생략하면 기본 프로필), `profile_list`로 설정된 프로필을 본다. 프로필을 지원하는 CLI 버전이 필요하다.
- `gitlab-cli`/`dooray-cli`/`git-cli`/`github-cli` 모두 원본 CLI 저장소를 체크아웃하지 않고도 준비할 수 있다 — 각 서비스의 `build.sh`(`services/gitlab-mcp`/`dooray-mcp`/`git-mcp`/`github-mcp`)가 CLI가 설치되어 있지 않으면 공개 저장소 `hive-ao/hive-releases`의 GitHub Release에서 고정 버전 바이너리를 인증 없이 받아 `~/.local/bin`에 설치한다. 받을 저장소는 `<CLI>_CLI_RELEASE_REPO`(`GITLAB_CLI_RELEASE_REPO` 등, 서비스별) 환경변수로 바꿀 수 있다. 자세한 내용은 각 서비스 README 참고. `grafana-cli`/`kafka-cli`/`slack-cli`는 이 다운로드 옵션이 없다 — 각 CLI 저장소를 직접 체크아웃해 `./build.sh`로 빌드해야 한다.

### Release에서 받기

릴리스 대상 변경이 `main`에 들어오면 CI(`release.yml`)가 다음 `vX.Y.Z` 태그를 달고 stdio MCP의 실행 파일을 GitHub Release 자산 `<서비스>-<os>-<arch>`(`os`는 `darwin`·`linux`, `arch`는 `arm64`·`amd64`)로 올린다. 대상 목록은 `release.yml`의 `SERVICES`이고, `apple-mcp`는 맥 전용이라 `DARWIN_ONLY_SERVICES`로 darwin 자산만 올린다. 저장소가 공개라 로그인 없이 받는다. 직접 빌드하지 않고 받으려면 아키텍처에 맞는 자산을 내려받아 `~/.local/bin`에 두고 실행 권한을 준다. 감싸는 CLI는 각 CLI 저장소 Release에서 따로 받는다. webhook·poll형 daemon은 Release 대상이 아니다.

```bash
curl -fsSL -o ~/.local/bin/gitlab-mcp https://github.com/hive-ao/go-mcp-server/releases/latest/download/gitlab-mcp-darwin-arm64
chmod +x ~/.local/bin/gitlab-mcp
```

### 패키지로 받기 (brew·deb·rpm·tar.gz)

`google-mcp`·`m365-mcp`·`apple-mcp`·`notion-mcp`·`telegram-mcp`·`brave-mcp`·`weather-mcp` 일곱 개(목록은 `release.yml`의 `PACKAGE_SERVICES`)는 실행 파일 말고 패키지도 같은 Release에 올린다. 아래 `<svc>`는 서비스 이름이고 `<ver>`은 태그에서 `v`를 뗀 버전이다. `apple-mcp`는 맥 전용이라 darwin 패키지(tar.gz·formula)만 있고 deb·rpm이 없다.

| 자산 | 설명 |
|---|---|
| `<svc>-v<ver>-<os>-<arch>.tar.gz` | 대상마다. 안에 `<svc>`와 `LICENSE` |
| `<svc>_<ver>_<amd64\|arm64>.deb` · `<svc>-<ver>-1.<x86_64\|aarch64>.rpm` | linux만. `/usr/bin/<svc>`, 의존성 없음 |
| `<svc>.rb` | Homebrew formula. 탭 `hive-ao/tap`에 올라간다 |
| `SHA256SUMS` | 실행 파일·tar.gz·deb·rpm의 체크섬(일곱 서비스 전부 한 파일) |

```bash
# Homebrew(맥·linux) — 짝 CLI(`weather-cli`)가 함께 깔린다
brew install hive-ao/tap/weather-mcp

# Debian·Ubuntu(amd64·arm64) — 짝 CLI는 따로 설치한다
curl -fsSLO https://github.com/hive-ao/go-mcp-server/releases/download/v<ver>/weather-mcp_<ver>_amd64.deb
sudo apt install ./weather-mcp_<ver>_amd64.deb

# RHEL·Fedora(x86_64·aarch64) — 짝 CLI는 따로 설치한다
sudo dnf install https://github.com/hive-ao/go-mcp-server/releases/download/v<ver>/weather-mcp-<ver>-1.x86_64.rpm

# 그 밖 — tar.gz(weather-mcp와 LICENSE 두 파일)
curl -fsSL https://github.com/hive-ao/go-mcp-server/releases/download/v<ver>/weather-mcp-v<ver>-<os>-<arch>.tar.gz | tar -xz
install -m 0755 weather-mcp ~/.local/bin/

# 체크섬 확인(받은 자산이 있는 폴더에서, 맥은 shasum -a 256)
curl -fsSLO https://github.com/hive-ao/go-mcp-server/releases/download/v<ver>/SHA256SUMS
sha256sum --ignore-missing -c SHA256SUMS
```

`.deb`·`.rpm`은 nfpm이 만든다 — 로컬에서 패키지를 시험하려면 `make nfpm-install`로 고정 버전(`scripts/release/package.sh`의 `NFPM_VERSION`)을 깐 뒤 `scripts/release/package_test.sh`를 돌린다. 패키지는 Actions에서만 만들어 올린다.

### 2. gitlab-mcp / dooray-mcp / git-mcp / github-mcp / grafana-mcp / kafka-mcp / slack-mcp 빌드 및 설치

각 서비스의 `build.sh`가 현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin`에 설치한다 (sudo 불필요).

```bash
./services/gitlab-mcp/build.sh
./services/dooray-mcp/build.sh
./services/git-mcp/build.sh
./services/github-mcp/build.sh
./services/grafana-mcp/build.sh
./services/kafka-mcp/build.sh
./services/ga4-mcp/build.sh
./services/sonarqube-mcp/build.sh
./services/cloudflare-mcp/build.sh
./services/aws-mcp/build.sh
./services/quality-mcp/build.sh
./services/youtube-mcp/build.sh
./services/slack-mcp/build.sh
```

`~/.local/bin`이 PATH에 없다면 셸 설정에 추가한다. `dist/`(서비스별 아키텍처 산출물)는 `.gitignore`에 포함되어 커밋되지 않는다.

### 3. mcp.json 등록

**Claude Code**

이 저장소에서만 쓰려면 저장소 루트에 `.mcp.json`을 둔다 (프로젝트 범위). PATH에 설치했다면 이름만으로 충분하다.

```json
{
  "mcpServers": {
    "gitlab": { "command": "gitlab-mcp" },
    "dooray": { "command": "dooray-mcp" },
    "git": { "command": "git-mcp" },
    "github": { "command": "github-mcp" },
    "grafana": { "command": "grafana-mcp" },
    "ga4": { "command": "ga4-mcp" },
    "sonarqube": { "command": "sonarqube-mcp" },
    "cloudflare": { "command": "cloudflare-mcp" },
    "aws": { "command": "aws-mcp" },
    "quality": { "command": "quality-mcp" },
    "youtube": { "command": "youtube-mcp" },
    "kafka": { "command": "kafka-mcp" },
    "slack": { "command": "slack-mcp" }
  }
}
```

`.mcp.json`은 커밋하지 않는다 — 이미 `.gitignore`에 포함되어 있다 (환경별로 PATH·바이너리 존재 여부가 다를 수 있어서다).

모든 프로젝트에서 쓰려면(전역 등록) `claude mcp add`를 쓰거나 `~/.claude.json`의 `mcpServers`에 직접 추가한다.

```bash
claude mcp add gitlab -- gitlab-mcp
claude mcp add dooray -- dooray-mcp
claude mcp add git -- git-mcp
claude mcp add github -- github-mcp
claude mcp add grafana -- grafana-mcp
claude mcp add kafka -- kafka-mcp
claude mcp add ga4 -- ga4-mcp
claude mcp add sonarqube -- sonarqube-mcp
claude mcp add cloudflare -- cloudflare-mcp
claude mcp add aws -- aws-mcp
claude mcp add quality -- quality-mcp
claude mcp add youtube -- youtube-mcp
claude mcp add slack -- slack-mcp
```

**Codex**

Codex CLI는 `~/.codex/config.toml`에 TOML로 MCP 서버를 등록한다 (설정 형식은 Codex 버전에 따라 달라질 수 있으니 최신 문서로 재확인한다).

```toml
[mcp_servers.gitlab]
command = "gitlab-mcp"

[mcp_servers.dooray]
command = "dooray-mcp"

[mcp_servers.git]
command = "git-mcp"

[mcp_servers.github]
command = "github-mcp"

[mcp_servers.grafana]
command = "grafana-mcp"

[mcp_servers.kafka]
command = "kafka-mcp"

[mcp_servers.ga4]
command = "ga4-mcp"

[mcp_servers.sonarqube]
command = "sonarqube-mcp"

[mcp_servers.cloudflare]
command = "cloudflare-mcp"

[mcp_servers.aws]
command = "aws-mcp"

[mcp_servers.quality]
command = "quality-mcp"

[mcp_servers.youtube]
command = "youtube-mcp"

[mcp_servers.slack]
command = "slack-mcp"
```

### 4. 세션 재시작 필요

MCP 서버는 세션 시작 시점에 로드된다. `.mcp.json`을 새로 만들거나 고쳐도 이미 떠 있는 세션에는 반영되지 않는다 — 등록 후 Claude Code/Codex를 새로 시작해야 한다.

### 5. 확인

Claude Code에서는 `/mcp` 명령으로 등록된 서버와 상태를 확인할 수 있다. 정상 연결되면 "GitLab 그룹 목록 보여줘", "PROJ 프로젝트 업무 목록 조회해줘", "~/workspace/frontend 하위 저장소 상태 보여줘", "my-org/my-service 저장소 PR 목록 보여줘", "prod overview 대시보드 조회해줘", "orders 토픽 컨슈머 그룹 lag 보여줘", "#general 채널에 배포 완료 메시지 보내줘" 같은 자연어 요청으로 바로 호출을 테스트할 수 있다. 노출된 전체 툴 목록은 [`services/gitlab-mcp/README.md`](./services/gitlab-mcp/README.md), [`services/dooray-mcp/README.md`](./services/dooray-mcp/README.md), [`services/git-mcp/README.md`](./services/git-mcp/README.md), [`services/github-mcp/README.md`](./services/github-mcp/README.md), [`services/grafana-mcp/README.md`](./services/grafana-mcp/README.md), [`services/kafka-mcp/README.md`](./services/kafka-mcp/README.md), [`services/slack-mcp/README.md`](./services/slack-mcp/README.md)를 참고한다.

## 하이브 설정 표준

설정이 있는 `*-mcp`는 `config schema|get|export|apply|verify`로 원본 CLI 설정 파일을 하이브가 제어·보관한다(MCP 도구로는 노출하지 않는다).

- **환경 변수 `HIVE_CLI_CONFIG`**: `config apply`가 받는 JSON 전체를 이 환경 변수로 주면 파일을 읽지도 쓰지도 않고, 시작할 때 한 번 메모리에서 YAML로 바꿔 원본 CLI에 `<NAME>_CLI_CONFIG_DATA`(aws·cloudflare·dooray·github·gitlab·grafana·kafka·mariadb·slack은 `<NAME>`이 서비스 이름, sonarqube는 `SONAR_CLI_CONFIG_DATA`)로 넘기고 `HIVE_CLI_CONFIG`는 지운다. 이때 `config`는 `schema`만 돌고 `get|export|apply|verify`는 종료 코드 2(`env_config`)로 거절한다. 위 10개의 `config schema`는 `env_config:true`를 낸다(원본 CLI가 `<NAME>_CLI_CONFIG_DATA`를 읽는 버전이어야 한다).

## Agent Skill

tool 수가 많고 다단계 워크플로우가 필요한 stdio MCP 서버는
`skills/<server-name>/SKILL.md`에 Agent Skill을 제공한다.

- `skills/gitlab-mcp`
- `skills/dooray-mcp`
- `skills/git-mcp`
- `skills/github-mcp`
- `skills/grafana-mcp`
- `skills/ga4-mcp`
- `skills/sonarqube-mcp`
- `skills/cloudflare-mcp`
- `skills/aws-mcp`
- `skills/quality-mcp`
- `skills/youtube-mcp`
- `skills/kafka-mcp`
- `skills/slack-mcp`

저장소에 Skill 파일이 있는 것만으로 Host에 자동 설치되지는 않는다.
사용하는 Agent의 개인 Skill 디렉터리에 저장소 원본을 심볼릭 링크하거나
해당 Agent의 설치 방식으로 연결한다. MCP 서버 등록과 Skill 설치는
별개이며 둘 다 필요하다.

poll/webhook 서버는 공통 tool 3개만 제공해 별도 Skill을 두지 않는다.

## 이벤트 수집 서비스 실행 (gitlab-webhook-mcp / dooray-webhook-mcp / github-poll-mcp / gitlab-poll-mcp / dooray-poll-mcp / slack-poll-mcp)

### 1. 설정

각 서비스 디렉터리에서 `config.yaml.example`을 `config.yaml`로 복사해 값을 채운다. 세부 필드는 서비스별 README를 참고한다.

```bash
cp services/gitlab-webhook-mcp/config.yaml.example services/gitlab-webhook-mcp/config.yaml
cp services/dooray-webhook-mcp/config.yaml.example services/dooray-webhook-mcp/config.yaml
cp services/github-poll-mcp/config.yaml.example services/github-poll-mcp/config.yaml
cp services/gitlab-poll-mcp/config.yaml.example services/gitlab-poll-mcp/config.yaml
cp services/dooray-poll-mcp/config.yaml.example services/dooray-poll-mcp/config.yaml
cp services/slack-poll-mcp/config.yaml.example services/slack-poll-mcp/config.yaml
```

`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`/`slack-poll-mcp`는 `config.yaml`의 `targets[].token_env`가 가리키는 환경변수(예: `GITHUB_POLL_TOKEN`)에 각 시스템의 API 토큰을 담아야 한다 — 토큰 값 자체는 `config.yaml`에 평문으로 두지 않는다.

### 2. 실행

```bash
make run   # Procfile 기준 goreman으로 등록된 서비스 모두 로컬 실행
```

개별 실행도 가능하다: `cd services/github-poll-mcp && go run ./cmd`.

### 3. MCP client 연결

이 6개 서비스는 `gitlab-mcp`/`dooray-mcp`처럼 `command`로 spawn하는 stdio 서버가 아니라, `http://<host>:<port>/mcp`에서 Streamable HTTP로 서빙되는 상시 daemon이다. Streamable HTTP transport를 지원하는 MCP client라면 (Claude Code 포함) URL 기반으로 등록해 연결할 수 있다 — 정확한 등록 문법은 사용 중인 MCP 호스트 버전의 최신 문서로 확인한다.

웹훅 두 서비스는 같은 포트에서 웹훅 수신 경로(`webhook_path`)와 `/mcp`를 함께 서빙한다 — GitLab/Dooray 쪽에는 웹훅 경로를, MCP client 쪽에는 `/mcp`를 등록한다.

포트는 겹치지 않게 배정했다: `gitlab-webhook-mcp` `:8082`, `dooray-webhook-mcp` `:8083`, `github-poll-mcp` `:8084`, `gitlab-poll-mcp` `:8085`, `dooray-poll-mcp` `:8086`, `slack-poll-mcp` `:8087`.

## 현재 상태

`pkg/climcp`(공유 어댑터), `services/gitlab-mcp`, `services/dooray-mcp`, `services/git-mcp`, `services/github-mcp`, `services/grafana-mcp`, `services/kafka-mcp`, `services/ga4-mcp`, `services/sonarqube-mcp`, `services/cloudflare-mcp`, `services/aws-mcp`, `services/quality-mcp`, `services/youtube-mcp`, `services/slack-mcp` 구현 완료. `pkg/eventmcp`(공유 이벤트 수집 배관), `services/gitlab-webhook-mcp`, `services/dooray-webhook-mcp`, `services/github-poll-mcp`, `services/gitlab-poll-mcp`, `services/dooray-poll-mcp` 구현 완료(`go build`/`go vet`/`go test` 통과 — 실제 저장소·프로젝트 대상 폴링 동작 검증은 아직 진행 중). `services/slack-poll-mcp`는 실 봇 토큰으로 실제 채널 대상 폴링까지 검증 완료. GitLab CI 빌드 검증 파이프라인에 반영됐고 publish/deploy(Docker/systemd)는 아직 구성하지 않았다.

## 개발

```bash
make build   # 등록된 모든 모듈 빌드
make test    # 등록된 모든 모듈 테스트
make tidy    # go work sync + 모듈별 go mod tidy
make lint    # 등록된 모든 모듈 lint
make run     # Procfile 기준 goreman으로 로컬 다중 서비스 실행
```
