# git-mcp

`git-cli`(`go-platform-cli`의 `cli/git`)를 MCP(Model Context Protocol) 서버로 감싼다. `git-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

## 사전 준비

`git-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식)
- `GIT_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`git-cli`는 `--agent --json` 모드를 지원하는 버전이어야 한다(`go-platform-cli`의 `cli/git/docs/work-20260713-2.md` 이후). 이 서버는 자격증명을 다루지 않는다 — git 자체 인증(SSH key, credential helper 등)을 그대로 사용한다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/git-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

`git-cli`가 아직 설치되어 있지 않으면 소스(`go-platform-cli`의 `cli/git`) 체크아웃 없이 공개 저장소 `hive-ao/hive-releases`의 GitHub Release에서 `GIT_CLI_VERSION` 파일에 고정된 버전의 바이너리를 인증 없이 받아 `~/.local/bin/git-cli`에 함께 설치한다. 받을 저장소는 `GIT_CLI_RELEASE_REPO` 환경변수로 바꿀 수 있다(기본값 `hive-ao/hive-releases`). `git-cli`가 이미 설치되어 있으면 버전과 무관하게 건너뛴다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "git": {
      "command": "/absolute/path/to/git-mcp"
    }
  }
}
```

PATH에 설치했다면 `"command": "git-mcp"`만으로 충분하다. 등록 절차·전역 등록·세션 재시작·동작 확인까지 전체 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

### 읽기

`repo_status`, `repo_log`, `repo_diff`, `repo_branch_list`, `repo_remote_list`

### 쓰기 (되돌리기 쉬움/안전)

`repo_fetch`, `repo_pull`, `repo_checkout`(기존 브랜치 전환만, 신규 생성 불가), `repo_clone`(`git-cli`의 `config.yaml` 기반 일괄 clone)

### 항상 거부

`repo_reset_hard`, `repo_clean_force`, `repo_push_force`, `repo_push_delete` — `CLAUDE.md` 정책상 되돌릴 수 없는 파괴적 작업은 절대 실제로 수행하지 않는다. 호출하면 `git-cli`를 전혀 건드리지 않고 "사람이 직접 해야 한다"는 메시지만 돌아온다(`internal/tools/delete.go`). `git-cli` 자체도 보호 브랜치(`main`/`master`/`develop`)에서는 이 명령들을 차단하지만, MCP 쪽은 브랜치와 무관하게 항상 거부한다 — 여러 저장소에 한 번에 실행되는 도구 특성상 AI가 판단을 잘못하면 파급력이 크기 때문이다.

### 공통 입력

`repo_status`/`repo_log`/`repo_diff`/`repo_branch_list`/`repo_remote_list`/`repo_fetch`/`repo_pull`/`repo_checkout`는 모두 `base_dir`(git-cli의 `--baseDir`와 동일 — 절대/상대/glob 경로)을 받는다. 결과는 저장소별 배열이며, 개별 `success`/`blocked` 필드로 각 저장소의 결과를 판단해야 한다 — 하나의 호출이 성공과 실패를 동시에 포함할 수 있다(자세한 이유는 `go-platform-cli`의 `cli/git/docs/design.md` "AI 에이전트 모드" 참고).

전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고. 새 `git-cli` 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.
