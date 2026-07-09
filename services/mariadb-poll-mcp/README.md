# mariadb-poll-mcp

MariaDB 테이블을 주기적으로 폴링해 변경된 행을 이벤트로 수집하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다.

기존 `gitlab-mcp`/`dooray-mcp`(Claude Code 같은 AI 코딩 호스트를 위해 stdio로 세션마다 spawn되는 무상태 어댑터)와 달리, 이 서비스는 Streamable HTTP로 상시 구동되며 `pkg/eventmcp`의 bbolt 저장소에 이벤트 히스토리를 영속화한다. 설계 배경은 [`../../docs/event-mcp-design.md`](../../docs/event-mcp-design.md) 참고.

## 동작 방식

- `timestamp_column`(예: `updated_at`) 기준으로 마지막 폴링 이후 변경된 행을 조회한다.
- 동일 타임스탬프에 여러 행이 걸리는 경우를 놓치지 않도록 `(timestamp, pk)` 복합 커서를 쓴다. `pk_column`은 숫자형(auto-increment) 컬럼만 지원한다.
- 각 행 전체를 JSON으로 직렬화해 이벤트 payload로 저장한다 — 테이블 스키마를 미리 알 필요가 없다.

## 설정

`config.yaml.example`을 `config.yaml`로 복사해 값을 채운다.

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | Streamable HTTP MCP 엔드포인트 리슨 주소 |
| `db_path` | 이벤트 로그/커서를 저장할 bbolt 파일 경로 |
| `dsn` | MariaDB DSN (`go-sql-driver/mysql` 형식, `parseTime=true` 권장) |
| `table` / `timestamp_column` / `pk_column` | 폴링 대상 테이블과 컬럼 |
| `poll_interval` | 폴링 주기 (`time.ParseDuration` 형식, 예: `"30s"`) |
| `source` / `event_type` | 저장되는 이벤트의 `source`/`type` 값 |

## 실행

```bash
go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 그대로 노출한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 폴링 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- 한 서비스 인스턴스는 테이블 하나만 폴링한다. 여러 테이블이 필요하면 설정을 달리한 인스턴스를 여러 개 띄운다.
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
