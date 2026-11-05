# sshman-mcp

`sshman-mcp`는 `sshman`(`hive-ao/go-sshman`, SSH 터널·호스트 관리 TUI)을 MCP 서버로 감싼 것이다.

- 설치된 `sshman` 바이너리를 `--agent --json`으로 서브프로세스 실행하고, 그 결과(`{status,data,meta}`)를 MCP 툴 응답으로 바꾼다. `tunnel add -- <ssh 인자>`는 끝이 자유 형식 인자라서 `--agent --json`을 맨 앞에 둔다(`climcp.Run`처럼 뒤에 붙이면 ssh 인자가 된다).
- sshman 저장소는 콘솔에서 직접 쓰는 도구라 그대로 두었다. 거기에는 에이전트 모드(`--agent`)와 허용 목록 확인만 더했다. 무엇을 실행할지는 sshman이 정하고, 이 서버는 판단하지 않는다.

## 툴

| 툴 | sshman 명령 | 에이전트 모드에서 |
|---|---|---|
| `tunnel_list` | `tunnel list` | 열림 — 터널·명령·실행 여부(소켓 생존으로 판단) |
| `tunnel_start` | `tunnel start <name>` | 열림 — 포트 포워딩(-N) 터널만. 대화형 터널은 늘 거부 |
| `tunnel_stop` | `tunnel stop <name>`·`--all` | 열림 |
| `tunnel_open` | `tunnel open <name>` | 열림 — 실행 중인 터널의 `http://localhost:<포트>`를 브라우저로 |
| `host_list` | `host list` | 열림 — 비밀번호 값은 나오지 않는다 |
| `host_connect` | `host connect <name>` | **늘 거부**(`refused`) — 터미널이 필요한 SSH 세션. `human_command`를 돌려준다 |
| `tunnel_add`·`tunnel_edit`·`tunnel_rm` | `tunnel add|edit|rm` | **기본으로 막힘**(`not_allowed`) |
| `host_add`·`host_edit`·`host_rm` | `host add|edit|rm` | **기본으로 막힘** |
| `config_export_ssh` | `config export-ssh` | **기본으로 막힘** — `~/.ssh/config`를 덮어쓴다 |

- **왜 항목 쓰기를 닫았나**: 터널 항목은 실행할 명령(`command`)과 인자를 담고 `tunnel_start`가 그대로 실행한다. 에이전트가 항목을 쓰면 임의 명령 실행이다. `*_rm`은 저장된 비밀번호도 지운다.
- **여는 법**: 사람이 `~/.config/hive-cli/allow.yaml`의 `sshman:` 목록에 명령 경로를 넣는다. 에이전트는 이 파일을 고치지 않는다. 환경변수·플래그로는 열 수 없다.

  ```yaml
  sshman:
    - tunnel add
    - tunnel rm
  ```
- 막힌 명령은 `code: message` 오류와 사람이 터미널에서 칠 `human_command`를 돌려준다.
- 비밀번호는 이 서버로 받지도 내지도 않는다(`--ask-password` 없음).

## 설정

| 환경변수 | 뜻 |
|---|---|
| `SSHMAN_MCP_CLI_BIN` | `sshman` 경로(없으면 PATH에서 찾는다) |

`sshman`이 읽는 `SSHMAN_CONFIG`·`SSHMAN_SSH_CONFIG`는 MCP 서버 설정의 환경변수로 줄 수 있다.

## 빌드 및 설치

```bash
./build.sh
```

이 기계의 OS·아키텍처로 sshman-mcp를 빌드해 `~/.local/bin`에 설치한다. `sshman`은 공개 Release가 없어서 build.sh가 받아 오지 않는다. [go-sshman](https://github.com/hive-ao/go-sshman)에서 따로 설치한다(`--agent`가 들어간 버전이어야 한다).
