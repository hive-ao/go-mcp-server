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

| 서비스 | 감싸는 CLI | 설명 |
|---|---|---|
| [`services/gitlab-mcp`](./services/gitlab-mcp) | `gitlab-cli` | GitLab MR·코멘트·디스커션 등을 MCP 툴로 노출 |
| [`services/dooray-mcp`](./services/dooray-mcp) | `dooray-cli` | Dooray 프로젝트·업무(post)·위키·메신저·내 정보를 MCP 툴로 노출 |

둘 다 CLI 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json`으로 서브프로세스 실행한다. 설계 배경은 [`docs/mcp-design.md`](./docs/mcp-design.md) 참고.

## mcp.json 등록 및 사용

### 1. 사전 준비

- `gitlab-cli`, `dooray-cli`가 설치되어 있고 각자 설정이 끝나 있어야 한다 (`~/.gitlab-cli/config.yaml`, `~/.config/dooray-cli/config.yaml` 또는 해당 환경변수). 이 MCP 서버들은 자격증명을 다루지 않고 그대로 서브프로세스로 위임한다.
- 바이너리를 PATH에서 못 찾으면 `GITLAB_MCP_CLI_BIN`/`DOORAY_MCP_CLI_BIN` 환경변수로 경로를 직접 지정할 수 있다.

### 2. gitlab-mcp / dooray-mcp 빌드 및 설치

각 서비스의 `build.sh`가 현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin`에 설치한다 (sudo 불필요).

```bash
./services/gitlab-mcp/build.sh
./services/dooray-mcp/build.sh
```

`~/.local/bin`이 PATH에 없다면 셸 설정에 추가한다. `dist/`(서비스별 아키텍처 산출물)는 `.gitignore`에 포함되어 커밋되지 않는다.

### 3. mcp.json 등록

**Claude Code**

이 저장소에서만 쓰려면 저장소 루트에 `.mcp.json`을 둔다 (프로젝트 범위). PATH에 설치했다면 이름만으로 충분하다.

```json
{
  "mcpServers": {
    "gitlab": { "command": "gitlab-mcp" },
    "dooray": { "command": "dooray-mcp" }
  }
}
```

`.mcp.json`은 커밋하지 않는다 — 이미 `.gitignore`에 포함되어 있다 (환경별로 PATH·바이너리 존재 여부가 다를 수 있어서다).

모든 프로젝트에서 쓰려면(전역 등록) `claude mcp add`를 쓰거나 `~/.claude.json`의 `mcpServers`에 직접 추가한다.

```bash
claude mcp add gitlab -- gitlab-mcp
claude mcp add dooray -- dooray-mcp
```

**Codex**

Codex CLI는 `~/.codex/config.toml`에 TOML로 MCP 서버를 등록한다 (설정 형식은 Codex 버전에 따라 달라질 수 있으니 최신 문서로 재확인한다).

```toml
[mcp_servers.gitlab]
command = "gitlab-mcp"

[mcp_servers.dooray]
command = "dooray-mcp"
```

### 4. 세션 재시작 필요

MCP 서버는 세션 시작 시점에 로드된다. `.mcp.json`을 새로 만들거나 고쳐도 이미 떠 있는 세션에는 반영되지 않는다 — 등록 후 Claude Code/Codex를 새로 시작해야 한다.

### 5. 확인

Claude Code에서는 `/mcp` 명령으로 등록된 서버와 상태를 확인할 수 있다. 정상 연결되면 "GitLab 그룹 목록 보여줘", "PROJ 프로젝트 업무 목록 조회해줘" 같은 자연어 요청으로 바로 호출을 테스트할 수 있다. 노출된 전체 툴 목록은 [`services/gitlab-mcp/README.md`](./services/gitlab-mcp/README.md), [`services/dooray-mcp/README.md`](./services/dooray-mcp/README.md)를 참고한다.

## 현재 상태

`pkg/climcp`(공유 어댑터), `services/gitlab-mcp`, `services/dooray-mcp` 구현 완료. 배포(Docker/CI)는 아직 구성하지 않았다.

## 개발

```bash
make build   # 등록된 모든 모듈 빌드
make test    # 등록된 모든 모듈 테스트
make tidy    # go work sync + 모듈별 go mod tidy
make lint    # 등록된 모든 모듈 lint
make run     # Procfile 기준 goreman으로 로컬 다중 서비스 실행
```
