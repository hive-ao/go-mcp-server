# sysman-mcp

`sysman-mcp`는 `sysman`(`hive-ao/go-sysman`, systemd 서비스 모니터링 TUI)을 MCP 서버로 감싼 것이다.

- 설치된 `sysman` 바이너리를 `--agent --json`으로 서브프로세스 실행하고, 그 결과(`{status,data,meta}`)를 MCP 툴 응답으로 바꾼다.
- sysman 저장소는 콘솔에서 직접 쓰는 도구라 그대로 두었다. 거기에는 에이전트용 명령(`status`·`logs`·`start`/`stop`/`restart`)만 더했다.

## 툴

| 툴 | sysman 명령 | 하는 일 |
|---|---|---|
| `service_status` | `status [service…]` | 상태·PID·가동 시간·메모리·CPU·재시작 횟수를 낸다. 서비스를 주지 않으면 TUI와 같은 목록을 쓴다. 실행 명령줄은 `cmdline: true`일 때만 낸다(비밀 값이 있을 수 있다) |
| `service_logs` | `logs <service> [-n N] [--all]` | 최근 저널을 낸다. 경고 이상이 있으면 그 줄만 낸다 |
| `service_start`·`service_stop`·`service_restart` | `start`·`stop`·`restart <service…>` | 서비스마다 `sudo -n systemctl <동작>`을 실행한다 |

- 제어는 되돌릴 수 있어서 허용 목록 없이 열려 있다(사람 결정 2026-11-05 "조회·제어 모두 열기").
- 호스트에 없는 서비스가 하나라도 있으면 아무것도 하지 않는다(`not_found`).
- `sudo`가 암호를 요구하면 기다리지 않고 `permission`으로 끝난다. 이때는 사람이 직접 실행하거나 sudoers에 NOPASSWD를 등록한다(go-sysman README 「서비스 제어」).
- 일부만 실패하면 `partial`로 끝난다. 서비스별 결과는 `data.results`에 있다.

## 설정

| 환경변수 | 뜻 |
|---|---|
| `SYSMAN_MCP_CLI_BIN` | `sysman` 경로(없으면 PATH에서 찾는다) |

systemd가 있는 Linux 서버에서, sysman과 같은 호스트에서 돌린다.

## 빌드 및 설치

```bash
./build.sh
```

이 기계의 OS·아키텍처로 sysman-mcp를 빌드해 `~/.local/bin`에 설치한다.

`sysman`은 공개 Release가 없어서 build.sh가 받아 오지 않는다. [go-sysman](https://github.com/hive-ao/go-sysman)에서 따로 설치한다. 에이전트용 명령이 들어간 버전이어야 한다.
