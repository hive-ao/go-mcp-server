# mariadb-mcp

`mariadb-cli`(`go-platform-cli`의 `cli/mariadb`)를 MCP(Model Context Protocol) 서버로 감싼다. `mariadb-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 바꾼다.

## 툴

| 툴 | 하는 일 |
|---|---|
| `query` | SQL 한 문장. 읽기는 `columns`·`rows`, 쓰기는 `rows_affected` |

- `SELECT`·`SHOW`·`DESC`·`EXPLAIN`·`WITH … SELECT`·`VALUES`·`HELP`·`INSERT`·`UPDATE`는 실행한다.
- `DELETE`·`DROP`·`TRUNCATE`는 **기본으로 막힌다**(`code: "blocked"`). 사람이 `~/.config/hive-cli/allow.yaml`의 `mariadb-cli` 목록에 `query DELETE` 등을 넣었을 때만 열린다 — 이 서버는 그 파일을 읽거나 우회하지 않고 `mariadb-cli`의 판단을 그대로 돌려준다.
- 여러 문장, `EXECUTE`·`PREPARE`·`CALL`·`OUTFILE`·`DUMPFILE`은 늘 막힌다.
- 가드는 DB에 접속하기 전에 돈다.

## 설정

접속 값은 MCP 서버 설정의 환경변수로 준다(툴 입력으로 덮을 수 있다). **비밀번호는 환경변수로만** — 툴 입력에 없다.

| 환경변수 | 뜻 |
|---|---|
| `MARIADB_HOST` | 호스트(필수) |
| `MARIADB_PORT` | 포트(기본 3306) |
| `MARIADB_USER` | 사용자(필수) |
| `MARIADB_PASSWORD` | 비밀번호 |
| `MARIADB_DATABASE` | 데이터베이스(선택) |
| `MARIADB_MCP_CLI_BIN` | `mariadb-cli` 경로(없으면 PATH에서 찾는다) |

## 빌드 및 설치

```bash
./build.sh
```

mariadb-mcp를 `~/.local/bin`에 설치하고, `mariadb-cli`가 없으면 공개 저장소 `hive-ao/hive-releases`의 `mariadb-cli/<MARIADB_CLI_VERSION>` Release에서 인증 없이 받는다(`MARIADB_CLI_RELEASE_REPO`로 저장소 변경).

## 하이브 설정 표준 (`config` 명령)

`mariadb-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `mariadb-cli`의 설정 파일(`~/.mariadb-cli/config.yaml`)을 제어·보관하는 표준 접점이며 MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력), 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` 「계정·비밀번호」 — `user`·`password`.
- 칸: `host`(필수)·`port`(정수, 기본 3306)·`user`(필수)·`password`(secret)·`database`·`timeout`(초, 정수).
- 프로필 `default`는 `default` 섹션이고 나머지는 `profiles.<이름>`이다. 기본 프로필은 언제나 `default`다.
- `config verify [--profile <이름>]`만 `mariadb-cli query --sql "SELECT 1"`을 실행한다(실패는 `ok:false`, 종료 코드 0). 나머지는 `mariadb-cli` 없이 동작한다.
- `apply`의 규칙(프로필 집합이 곧 설정·키 생략은 유지·빈 문자열은 삭제·스키마 밖 키/주석 보존·멱등·백업·새 파일 600)은 `sonarqube-mcp`와 같다.
