# docker-mcp

`docker-cli`(`go-platform-cli`의 `cli/docker`)를 MCP(Model Context Protocol) 서버로 감싼다. `docker-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 바꾼다. `docker-cli`는 다시 설치된 `docker`(compose 플러그인 포함)를 부른다.

## 툴 (41개)

| 구분 | 툴 |
|---|---|
| 조회 | `ps` · `images` · `inspect` · `logs` · `stats` · `version` · `info` · `top` · `port` · `diff` · `history` · `network_ls` · `volume_ls` · `compose_ps` · `compose_config` |
| 되돌릴 수 있는 쓰기 | `start` · `stop` · `restart` · `pull` · `build` · `run` · `exec` · `tag` · `cp` · `network_create` · `volume_create` · `compose_up` · `compose_down` |
| 기본으로 막힘 | `rm` · `rmi` · `kill` · `push` · `system_prune` · `image_prune` · `container_prune` · `volume_prune` · `network_prune` · `builder_prune` · `volume_rm` · `network_rm` · `compose_rm` · `compose_down`(`volumes: true`일 때) |

- 툴 하나가 `docker-cli` 하위 명령 하나다. 입력·결과(`data`) 모양은 `docker-cli` README의 「AI 에이전트 모드」 표와 같다.
- compose 툴은 `files`(여러 개)·`project_directory`·`project_name`을 받는다.
- `run`·`exec`의 컨테이너 명령은 `command` 배열(인자 하나가 원소 하나)로 준다. `docker-cli`는 `--` 뒤를 그대로 컨테이너에 넘기므로, 이 서버는 `--agent --json`을 `--` **앞에** 두고 명령을 `--` 뒤에 붙인다(`run alpine --rm --agent --json -- echo hi`). `climcp.Run`은 플래그를 맨 뒤에 붙여 컨테이너 명령에 섞이므로 서비스 안의 작은 실행기(`internal/tools/run.go`)를 쓴다.
- 플래그는 늘 `--이름=값`으로 넘기고, 위치 인자(컨테이너·이미지·이름·경로)가 `-`로 시작하면 CLI를 부르지 않고 툴 오류로 돌려준다 — CLI 플래그로 읽히지 않게.
- `run`(`detach` 없이)·`compose_up`(`detach` 없이)은 컨테이너가 끝날 때까지 기다린다. `logs`는 끝 200줄(`tail`)만, `stats`는 한 번만 잰다.

### 되돌릴 수 없는 툴 — 허용 목록

막힌 툴은 `docker-cli`가 `not_allowed`로 거절하고 그 메시지가 툴 오류로 돌아간다. 여는 것은 사람이 `~/.config/hive-cli/allow.yaml`(`HIVE_CLI_ALLOW_FILE`로 경로만 바꿈)의 `docker-cli` 목록에 명령 경로를 넣는 것뿐이다. 이 서버는 그 파일을 읽거나 우회하지 않고, 에이전트는 그 파일을 고치지 않는다.

```yaml
docker-cli:
  - rm
  - image prune
  - compose down --volumes
```

열린 명령은 `--agent`라 확인 프롬프트 없이 실행된다.

## 설정

| 환경변수 | 뜻 |
|---|---|
| `DOCKER_MCP_CLI_BIN` | `docker-cli` 경로(없으면 PATH에서 찾는다) |
| `DOCKER_CLI_DOCKER_BIN` | `docker` 경로(`docker-cli`가 읽는다, 없으면 PATH의 `docker`) |
| `DOCKER_HOST`·`DOCKER_CONTEXT` 등 | 그대로 `docker`에 넘어간다 |
| `HIVE_CLI_ALLOW_FILE` | 허용 목록 파일 경로(기본 `~/.config/hive-cli/allow.yaml`) |

## 빌드 및 설치

```bash
./build.sh
```

docker-mcp를 `~/.local/bin`에 설치하고, `docker-cli`가 없으면 공개 저장소 `hive-ao/hive-releases`의 `docker-cli/<DOCKER_CLI_VERSION>` Release에서 인증 없이 받는다(`DOCKER_CLI_RELEASE_REPO`로 저장소 변경).

## 테스트

```bash
go test ./...
# 실제 docker-cli로: version·ps, 허용 목록 없이 rm 거절, run의 -- 뒤 명령
DOCKER_MCP_CLI_BIN=~/.local/bin/docker-cli go test -run Integration -v ./internal/tools/
```

통합 테스트는 `DOCKER_MCP_CLI_BIN`이 없으면 건너뛰고, Docker 데몬이 없으면 데몬이 필요한 부분을 건너뛴다.
