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
| [`services/dooray-mcp`](./services/dooray-mcp) | `dooray-cli` (서브프로세스) | Dooray 프로젝트·업무(post)·위키·메신저·내 정보를 MCP 툴로 노출 |
| [`services/git-mcp`](./services/git-mcp) | `git-cli` (서브프로세스) | 여러 git 저장소의 status/log/diff/pull/fetch/checkout/clone을 MCP 툴로 노출 |
| [`services/github-mcp`](./services/github-mcp) | `github-cli` (서브프로세스) | GitHub 저장소·이슈·PR·라벨·webhook·Actions를 MCP 툴로 노출 |
| [`services/grafana-mcp`](./services/grafana-mcp) | `grafana-cli` (서브프로세스) | Grafana 대시보드·폴더·데이터소스와 Loki 로그 조회를 MCP 툴로 노출 (읽기 전용) |
| [`services/mariadb-poll-mcp`](./services/mariadb-poll-mcp) | MariaDB (폴링, 여러 타겟 동시 지원) | `config.yaml`의 SELECT 쿼리 템플릿으로 변경된 행을 이벤트로 수집해 `list_events`/`wait_for_event`로 노출 |
| [`services/gitlab-webhook-mcp`](./services/gitlab-webhook-mcp) | GitLab 웹훅 (수신) | GitLab 프로젝트 웹훅 이벤트를 수집해 `list_events`/`wait_for_event`로 노출 |
| [`services/dooray-webhook-mcp`](./services/dooray-webhook-mcp) | Dooray 웹훅 (수신) | Dooray 프로젝트 웹훅 이벤트를 수집해 `list_events`/`wait_for_event`로 노출 |
| [`services/github-poll-mcp`](./services/github-poll-mcp) | GitHub (폴링) | 이슈·PR·워크플로우 실행 변경을 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — 웹훅을 받을 수 없는 환경의 대안 |
| [`services/gitlab-poll-mcp`](./services/gitlab-poll-mcp) | GitLab (폴링) | 이슈·MR 변경을 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — `gitlab-webhook-mcp`와 같은 목적, 웹훅 대신 폴링 |
| [`services/dooray-poll-mcp`](./services/dooray-poll-mcp) | Dooray (폴링) | 업무(post) 변경을 폴링으로 수집해 `list_events`/`wait_for_event`로 노출 — `dooray-webhook-mcp`와 같은 목적, 웹훅 대신 폴링 |

앞의 다섯 서비스(`gitlab-mcp`/`dooray-mcp`/`git-mcp`/`github-mcp`/`grafana-mcp`)는 CLI 소스를 재사용하지 않고 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행하는 stdio 기반 무상태 어댑터다 — Claude Code·Codex 같은 AI 코딩 호스트가 세션마다 spawn한다. `git-mcp`는 여러 저장소를 한 번에 다루는 `git-cli`의 특성상 결과가 저장소별 배열로 온다는 점이 다른 넷과 다르다. `grafana-mcp`는 감싸는 CLI(`grafana-cli`)의 내부 SDK가 조회 전용이라 노출 툴 전부가 읽기 전용이고, 다른 넷에 있는 항상-거부 삭제 스텁도 없다. 설계 배경은 [`docs/mcp-design.md`](./docs/mcp-design.md) 참고.

뒤의 여섯 서비스(`mariadb-poll-mcp`/`gitlab-webhook-mcp`/`dooray-webhook-mcp`/`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`)는 성격이 다르다 — 범용 MCP client를 대상으로 하며, 웹훅 수신·폴링이 클라이언트 접속 여부와 무관하게 계속 동작해야 하므로 Streamable HTTP로 상시 구동되는 daemon이다. 이벤트는 `pkg/eventmcp`(bbolt)에 영속화된다. `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`는 MCP 호스트가 서버가 아니라 웹훅을 받을 수 없는 환경을 위한 폴링 대안이다 — GitLab/Dooray는 이미 웹훅 수신형 서비스가 있지만, 웹훅을 받을 수 없는 네트워크 환경(방화벽 등)에서는 폴링만이 유일한 선택지다. 설계 배경은 [`docs/event-mcp-design.md`](./docs/event-mcp-design.md) 참고, 사용법은 아래 "이벤트 수집 서비스 실행" 참고.

## mcp.json 등록 및 사용

### 1. 사전 준비

