# diskman-mcp

`diskman-mcp`는 `diskman`(`hive-ao/go-diskman`, 디스크·메모리 사용량 CLI)을 MCP 서버로 감싼 것이다.

- 설치된 `diskman` 바이너리를 `--agent`로 서브프로세스 실행하고, 그 봉투(`{ok,data,error{code,message,human_command}}`)를 MCP 툴 응답으로 바꾼다.
- 봉투 모양이 hive CLI(`{status,data}`)와 달라서 `climcp.Run` 대신 자체 실행기(`internal/tools/run.go`)를 쓴다.
- diskman 저장소는 콘솔에서 직접 쓰는 도구라 그대로 두었다.

## 툴

| 툴 | diskman 명령 | 하는 일 |
|---|---|---|
| `disk_usage` | `diskman [경로…]` | 크기순 디스크 사용 트리와 볼륨 요약 |
| `clean_list` | `clean`·`--rules`·`--discover` | 지울 후보(크기·이유·재생성 여부), 규칙, 규칙에 없는 큰 위치 |
| `clean_delete` | `clean --yes --only …` | **늘 거부**(`refused`). 사람이 일반 터미널에서 실행할 `human_command`를 돌려준다 |
| `mem_usage` | `mem` | 시스템 메모리와 앱별 메모리 점유(macOS) |
| `mem_kill` | `mem kill` | 프로세스 종료(macOS). **기본으로 막힘** |

- `clean_delete`:
  - diskman은 에이전트 모드에서 지우지 않고, 어떤 설정으로도 이 동작을 열 수 없다.
  - 그래도 툴을 남겨 둔 이유는 AI가 왜 안 되는지 알고 사람에게 명령을 넘기게 하기 위해서다.
- `mem_kill`(`dry_run` 제외):
  - 사람이 `~/.config/hive-cli/allow.yaml`의 `diskman:` 목록에 `mem kill`을 넣었을 때만 실행된다.
  - 목록에 없으면 `not_allowed`와 `human_command`가 돌아온다.
  - 이 서버는 허용 목록 파일을 읽거나 우회하지 않는다.
- 오류는 `code: message` 형태로 돌아온다. `human_command`와 `data`(예: PID별 결과)가 있으면 그 뒤에 붙는다.
- diskman의 `warnings`는 두 번째 텍스트로 붙는다.

## 설정

| 환경변수 | 뜻 |
|---|---|
| `DISKMAN_MCP_CLI_BIN` | `diskman` 경로(없으면 PATH에서 찾는다) |

## 빌드 및 설치

```bash
./build.sh
```

diskman-mcp를 빌드해 `~/.local/bin`에 설치한다.

`diskman`은 공개 Release가 없어서 build.sh가 받아 오지 않는다. [go-diskman](https://github.com/hive-ao/go-diskman)에서 따로 설치한다. `mem kill` 허용 목록이 들어간 버전이어야 한다.
