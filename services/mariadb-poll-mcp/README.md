# mariadb-poll-mcp

MariaDB를 주기적으로 폴링해 변경된 행을 이벤트로 수집하고, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 툴로 소비할 수 있게 하는 상시 daemon형 MCP 서버다. 한 인스턴스가 서로 다른 호스트를 가리키는 **여러 폴링 대상(target)을 동시에** 다룰 수 있다.

기존 `gitlab-mcp`/`dooray-mcp`(Claude Code 같은 AI 코딩 호스트를 위해 stdio로 세션마다 spawn되는 무상태 어댑터)와 달리, 이 서비스는 Streamable HTTP로 상시 구동되며 `pkg/eventmcp`의 bbolt 저장소에 이벤트 히스토리를 영속화한다. 설계 배경은 [`../../docs/event-mcp-design.md`](../../docs/event-mcp-design.md) 참고.

## 동작 방식

- 폴링 대상은 이 서비스가 테이블/컬럼 조합으로 쿼리를 만들어주는 방식이 아니라, **운영자가 `config.yaml`의 `targets[].query`에 SELECT 문 자체를 직접 작성하는 템플릿 방식**이다 — JOIN·추가 WHERE 조건·컬럼 선택을 자유롭게 쓸 수 있다.
- 타겟을 로딩할 때마다 `query`를 검증한다(`internal/poll/validate.go`) — **SELECT 문만 허용하는 화이트리스트**다. `INSERT`/`UPDATE`/`DELETE`/`DROP` 등 다른 문장, 세미콜론으로 이어붙인 여러 문장, `?` 플레이스홀더 개수가 4개가 아닌 경우는 전부 에러로 거부된다. (완전한 SQL 파서는 아니고 키워드 기반 휴리스틱이다 — `config.yaml`은 운영자가 다루는 신뢰된 입력이라는 전제이며, 목적은 악의적 입력 방어가 아니라 실수 방지다.)
- `?` 플레이스홀더 4개는 항상 이 순서로 바인딩된다: 타임스탬프 커서, 타임스탬프 커서(동일 값, tie-break 비교용), PK 커서, LIMIT.
- 동일 타임스탬프에 여러 행이 걸리는 경우를 놓치지 않도록 `(timestamp, pk)` 복합 커서를 쓴다. `pk_column`은 숫자형(auto-increment) 컬럼만 지원한다.
- 각 행 전체를 JSON으로 직렬화해 이벤트 payload로 저장한다 — `SELECT *`를 쓰면 테이블 스키마를 미리 알 필요가 없다.

## 여러 타겟, 재시작 없는 반영 — 그리고 MCP tool로 만들지 않은 이유

`config.yaml`의 `targets` 목록에 여러 항목을 등록하면, 각자 다른 MariaDB 호스트를 가리키는 타겟을 동시에 폴링할 수 있다. 각 타겟은 독립된 `*sql.DB` 연결과 스케줄러 goroutine을 가진다(`pkg/eventmcp/scheduler.Manager`).

이 목록은 **재시작 없이** 반영된다 — `reload_interval`마다 `config.yaml`의 변경 여부(mtime)를 확인해서, 바뀌었으면 다시 읽어 타겟을 추가·삭제·변경한다. 문법 오류나 잘못된 값이 있으면 이전 설정을 그대로 유지하고 로그만 남긴다(현재 동작 중인 타겟이 깨지지 않는다).

**타겟 추가/삭제를 MCP tool로 노출하지는 않는다.** DSN(자격증명 포함)을 tool 인자로 받는 구조는 MCP client가 임의 호스트에 임의 SELECT를 실행하게 하는 통로가 되고, SELECT 화이트리스트는 데이터 변조는 막아도 유출은 막지 못한다 — 그래서 신뢰 경계를 지금처럼 "config.yaml 파일에 접근 가능한 운영자"로 유지하고, 재시작 없이 반영되는 hot reload로 "동적"이라는 목표만 달성한다. 자세한 논의는 [`../../docs/event-mcp-design.md`](../../docs/event-mcp-design.md)의 "동적 타겟 관리" 참고.

## 설정

`config.yaml.example`을 `config.yaml`로 복사해 값을 채운다.

```bash
cp config.yaml.example config.yaml
```

| 필드 | 설명 |
|---|---|
| `listen` | Streamable HTTP MCP 엔드포인트 리슨 주소 |
| `db_path` | 이벤트 로그/커서를 저장할 bbolt 파일 경로 |
| `reload_interval` | `config.yaml` 변경 감지 주기 (기본 `"10s"`) |
| `targets[].id` | 타겟 식별자 (고유해야 함, 이벤트 `source` 값으로도 쓰임) |
| `targets[].dsn` | MariaDB DSN (`go-sql-driver/mysql` 형식, `parseTime=true` 권장) |
| `targets[].query` | 폴링 SELECT 문 템플릿 (`?` 4개 필수 — 위 "동작 방식" 참고) |
| `targets[].timestamp_column` / `targets[].pk_column` | `query` 결과에서 커서 갱신에 쓸 컬럼명 |
| `targets[].poll_interval` | 폴링 주기 (`time.ParseDuration` 형식, 기본 `"30s"`) |
| `targets[].event_type` | 저장되는 이벤트의 `type` 값 (기본 `"row_changed"`) |

## 실행

```bash
go run ./cmd
```

루트 `Procfile`에 등록되어 있어 `make run`(goreman)으로 다른 서비스와 함께 띄울 수도 있다.

## 노출 tool

`pkg/eventmcp/server`가 제공하는 공통 tool 3개를 그대로 노출한다. 모든 타겟의 이벤트가 하나의 스토어에 쌓이므로, 여러 타겟을 등록했다면 `event.source` 필드로 어느 타겟에서 온 이벤트인지 구분한다.

| tool | 설명 |
|---|---|
| `list_events` | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | 마지막 폴링 시각·이벤트 ID |
| `wait_for_event` | `since_id`·`timeout_seconds` 지정, 새 이벤트 도착 시까지 블로킹 대기 |

## 현재 구현 한계

- `list_events`는 타겟(=`source`)별 필터를 지원하지 않는다 — 여러 타겟을 등록하면 응답에 전부 섞여 나오고, 클라이언트가 `source` 필드로 걸러야 한다.
- 상주 배포(systemd 등)는 아직 구성하지 않았다 — 로컬 개발은 `go run ./cmd` 또는 `Procfile`+`goreman`으로 띄운다.