- `gitlab-cli`, `dooray-cli`, `git-cli`, `github-cli`, `grafana-cli`가 설치되어 있고 각자 설정이 끝나 있어야 한다 (`~/.gitlab-cli/config.yaml`, `~/.config/dooray-cli/config.yaml`, `~/.git-cli/config.yaml`(clone에만 필요), `~/.github-cli/config.yaml`, `~/.grafana-cli/config.yaml` 또는 해당 환경변수). `git-cli`는 `--agent --json` 모드를 지원하는 버전이어야 한다(`go-git-cli`의 `docs/work-20260713-2.md` 이후). 이 MCP 서버들은 자격증명을 다루지 않고 그대로 서브프로세스로 위임한다.
- 바이너리를 PATH에서 못 찾으면 `GITLAB_MCP_CLI_BIN`/`DOORAY_MCP_CLI_BIN`/`GIT_MCP_CLI_BIN`/`GITHUB_MCP_CLI_BIN`/`GRAFANA_MCP_CLI_BIN` 환경변수로 경로를 직접 지정할 수 있다.
- `gitlab-cli`/`dooray-cli`/`git-cli`/`github-cli` 모두 원본 CLI 저장소를 체크아웃하지 않고도 준비할 수 있다 — `GITLAB_PACKAGE_TOKEN` 환경변수(GitLab Personal Access Token, scope: `read_api`)를 설정하면 각 서비스의 `build.sh`(`services/gitlab-mcp`/`dooray-mcp`/`git-mcp`/`github-mcp`)가 GitLab Package Registry에서 바이너리를 받아 함께 설치한다. 자세한 내용은 각 서비스 README 참고. `grafana-cli`는 아직 발행된 git tag가 없어 이 다운로드 옵션이 없다 — `go-grafana-cli` 저장소를 직접 체크아웃해 `./build.sh`로 빌드해야 한다.
  - 발급: GitLab 웹 → 우측 상단 프로필 → User Settings → Access Tokens → scope `read_api`로 생성.
  - CI가 사설 SDK(`go-integrations-sdk`)를 fetch할 때 쓰는 `SDK_DEPLOY_TOKEN`/`SDK_DEPLOY_TOKEN_USERNAME`(Deploy Token)과는 다른 토큰이다 — 이건 로컬에서 Package Registry API를 호출하는 용도다.
  - 매번 `export`하지 않으려면 저장소 루트에 `.env`(`.env.example` 복사)를 두면 각 서비스의 `build.sh`가 자동으로 읽는다. `.env`는 커밋하지 않는다(`.gitignore`). shell에 이미 `export`된 값이 있으면 `.env`보다 우선한다.
  - GitLab 호스트(`GITLAB_API_URL`)와 프로젝트 경로(`GITHUB_CLI_GITLAB_PROJECT` 등, 서비스별)도 환경변수/`.env`로 오버라이드할 수 있다 — 기본값이 이 프로젝트 기준으로 내장돼 있어 평소엔 비워둬도 된다. 자세한 옵션은 `.env.example` 참고.

### 2. gitlab-mcp / dooray-mcp / git-mcp / github-mcp 빌드 및 설치

