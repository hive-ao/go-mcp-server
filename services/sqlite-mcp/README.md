# sqlite-mcp

`sqlite-cli`(`go-platform-cli`의 `cli/sqlite`)를 MCP(Model Context Protocol) 서버로 감싼다. `sqlite-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 바꾼다. 로컬 SQLite DB 파일을 다루며 접속 설정·프로필은 없다.

## 툴

| 툴 | 입력 | 하는 일 |
|---|---|---|
| `query` | `db`·`sql`, 선택 `create`·`timeout` | SQL 한 문장. 읽기는 `columns`·`rows`, 쓰기는 `rows_affected`(`RETURNING`이면 반환 행) |
| `tables` | `db`, 선택 `timeout` | 테이블·뷰 이름과 종류(읽기 전용으로 연다) |
| `schema` | `db`, 선택 `table`·`timeout` | 저장된 CREATE 문(테이블·뷰·인덱스·트리거). `table`이면 그 테이블과 딸린 것만 |

- `SELECT`·`VALUES`·`WITH`·`EXPLAIN`·읽기 전용 `PRAGMA`·`INSERT`·`UPDATE`·`CREATE TABLE/INDEX/VIEW`·`ALTER TABLE`은 실행한다. 읽기 문장은 파일을 읽기 전용으로 연다.
- `DELETE`·`DROP`·`REPLACE`(`INSERT OR REPLACE` 등)·`VACUUM`은 **기본으로 막힌다**(`code: "blocked"`). 사람이 `~/.config/hive-cli/allow.yaml`의 `sqlite-cli` 목록에 `query DELETE` 등을 넣었을 때만 열린다 — 이 서버는 그 파일을 읽거나 우회하지 않고 `sqlite-cli`의 판단을 그대로 돌려준다. 에이전트는 이 파일을 고치지 않는다.
- `ATTACH`·`DETACH`·`load_extension`·`CREATE TRIGGER`·`PRAGMA` 값 설정·여러 문장은 늘 막힌다.
- 가드는 DB 파일을 열기 전에 돈다. **없는 DB 파일은 만들지 않는다**(`not_found`) — 새 빈 DB는 `create: true`.

## 설정

| 환경변수 | 뜻 |
|---|---|
| `SQLITE_MCP_CLI_BIN` | `sqlite-cli` 경로(없으면 PATH에서 찾는다) |
| `HIVE_CLI_ALLOW_FILE` | 허용 목록 파일 경로(기본 `~/.config/hive-cli/allow.yaml`, `sqlite-cli`가 읽는다) |

## 빌드 및 설치

```bash
./build.sh
```

sqlite-mcp를 `~/.local/bin`에 설치하고, `sqlite-cli`가 없으면 공개 저장소 `hive-ao/hive-releases`의 `sqlite-cli/<SQLITE_CLI_VERSION>` Release에서 인증 없이 받는다(`SQLITE_CLI_RELEASE_REPO`로 저장소 변경).

## 테스트

```bash
go test ./...
# 실제 sqlite-cli로 통합 테스트(임시 DB 생성·INSERT·SELECT, DELETE 거부)
SQLITE_MCP_CLI_BIN=$HOME/.local/bin/sqlite-cli go test -run Integration -v ./internal/tools/
```
