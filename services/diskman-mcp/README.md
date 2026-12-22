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
| `mem_usage` | `mem` | 시스템 메모리와 앱별 메모리 점유(macOS·Linux/WSL2) |
| `mem_kill` | `mem kill` | 프로세스 종료(macOS·Linux/WSL2). **기본으로 막힘** |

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

## 하이브 설정 표준 (`config` 명령)

`diskman-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 diskman의 규칙·stale·제외 설정을 제어·보관하는 표준 접점이며 MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력), `apply`는 표준 입력으로 상태를 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config-dir <디렉터리>`로 diskman 설정 디렉터리를 바꾼다(기본 `$XDG_CONFIG_HOME/diskman`, 없으면 `~/.config/diskman`).

- `config schema`의 `auth`(계정을 잇는 방식): `[]`. 계정이 없다.
- 프로필이 없다(`profiles:false`). `fields`(`config.yaml`)는 프로필 `default` 하나로 나른다: `stale_enabled`·`stale_paths`·`stale_older_than`·`stale_min_size`·`stale_exclude`·`clean_exclude`. 배열 칸은 JSON 문자열 배열 한 줄이다. 빈 문자열은 그 키를 지운다(diskman 기본값이 쓰인다).
- `lists.rules`(`rules.yaml`, `ai_writable:false`): 행 id = 규칙 `id`. 칸은 `name`·`group`·`paths`·`action`·`reason`·`regen`·`command`·`requires`·`app`·`name_glob`·`older_than`·`marker`·`estimate`·`os`·`disabled`. 내장 규칙을 끄려면 같은 id로 `disabled: true`를 보낸다. `id`를 바꾸면 삭제 + 추가다.
- `get`·`export`는 사용자 파일에 있는 것만 낸다(내장 규칙 제외). 비밀 칸은 없다.
- `agent_delete_requires_tty`(choice `true`·`false`, 기본 `true`)는 `config.yaml`의 `agent.delete_requires_tty`다. 뜻이 반대다: `false`일 때 하이브 데몬이 승인한 규칙을 자동으로 지울 수 있다.
- 🔴 `agent.detect_env`(AI 삭제를 막는 마지막 가드)는 스키마에 없고 `apply`가 그대로 둔다.
- `apply`: state에 적은 규칙 목록이 곧 사용자 규칙이다(목록을 안 적으면 건드리지 않고, 프로필을 안 적으면 설정 칸을 건드리지 않는다). 값 키가 없으면 같은 id 행의 기존 값을 유지한다. 바뀌지 않은 행·주석·스키마 밖 키는 그대로 두고, 같으면 쓰지 않는다(`changed:[]`). 쓰기 전에 바뀔 파일을 임시 디렉터리에 만들어 `diskman --agent clean --rules`로 검사하고, 경고가 있으면 아무것도 쓰지 않고 `invalid`를 낸다(diskman은 오류가 있는 `rules.yaml`을 통째로 버린다). diskman을 못 찾으면 쓰지 않는다. `stale_*`는 래퍼가 형식(`<N>d`·`KB|MB|GB|TB`·JSON 배열)만 검사한다.
- 파일이 둘이라 `backup`은 `<설정 디렉터리>/backup-<YYYYMMDDHHMMSS>/` **디렉터리**다(바뀌기 전 파일이 그 안에 있다). 새 파일은 권한 600이다.
- `verify`: 실제 설정으로 `diskman --agent clean --rules`를 돌려 경고가 없으면 `ok:true`(`detail`에 출처별 규칙 수), 아니면 `ok:false`·종료 코드 0. `--profile`은 무시한다.

## 빌드 및 설치

```bash
./build.sh
```

diskman-mcp를 빌드해 `~/.local/bin`에 설치한다.

`diskman`은 공개 Release가 없어서 build.sh가 받아 오지 않는다. [go-diskman](https://github.com/hive-ao/go-diskman)에서 따로 설치한다. `mem kill` 허용 목록이 들어간 버전이어야 한다.