각 서비스의 `build.sh`가 현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin`에 설치한다 (sudo 불필요).

```bash
./services/gitlab-mcp/build.sh
./services/dooray-mcp/build.sh
./services/git-mcp/build.sh
./services/github-mcp/build.sh
./services/grafana-mcp/build.sh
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
    "grafana": { "command": "grafana-mcp" }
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
```

### 4. 세션 재시작 필요

MCP 서버는 세션 시작 시점에 로드된다. `.mcp.json`을 새로 만들거나 고쳐도 이미 떠 있는 세션에는 반영되지 않는다 — 등록 후 Claude Code/Codex를 새로 시작해야 한다.

### 5. 확인

Claude Code에서는 `/mcp` 명령으로 등록된 서버와 상태를 확인할 수 있다. 정상 연결되면 "GitLab 그룹 목록 보여줘", "PROJ 프로젝트 업무 목록 조회해줘", "~/workspace/frontend 하위 저장소 상태 보여줘", "my-org/my-service 저장소 PR 목록 보여줘", "prod overview 대시보드 조회해줘" 같은 자연어 요청으로 바로 호출을 테스트할 수 있다. 노출된 전체 툴 목록은 [`services/gitlab-mcp/README.md`](./services/gitlab-mcp/README.md), [`services/dooray-mcp/README.md`](./services/dooray-mcp/README.md), [`services/git-mcp/README.md`](./services/git-mcp/README.md), [`services/github-mcp/README.md`](./services/github-mcp/README.md), [`services/grafana-mcp/README.md`](./services/grafana-mcp/README.md)를 참고한다.

## 이벤트 수집 서비스 실행 (mariadb-poll-mcp / gitlab-webhook-mcp / dooray-webhook-mcp / github-poll-mcp / gitlab-poll-mcp / dooray-poll-mcp)

### 1. 설정

각 서비스 디렉터리에서 `config.yaml.example`을 `config.yaml`로 복사해 값을 채운다. 세부 필드는 서비스별 README(예: [`services/mariadb-poll-mcp/README.md`](./services/mariadb-poll-mcp/README.md)) 참고.

```bash
cp services/mariadb-poll-mcp/config.yaml.example services/mariadb-poll-mcp/config.yaml
cp services/gitlab-webhook-mcp/config.yaml.example services/gitlab-webhook-mcp/config.yaml
cp services/dooray-webhook-mcp/config.yaml.example services/dooray-webhook-mcp/config.yaml
cp services/github-poll-mcp/config.yaml.example services/github-poll-mcp/config.yaml
cp services/gitlab-poll-mcp/config.yaml.example services/gitlab-poll-mcp/config.yaml
cp services/dooray-poll-mcp/config.yaml.example services/dooray-poll-mcp/config.yaml
```

`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`는 `config.yaml`의 `targets[].token_env`가 가리키는 환경변수(예: `GITHUB_POLL_TOKEN`)에 각 시스템의 API 토큰을 담아야 한다 — 토큰 값 자체는 `config.yaml`에 평문으로 두지 않는다.

### 2. 실행

```bash
make run   # Procfile 기준 goreman으로 8개 서비스 모두 로컬 실행
```

개별 실행도 가능하다: `cd services/mariadb-poll-mcp && go run ./cmd`.

### 3. MCP client 연결

이 6개 서비스는 `gitlab-mcp`/`dooray-mcp`처럼 `command`로 spawn하는 stdio 서버가 아니라, `http://<host>:<port>/mcp`에서 Streamable HTTP로 서빙되는 상시 daemon이다. Streamable HTTP transport를 지원하는 MCP client라면 (Claude Code 포함) URL 기반으로 등록해 연결할 수 있다 — 정확한 등록 문법은 사용 중인 MCP 호스트 버전의 최신 문서로 확인한다.

웹훅 두 서비스는 같은 포트에서 웹훅 수신 경로(`webhook_path`)와 `/mcp`를 함께 서빙한다 — GitLab/Dooray 쪽에는 웹훅 경로를, MCP client 쪽에는 `/mcp`를 등록한다.

포트는 겹치지 않게 배정했다: `mariadb-poll-mcp` `:8081`, `gitlab-webhook-mcp` `:8082`, `dooray-webhook-mcp` `:8083`, `github-poll-mcp` `:8084`, `gitlab-poll-mcp` `:8085`, `dooray-poll-mcp` `:8086`.

## 현재 상태

`pkg/climcp`(공유 어댑터), `services/gitlab-mcp`, `services/dooray-mcp`, `services/git-mcp`, `services/github-mcp`, `services/grafana-mcp` 구현 완료. `pkg/eventmcp`(공유 이벤트 수집 배관), `services/mariadb-poll-mcp`, `services/gitlab-webhook-mcp`, `services/dooray-webhook-mcp`, `services/github-poll-mcp`, `services/gitlab-poll-mcp`, `services/dooray-poll-mcp` 구현 완료(`go build`/`go vet`/`go test` 통과 — 실제 저장소·프로젝트 대상 폴링 동작 검증은 아직 진행 중). GitLab CI 빌드 검증 파이프라인(`.gitlab-ci.yml`)에 새 3개 서비스 반영 완료 — publish/deploy(Docker/systemd)는 아직 구성하지 않았다.

## 개발

```bash
make build   # 등록된 모든 모듈 빌드
make test    # 등록된 모든 모듈 테스트
make tidy    # go work sync + 모듈별 go mod tidy
make lint    # 등록된 모든 모듈 lint
make run     # Procfile 기준 goreman으로 로컬 다중 서비스 실행
```
