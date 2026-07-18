# 이벤트 수집 MCP 서버 설계

## 목적

웹훅 수신(GitLab, Dooray)과 폴링(MariaDB, GitHub, GitLab, Dooray)으로 외부 시스템의 상태 변화를 수집해, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 같은 tool로 소비할 수 있게 한다.

기존 `gitlab-mcp`/`dooray-mcp`(`docs/mcp-design.md`)와는 대상 클라이언트와 운영 모델이 다르다 — 그쪽은 Claude Code·Codex 같은 AI 코딩 호스트를 위해 stdio로 세션마다 spawn되는 무상태 CLI 어댑터이고, 이번 대상은 범용 MCP client이며 웹훅 수신·폴링이 클라이언트 접속 여부와 무관하게 계속 동작해야 하는 상시 daemon이다.

**구현 완료.** `pkg/eventmcp`, `services/mariadb-poll-mcp`, `services/gitlab-webhook-mcp`, `services/dooray-webhook-mcp` 모두 이 설계대로 구현했다 (`make build`/`make test` 통과). 2026-07-19 `services/github-poll-mcp`/`services/gitlab-poll-mcp`/`services/dooray-poll-mcp` 3개를 추가했다 — MCP 호스트가 서버가 아니라 웹훅을 받을 수 없는 환경을 위한 폴링 대안이다(GitLab/Dooray는 웹훅 수신형이 이미 있지만, 웹훅 자체를 받을 수 없는 네트워크에서는 폴링만 가능). 이 3개 서비스의 세부 설계·결정 근거는 별도 설계 문서 대신 각 서비스의 작업 계획([`work-github-poll-mcp-20260719.md`](./work-github-poll-mcp-20260719.md), [`work-gitlab-poll-mcp-20260719.md`](./work-gitlab-poll-mcp-20260719.md), [`work-dooray-poll-mcp-20260719.md`](./work-dooray-poll-mcp-20260719.md))와 서비스별 README에 남겼다(사용자 확인, 2026-07-19) — 아래 내용은 그중 이 문서의 기존 구조(서비스 목록·데이터 흐름·의존 관계)에 반영할 필요가 있는 것만 반영한다.

아래 내용은 설계 결정과 그 근거이며, 실제 코드가 최종 근거다.

## 운영 환경·제약

- **상시 프로세스여야 한다.** 웹훅은 클라이언트 접속 여부와 무관하게 도착하고, 폴링도 계속 돌아야 한다. `climcp` 패턴의 stdio 세션당 spawn 방식은 맞지 않는다 → MCP 공식 SDK의 Streamable HTTP transport로 서비스한다.
- **영속화가 필요하다.** daemon 재시작 후에도 이벤트 히스토리와 폴링 커서(마지막으로 본 지점)가 남아야 한다 → 외부 인프라 의존 없는 임베디드 스토어(`bbolt`).
- **로컬 개발 단계(MVP)다.** 실제 서버 상주 배포(systemd 등)는 이번 범위 밖이다. `Procfile`+`goreman`으로 로컬에서만 띄운다.
- **GitLab/Dooray 도메인 로직은 이 저장소 밖에 있다.** 별도 저장소 `go-integrations-sdk`(사설 GitLab `gitlab.frefins.link`)의 `pkg/gitlab`, `pkg/dooray`에 API 클라이언트와 웹훅 페이로드 파싱이 있고, 여기서는 그걸 참조만 한다.

## 핵심 결정: 서비스 경계는 "외부 시스템 단위"

| 대안 | 내용 | 채택 여부 |
|---|---|---|
| A. MCP 서버 하나가 스케줄러+폴링+웹훅 전부 처리 | 모든 수집 로직을 단일 서비스에 몰아넣기 | 기각 — 서로 무관한 외부 시스템(MariaDB/GitLab/Dooray)을 하나의 tool 표면에 묶으면 클라이언트가 관심 없는 이벤트까지 다뤄야 함 |
| B. 수집 메커니즘(폴링/웹훅) 단위로 서비스 분리 | poll 전용 서비스 하나 + webhook 전용 서비스 하나로 통합 | 기각 — 같은 외부 시스템이 웹훅과 폴링(백필)을 동시에 쓰는 경우 상태가 두 서비스로 쪼개짐 |
| **C. 외부 시스템 단위로 서비스 분리, 공통 배관만 공유** | `mariadb-poll-mcp` / `gitlab-webhook-mcp` / `dooray-webhook-mcp` / `github-poll-mcp` / `gitlab-poll-mcp` / `dooray-poll-mcp` 6개 서비스, `pkg/eventmcp` 공유 | **채택** |

같은 외부 시스템(GitLab, Dooray)에 웹훅형과 폴링형이 공존하는 것도 이 표의 예상 범위 안이다 — "B안 기각" 사유가 바로 이 시나리오였다.

## 기존 서비스와의 차이

| | `gitlab-mcp` / `dooray-mcp` | 신규 6서비스 (daemon형) |
|---|---|---|
| 대상 클라이언트 | Claude Code·Codex 같은 AI 코딩 호스트 | 범용 MCP client |
| Transport | stdio, 세션당 spawn | Streamable HTTP, 상시 daemon |
| 상태 | 무상태 (CLI 서브프로세스 결과 그대로 전달) | 상태 보유 (bbolt 이벤트 로그 + 커서) |
| 도메인 로직 출처 | PATH에 설치된 CLI 바이너리 (`gitlab-cli`/`dooray-cli`) | `gitlab-webhook-mcp`는 헤더 읽기에 `xanzy/go-gitlab`, 페이로드 파싱에 `go-integrations-sdk/pkg/gitlab`(`ParseHook`) 의존, `dooray-webhook-mcp`는 `go-integrations-sdk/pkg/dooray` 의존, `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`는 각각 `go-integrations-sdk`의 동명 패키지 의존 (아래 "go-integrations-sdk 의존" 참고) |
| 배포 | 로컬 바이너리 설치 (`build.sh` → `~/.local/bin`) | 로컬 daemon 실행 (MVP), 상주 배포는 이후 별도 검토 |

## 구조

```
go-mcp-server/
├── pkg/
│   └── eventmcp/                        공유 이벤트 수집 배관
│       ├── go.mod
│       ├── store/                        bbolt 이벤트 로그 + 커서
│       ├── scheduler/                     PollFunc 기반 주기 트리거 +
│       │                                   Manager(여러 타겟을 동적으로 시작·중지·교체)
│       ├── webhookhttp/                   웹훅 HTTP 리시버 헬퍼
│       └── server/                        Streamable HTTP MCP 서버 부트스트랩
│                                           + 공통 tool(list_events/get_status/wait_for_event)
│
└── services/
    ├── mariadb-poll-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go                    config.yaml 로딩 + hot reload 감시 루프
    │   └── internal/
    │       ├── config/                    config.yaml 파싱 (targets 목록), 검증
    │       ├── targets/                   config.Target → scheduler.Target 변환 (DB 오픈 + poll.New)
    │       └── poll/                      MariaDB 조회 PollFunc 구현 (쿼리 템플릿 검증 포함)
    │
    ├── gitlab-webhook-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go
    │   └── internal/webhook/              헤더 읽기는 xanzy/go-gitlab 직접 사용, 페이로드 파싱은 go-integrations-sdk/pkg/gitlab(ParseHook) 경유
    │
    ├── dooray-webhook-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go
    │   └── internal/webhook/              go-integrations-sdk/pkg/dooray 사용, 페이로드 정규화
    │
    ├── github-poll-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go                    config.yaml 로딩 + hot reload 감시 루프 (mariadb-poll-mcp와 동일 패턴)
    │   └── internal/
    │       ├── config/                    config.yaml 파싱 (targets[].resource: issues/pull_requests/workflow_runs), 검증
    │       ├── targets/                   config.Target → scheduler.Target 변환 (go-integrations-sdk/pkg/github.NewClient + 리소스별 poll.New*)
    │       └── poll/                      리소스 타입별 PollFunc (issues.go/pull_requests.go/workflow_runs.go) — go-integrations-sdk/pkg/github 경유
    │
    ├── gitlab-poll-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go
    │   └── internal/
    │       ├── config/                    targets[].resource: issues/merge_requests
    │       ├── targets/                   go-integrations-sdk/pkg/gitlab.NewClient + 리소스별 poll.New*
    │       └── poll/                      issues.go/merge_requests.go — go-integrations-sdk/pkg/gitlab 경유
    │
    └── dooray-poll-mcp/
        ├── go.mod
        ├── cmd/main.go
        └── internal/
            ├── config/                    targets[]는 프로젝트 하나 = 타겟 하나 (리소스 구분 없음)
            ├── targets/                   go-integrations-sdk/pkg/dooray.New + poll.NewTasksPoll
            └── poll/                      tasks.go — go-integrations-sdk/pkg/dooray(Client.FetchTasks) 경유
```

모듈 등록·`require`+`replace`·`go.work` 등록 규칙은 `~/.claude/guidelines/go-monorepo.md`를 그대로 따른다.

### 모듈 경로

- `github.com/syakuis/pkg/eventmcp`
- `github.com/syakuis/mariadb-poll-mcp`
- `github.com/syakuis/gitlab-webhook-mcp`
- `github.com/syakuis/dooray-webhook-mcp`
- `github.com/syakuis/github-poll-mcp`
- `github.com/syakuis/gitlab-poll-mcp`
- `github.com/syakuis/dooray-poll-mcp`

## 데이터 흐름

### 웹훅 수신 (GitLab 예시, Dooray도 동일 구조)

```mermaid
sequenceDiagram
    participant GitLab as "GitLab"
    participant Svc as "gitlab-webhook-mcp"
    participant SDK as "go-integrations-sdk<br>pkg/gitlab"
    participant Store as "bbolt store"
    participant Client as "MCP Client"

    GitLab->>Svc: "POST /webhook (X-Gitlab-Token)"
    Svc->>Svc: "토큰 검증 (xanzy/go-gitlab HookEventToken)"
    Svc->>SDK: "ParseHook(eventType, payload)"
    SDK-->>Svc: "typed event (PushEvent 등, xanzy 타입 그대로)"
    Svc->>Store: "append event (원본 payload 그대로)"
    Store-->>Svc: "notify (내부 채널)"
    Client->>Svc: "wait_for_event / list_events"
    Svc-->>Client: "이벤트 반환"
```

### 폴링 (MariaDB)

```mermaid
sequenceDiagram
    participant Scheduler as "scheduler"
    participant Poll as "mariadb-poll-mcp<br>PollFunc"
    participant DB as "MariaDB"
    participant Store as "bbolt store"
    participant Client as "MCP Client"

    loop "interval"
        Scheduler->>Poll: "tick"
        Poll->>DB: "SELECT ... WHERE updated_at > cursor"
        DB-->>Poll: "변경된 행"
        Poll->>Store: "append event + set cursor"
        Store-->>Client: "notify (내부 채널)"
    end
    Client->>Poll: "wait_for_event / list_events"
```

### 폴링 (GitHub/GitLab/Dooray API — 2026-07-19 추가)

MariaDB 폴링과 같은 골격(스케줄러 tick → PollFunc → store append → notify)이고, `DB.QueryContext` 자리가 `go-integrations-sdk` API 호출로 바뀔 뿐이다.

```mermaid
sequenceDiagram
    participant Scheduler as "scheduler"
    participant Poll as "github/gitlab/dooray-poll-mcp<br>PollFunc"
    participant SDK as "go-integrations-sdk<br>pkg/github or pkg/gitlab or pkg/dooray"
    participant API as "GitHub / GitLab / Dooray API"
    participant Store as "bbolt store"
    participant Client as "MCP Client"

    loop "interval"
        Scheduler->>Poll: "tick"
        Poll->>SDK: "List*(..., 커서 이후 필터)"
        SDK->>API: "HTTP 요청"
        API-->>SDK: "변경된 항목"
        SDK-->>Poll: "typed 결과 (Issue/MergeRequest/Task 등)"
        Poll->>Store: "append event + set cursor"
        Store-->>Client: "notify (내부 채널)"
    end
    Client->>Poll: "wait_for_event / list_events"
```

```mermaid
graph TD
    A["services/mariadb-poll-mcp"] --> D["pkg/eventmcp"]
    B["services/gitlab-webhook-mcp"] --> D
    C["services/dooray-webhook-mcp"] --> D
    I["services/github-poll-mcp"] --> D
    J["services/gitlab-poll-mcp"] --> D
    K["services/dooray-poll-mcp"] --> D
    B -->|"import (헤더 읽기)"| E["xanzy/go-gitlab"]
    B -->|"import (페이로드 파싱)"| H["go-integrations-sdk<br>pkg/gitlab"]
    C -->|"import"| F["go-integrations-sdk<br>pkg/dooray"]
    A -->|"database/sql"| G["MariaDB"]
    I -->|"import"| L["go-integrations-sdk<br>pkg/github"]
    J -->|"import"| H
    K -->|"import"| F
    L -->|"HTTPS"| M["GitHub API"]
    H -->|"HTTPS"| N["GitLab API"]
    F -->|"HTTPS"| O["Dooray API"]
```

## pkg/eventmcp 구현

실제 패키지 4개(`store`/`notify`/`scheduler`/`webhookhttp`/`server` — `notify`는 설계 당시 `store`에 포함할지 고민했으나 독립 패키지로 분리했다)의 핵심 시그니처는 다음과 같다.

```go
// store
type Event struct {
    ID         int64
    Source     string          // "gitlab" / "dooray" / "mariadb"
    Type       string          // "Push Hook" / "postCreated" / "row_changed" 등
    Payload    json.RawMessage
    OccurredAt time.Time
    ReceivedAt time.Time
}

type Cursor struct {
    Source string
    Key    string
    Value  string             // MariaDB는 "<RFC3339Nano 타임스탬프>|<pk>" 복합값
}

// Store persists events and polling cursors in bbolt: events are keyed by
// an auto-incrementing big-endian uint64 ID in the "events" bucket for
// ordered range scans; cursors live in a separate "cursors" bucket keyed by
// "<source>\x00<key>".
type Store interface {
    Append(ctx context.Context, e Event) (Event, error)
    List(ctx context.Context, since int64, limit int) ([]Event, error)
    GetCursor(ctx context.Context, source, key string) (cursor Cursor, found bool, err error)
    SetCursor(ctx context.Context, c Cursor) error
    Close() error
}

// notify
// Notifier is an in-process fan-out broadcaster; Subscribe/Broadcast wake
// blocked wait_for_event calls without SSE or an external queue.
type Notifier struct{ /* ... */ }
func New() *Notifier
func (n *Notifier) Subscribe() (ch <-chan struct{}, cancel func())
func (n *Notifier) Broadcast()

// scheduler
// PollFunc fetches new events since cursor and returns the next cursor.
type PollFunc func(ctx context.Context, cursor store.Cursor) (events []store.Event, next store.Cursor, err error)

// Run triggers poll immediately, then on a fixed interval, persisting
// results via st and broadcasting on n whenever events were appended.
func Run(ctx context.Context, interval time.Duration, source, cursorKey string, poll PollFunc, st store.Store, n *notify.Notifier, logger *log.Logger) error

// Target is one poll job for Manager: an ID (used as event source and
// cursor key), interval, an opaque Fingerprint the caller computes from
// whatever it considers this target's "content" (e.g. DSN+query+interval),
// and an optional Closer (e.g. a *sql.DB) that Manager closes when this
// target is stopped, superseded, or never started because it was
// redundant (see Reconcile).
type Target struct {
    ID          string
    Interval    time.Duration
    Fingerprint string
    Poll        PollFunc
    Closer      io.Closer
}

// Manager runs a dynamic set of Targets concurrently and reconciles that
// set against a caller-supplied list on demand (e.g. after re-reading a
// config file) — starting new/changed targets, stopping removed ones, and
// leaving unchanged targets running untouched. It knows nothing about what
// a "target" represents.
type Manager struct{ /* ... */ }
func NewManager(parentCtx context.Context, st store.Store, n *notify.Notifier, logger *log.Logger) *Manager
func (m *Manager) Reconcile(targets []Target)
func (m *Manager) IDs() []string
func (m *Manager) StopAll()

// webhookhttp
type VerifyFunc func(r *http.Request) error
type ParseFunc func(r *http.Request, body []byte) (store.Event, error)

// Handler verifies and parses an incoming webhook request, appends the
// resulting event to st, and broadcasts on n.
func Handler(st store.Store, n *notify.Notifier, verify VerifyFunc, parse ParseFunc) http.HandlerFunc

// server
// New wires list_events/get_status/wait_for_event against st and n.
// Callers serve it via mcp.NewStreamableHTTPHandler for a persistent daemon.
func New(name, version string, st store.Store, n *notify.Notifier) *mcp.Server
```

`scheduler.PollFunc`는 MariaDB에 종속되지 않는다 — 조회 쿼리·커서 형식은 `services/mariadb-poll-mcp/internal/poll`에만 있고, `pkg/eventmcp`는 인터페이스만 안다. 향후 다른 폴링 대상이 추가되면 새 서비스가 `pkg/eventmcp`를 그대로 재사용하고 자신의 `PollFunc` 구현체만 작성하면 된다 (공유 패키지 수정 불필요).

`scheduler.Manager`도 마찬가지로 도메인 무관이다 — "타겟 여러 개를 동적으로 시작·중지·교체"하는 로직 자체는 MariaDB 전용 기능이 아니라 어느 폴링 서비스든 필요할 수 있는 범용 기능이라, `mariadb-poll-mcp` 안이 아니라 여기 둔다(아래 "비자명한 설계 결정" 참고).

`wait_for_event`는 별도 SSE·메시지 큐 없이 프로세스 내부 채널(`Notifier`, fan-out broadcaster)로 구현한다 — 웹훅 리시버/스케줄러와 MCP 툴 핸들러가 같은 프로세스 안에 있으므로 그것으로 충분하다.

## 노출 tool (6서비스 공통)

| tool | 형태 | 설명 |
|---|---|---|
| `list_events` | pull | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | pull | 마지막 수신/폴링 시각, 최근 이벤트 수 등 헬스 정보 |
| `wait_for_event` | blocking | `timeout`·`since_id` 지정, 새 이벤트 도착 시 즉시 반환·타임아웃 시 빈 응답 |

서비스별 고유 tool(예: MariaDB 테이블 스냅샷 조회 등)이 필요해지면 이 표에 추가한다.

## MariaDB 폴링 세부

- **쿼리는 운영자가 `query` 설정 필드에 SELECT 문 자체를 템플릿으로 작성한다** — 이 서비스가 테이블/컬럼 조합으로 쿼리를 만들어주지 않는다. JOIN·추가 WHERE 조건·컬럼 선택을 자유롭게 쓸 수 있다.
- **SELECT-only 화이트리스트**(`internal/poll/validate.go`, `New()`가 시작 시점에 검증): 세미콜론으로 이어붙인 다중 문장 금지, `INSERT`/`UPDATE`/`DELETE`/`DROP`/`ALTER`/`CREATE`/`TRUNCATE`/`REPLACE`/`GRANT`/`REVOKE`/`CALL`/`EXEC(UTE)`/`MERGE`/`SET`/`LOAD`/`OUTFILE`/`DUMPFILE` 등 단어 경계 기준 키워드 검출, `?` 플레이스홀더 정확히 4개 요구. 완전한 SQL 파서는 아니고 휴리스틱이다 — `config.yaml`은 운영자가 다루는 신뢰된 입력이므로, 목적은 악의적 입력 차단이 아니라 실수(잘못 붙여넣은 DELETE 등) 방지다.
- 변경 감지 기준: 설정 가능한 타임스탬프 컬럼(`timestamp_column`, 예: `updated_at`) — `query` 결과에 이 컬럼과 `pk_column`이 그대로 포함되어야 커서를 갱신할 수 있다.
- 커서는 `(last_updated_at, last_pk)` 복합값으로 둔다 — 동일 타임스탬프에 여러 행이 걸릴 때 PK로 tie-break하지 않으면 일부 행이 누락될 수 있다. **PK 컬럼은 숫자형(auto-increment)만 지원한다** — 커서 비교 시 문자열 바인드 파라미터를 숫자 컬럼과 비교하는 MySQL의 암묵적 형변환에 기대기 때문이다.
- `?` 4개는 항상 이 순서로 바인딩된다: (lastTS, lastTS, lastPK, batchSize). 기본 형태 예시: `` SELECT * FROM `table` WHERE `ts` > ? OR (`ts` = ? AND `pk` > ?) ORDER BY `ts`, `pk` LIMIT ? ``.
- `SELECT *`로 조회하면 컬럼명→값 맵으로 스캔해 그대로 JSON 직렬화한다(`internal/poll.scanRows`) — 테이블 스키마를 미리 알 필요가 없다.
- 최초 폴링(커서 없음) 시 기준 시각은 Go의 zero time 대신 `time.Unix(1, 0)`(1970-01-01 00:00:01 UTC)을 쓴다 — MySQL `TIMESTAMP` 컬럼의 최솟값과 맞춰, `DATETIME`/`TIMESTAMP` 어느 쪽이든 첫 폴링 WHERE절이 유효하도록 하기 위해서다.
- 타임스탬프 컬럼 값은 `time.Time`(DSN에 `parseTime=true` 설정 시) 또는 흔한 MySQL datetime 문자열 포맷 몇 가지를 파싱해 받아들인다.

## GitHub/GitLab/Dooray 폴링 세부

MariaDB와 달리 쿼리 템플릿이 없다 — 대상이 고정 스키마의 외부 API라 리소스 타입(이슈/MR/워크플로우 실행/업무)마다 전용 `PollFunc`를 코드로 작성한다. 세 서비스 모두 `go-integrations-sdk`의 목록 조회 함수를 그대로 쓰고, 직접 HTTP를 호출하지 않는다(`CLAUDE.local.md` 참고). 커서 전략(서버 사이드 시간 필터 vs 클라이언트 사이드 스캔)이 리소스마다 다른데, 이는 각 서비스가 아니라 대상 API 자체의 필터 지원 여부에 따라 갈린 것이다 — 상세 비교표와 근거는 각 서비스 README("동작 방식" 절)와 작업 계획([`work-github-poll-mcp-20260719.md`](./work-github-poll-mcp-20260719.md) 등)에 있다.

## 동적 타겟 관리 (여러 타겟, 재시작 없는 반영)

`mariadb-poll-mcp`는 `config.yaml`의 `targets` 목록에 여러 항목을 등록해 서로 다른 호스트를 동시에 폴링할 수 있다. `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`도 동일한 hot reload 패턴을 그대로 따른다 — 아래 내용과 "기각 이유"(API 토큰이 MCP 대화 컨텍스트에 노출되는 문제)가 DSN 대신 토큰으로 바뀔 뿐 그대로 적용된다. 처음엔 이걸 MCP tool(`add_poll_target`/`list_poll_targets`/`remove_poll_target`)로 노출해 LLM이 직접 타겟을 등록·해제하게 하려 했으나, 검토 끝에 **하지 않기로 했다**(사용자 확인, 2026-07-09).

**기각 이유**: 이 tool은 DSN(자격증명 포함)을 인자로 받아야 한다. 그러면 (1) 비밀번호가 MCP 대화 컨텍스트·로그에 그대로 남고, (2) SELECT 화이트리스트는 DROP/DELETE 같은 *변조*는 막아도 *유출*은 막지 못한다 — SELECT 자체가 데이터를 읽어가는 수단이라, 이 서버가 사실상 "MCP client가 시키는 대로 임의 호스트에 임의 SELECT를 실행하는 프록시"가 된다. 접속 가능한 아무 MCP client(또는 prompt injection에 넘어간 LLM)가 이 능력을 갖게 되는 것은 `config.yaml` 파일 접근 권한(운영자만)이라는 기존 신뢰 경계보다 훨씬 넓은 공격 표면이다.

**대신 채택한 방식**: 신뢰 경계는 그대로 "config.yaml 파일에 접근 가능한 운영자"로 유지하고, "동적"이라는 목표는 **hot reload**로 달성한다.

- `internal/config`가 `config.yaml`을 파싱하고, 타겟 목록의 `id` 중복·빈 값, `poll_interval`/`reload_interval` 파싱 가능 여부를 `Validate()`로 미리 검증한다.
- `internal/targets.Build`가 각 타겟을 `*sql.DB` 오픈 + `poll.New`(쿼리 화이트리스트 검증 포함) 호출로 변환해 `scheduler.Target` 목록을 만든다 — 목록 중 하나라도 실패하면 전체를 실패시켜, 일부만 반영되는 상태를 만들지 않는다.
- `cmd/main.go`가 `reload_interval`마다 `config.yaml`의 mtime을 확인하고, 바뀌었으면 다시 로딩·검증·빌드해 `scheduler.Manager.Reconcile`을 호출한다. 로딩·검증·빌드 중 하나라도 실패하면 로그만 남기고 **이전에 동작 중이던 타겟은 그대로 둔다**.
- `scheduler.Manager`는 각 타겟의 `Fingerprint`(DSN+query+컬럼+주기를 이어붙인 문자열)를 비교해, 바뀌지 않은 타겟은 건드리지 않고(재연결 없음), 바뀌었거나 새로 추가된 타겟만 시작하고, 목록에서 빠진 타겟은 정지·연결 종료한다.

## GitLab/Dooray 웹훅 검증

- **GitLab**: `X-Gitlab-Token` 헤더를 설정된 시크릿과 `crypto/subtle.ConstantTimeCompare`로 비교한다(`internal/webhook.VerifySecret`, `xanzy/go-gitlab`의 `HookEventType(r)`로 헤더를 읽음). 페이로드 파싱은 `go-integrations-sdk/pkg/gitlab`의 `ParseHook(eventType, payload)`를 거친다(2026-07-12부터) — 내부적으로 `xanzy/go-gitlab`의 `ParseHook`을 그대로 위임하는 pass-through라 결과는 동일하지만, 외부 라이브러리로 미검증 웹훅 바이트를 타입으로 해석하는 지점이 이 서비스 코드가 아니라 SDK 한 곳으로 모인다(아래 "비자명한 설계 결정" 참고). 토큰 검증 자체는 여전히 이 서비스가 직접 한다 — SDK는 검증까지 묶지 않는다.
- **Dooray**: `go-integrations-sdk/pkg/dooray`의 웹훅 등록(`CreateProjectHook`)·파싱(`ParseWebhook(payload) (HookEventType, any, error)`)을 그대로 쓴다. **다만 Dooray의 웹훅 등록 API(`CreateProjectHookInput`)엔 시크릿/서명 필드가 없다** — GitLab의 `X-Gitlab-Token` 같은 검증 수단이 없다는 뜻이다. 따라서 `dooray-webhook-mcp`는 시크릿 헤더 검증 자체를 두지 않는다 — 대신 **추측 불가능한 랜덤 경로 세그먼트를 웹훅 URL에 포함**시키고(`webhook_path`, 예: `/webhook/dooray/{random-token}`), `http.ServeMux`가 그 정확한 경로로만 라우팅하는 것 자체가 인증 게이트 역할을 한다(security by obscurity) — 별도 `VerifyFunc` 없이 `webhookhttp.Handler`에 `verify=nil`을 넘긴다.

## go-integrations-sdk 의존

`go-mcp-server`와 `go-integrations-sdk`는 별도 저장소이므로, 같은 저장소 안의 `pkg/climcp`처럼 relative `replace`를 커밋할 수 없다. SDK 자신의 문서(`go-integrations-sdk/docs/design.md`)에 이미 정의된 하이브리드 방식을 그대로 따른다.

- **`dooray-webhook-mcp`**: committed `go.mod`에 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray v0.2.0`을 `require`.
- **`gitlab-webhook-mcp`**: committed `go.mod`에 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab v0.5.0`을 `require`(2026-07-12부터). 헤더 읽기(`HookEventType`/`HookEventToken`)는 여전히 `xanzy/go-gitlab`을 직접 쓴다 — SDK가 감싸는 건 페이로드 파싱(`ParseHook`)뿐이다.
- 로컬 개발: 두 저장소가 `devtools/` 아래 형제 디렉터리라는 점을 이용해, 커밋하지 않는 `go.work`로 로컬 경로를 오버레이할 수 있다(이번 구현에서는 원격 태그 `v0.2.0`을 그대로 받아 썼다).
- `GOPRIVATE=gitlab.frefins.link/*` 필요 — 로컬 env에 이미 설정되어 있어 태그 fetch가 바로 됐다.
- `pkg/dooray`의 웹훅 지원은 `v0.1.0` 이후 커밋(`f94c97d`)이라 이번 작업 중 `v0.2.0` 태그를 새로 컷했다(2026-07-09).
- **`github-poll-mcp`**: committed `go.mod`에 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/github v0.6.0`을 `require`(2026-07-19).
- **`gitlab-poll-mcp`**: committed `go.mod`에 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab v0.9.0`을 `require`(2026-07-19).
- **`dooray-poll-mcp`**: committed `go.mod`에 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray v0.3.0`을 `require`(2026-07-19).
- `pkg/gitlab`의 `ListIssuesInput`/`ListMergeRequestsInput.UpdatedAfter`, `pkg/github`의 `ListIssuesInput.Since`/`ListWorkflowRunsInput.Created`는 이 세 폴링 서비스의 요구로 2026-07-19에 SDK에 추가한 필터다 — 상세는 `go-integrations-sdk`의 `docs/work-poll-since-filters-20260719.md` 참고.

## 배포

- 로컬 MVP: `Procfile`에 6개 서비스를 추가해 `go run ./cmd`로 실행한다 (`make run` → `goreman start`). 포트는 `mariadb-poll-mcp` `:8081`, `gitlab-webhook-mcp` `:8082`(웹훅+MCP 겸용), `dooray-webhook-mcp` `:8083`(웹훅+MCP 겸용), `github-poll-mcp` `:8084`, `gitlab-poll-mcp` `:8085`, `dooray-poll-mcp` `:8086`로 겹치지 않게 배정했다.
- 상주 배포(systemd, CI/CD)는 이번 범위 밖이다 — 이 6개 서비스는 실제로 상시 켜져 있어야 하므로, 배포가 필요해지는 시점에 `~/.claude/guidelines/go.md`의 CI/CD 섹션(GitLab CI → S3 → CodeDeploy → EC2)을 적용하는 걸 검토한다.

## 현재 구현 한계

- 상주 배포(systemd, CI/CD, Docker)는 아직 구성하지 않았다 — 로컬 `go run ./cmd`/`goreman`까지가 이번 범위다.
- 웹훅 *등록* 자동화는 없다 — GitLab/Dooray 프로젝트에 이 서비스들의 URL을 Webhook으로 추가하는 것은 수동(GitLab 프로젝트 설정 화면, 또는 `go-integrations-sdk`의 `ApplyWebhooks`/`CreateProjectHook`)으로 해야 한다.
- `mariadb-poll-mcp`/`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`의 `list_events`/`wait_for_event`는 타겟(=`source`)별 필터를 지원하지 않는다 — 여러 타겟을 등록하면 이벤트가 한 스토어에 섞여 나오고, 클라이언트가 `source` 필드로 걸러야 한다. `mariadb-poll-mcp`는 PK 컬럼이 숫자형(auto-increment)만 지원한다.
- `config.yaml` 변경 감지는 `reload_interval`마다 파일 mtime을 확인하는 폴링 방식이다(표준 라이브러리만으로 충분해 `fsnotify` 등 즉시-감지 의존성을 추가하지 않았다) — 변경이 `reload_interval` 안에서만 반영되고 즉각적이지 않다.
- `wait_for_event`는 단일 프로세스 내 in-memory notifier라, 서비스를 여러 인스턴스로 스케일아웃하면(로드밸런서 뒤 다중 프로세스) 인스턴스마다 별도 이벤트 로그·notifier를 가지게 되어 클라이언트가 어느 인스턴스에 붙었는지에 따라 결과가 달라진다 — 지금은 단일 인스턴스 실행을 전제로 한다.
- `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp` 모두 API rate limit 대응(재시도·백오프)이 없다. `github-poll-mcp`의 `pull_requests` 폴링은 GitHub API에 시간 필터가 없어 첫 폴링 시 저장소의 PR 히스토리 전체를 스캔하고, `workflow_runs`는 실행의 갱신 시각이 아니라 생성 시각만 필터할 수 있다 — 상세는 서비스별 README 참고.

## 비자명한 설계 결정

- **서비스 경계를 "외부 시스템 단위"로 잡은 이유**: "핵심 결정" 표 참고 — 수집 메커니즘(폴링/웹훅) 단위로 나누면 같은 시스템의 웹훅+백필폴링 상태가 쪼개지기 때문.
- **`wait_for_event`를 별도 SSE/메시지 큐 없이 in-memory 채널로 구현하는 이유**: 이벤트를 만드는 쪽(웹훅 리시버, 폴링 스케줄러)과 MCP tool 핸들러가 항상 같은 프로세스 안에 있다 — 프로세스 간 통신이 필요한 상황이 아니므로 외부 인프라를 끌어올 이유가 없다.
- **기존 `gitlab-mcp`/`dooray-mcp`와 통합하지 않고 별도 서비스로 분리한 이유**: stdio 세션당 spawn(무상태 어댑터) vs Streamable HTTP 상시 daemon(상태 보유)은 운영 모델이 근본적으로 달라, 한 서비스가 두 실행 모드를 동시에 가지면 배포·수명주기 관리가 복잡해진다(사용자 확인).
- **`scheduler`를 `PollFunc` 인터페이스로 범용화한 이유**: 현재는 MariaDB만 지원하지만 향후 다른 폴링 대상이 추가될 수 있다 — 공유 패키지가 특정 데이터소스를 알면 안 되므로, 조회 로직은 전부 서비스 쪽 구현체로 밀어내고 공유 패키지는 인터페이스만 정의한다.
- **SQLite 대신 `bbolt`를 선택한 이유**: 실제로 필요한 연산이 append, ID 기준 range 조회(`since`/`limit`), 단일 키 커서 upsert뿐이라 SQL의 조인·복합 WHERE·집계를 전혀 쓰지 않는다. 게다가 서비스 하나가 자신의 소스 이벤트만 저장하므로 `source` 필터링조차 필요 없다. `bbolt`는 key가 정렬된 순서로 순회되어 range 조회가 기본 기능이고, pure Go라 cgo 크로스 컴파일 문제(`build.sh`의 arm64/amd64 동시 빌드)도 없다. 다만 향후 `type`별 필터링처럼 복잡한 질의가 필요해지면 SQLite보다 보조 인덱스를 직접 관리해야 하는 부담이 있다 — 지금 정의된 tool 셋 수준에서는 그 비용보다 이점이 크다고 판단했다(사용자 확인, 2026-07-09).
- **`gitlab-webhook-mcp`가 결국 `go-integrations-sdk/pkg/gitlab`을 의존하게 된 경위**(2026-07-09 → 2026-07-12): 처음엔 이 서비스가 필요로 하는 게 웹훅 헤더 읽기(`HookEventType`/`HookEventToken`)와 페이로드 파싱(`ParseHook`)뿐인데 둘 다 `xanzy/go-gitlab`이 이미 직접 제공해서, `pkg/gitlab`(프로젝트/MR/코멘트 등 REST API 클라이언트 중심)을 굳이 경유할 이유가 없다고 판단해 뺐었다(CLAUDE.md의 "필요한 것만 만든다" 원칙). 이후 사용자가 "외부 라이브러리 파싱 로직이 여러 서비스에 흩어지지 않고 SDK 한 곳에서만 검증·통제되게 하고 싶다"(보안 경계 목적)는 이유로 재검토를 요청해, `go-integrations-sdk`에 `pkg/gitlab.ParseHook`(xanzy 그대로 위임하는 pass-through)을 신설하고 이 서비스가 그걸 쓰도록 바꿨다. 다만 헤더 읽기까지 SDK로 옮기진 않았다 — 그건 단순 `http.Header` 조회라 파싱과 달리 감쌀 실질적 가치가 없다. 검증(토큰 비교)도 SDK로 옮기지 않았다 — `pkg/github`의 `ValidateAndParseWebhook`과 달리 GitLab 토큰은 단순 문자열 비교라 검증+파싱을 묶는 이득이 없다고 판단했다(상세 근거는 `go-integrations-sdk/docs/design.md`의 동일 날짜 항목 참고).
- **MariaDB 폴링 쿼리를 테이블/컬럼 조합 대신 사용자 정의 템플릿+SELECT 화이트리스트로 바꾼 이유**(2026-07-09): 초기 구현은 `table`/`timestamp_column`/`pk_column` 3개 필드로 이 서비스가 직접 `fmt.Sprintf`로 쿼리를 조립했다. 그런데 이 방식은 단일 테이블 전체 조회만 가능해 JOIN이나 추가 필터링(예: `WHERE status != 'archived'`)이 필요한 순간 막힌다. 운영자가 쿼리 자체를 작성하게 바꾸는 게 더 유연하지만, `config.yaml`에 임의 SQL을 그대로 실행하는 리스크가 생기므로 시작 시점에 SELECT 단일 문장인지 검증하는 화이트리스트를 함께 추가했다(사용자 확인, 2026-07-09). `?` 플레이스홀더 개수를 4개로 고정한 건 커서 바인딩(ts, ts, pk, limit) 로직을 그대로 재사용하기 위해서다 — 완전히 자유로운 커서 스킴을 원하면 이 부분은 향후 재검토 대상이다.
- **여러 MariaDB 타겟을 동적으로 관리하는 로직(`scheduler.Manager`)을 `mariadb-poll-mcp` 내부가 아니라 `pkg/eventmcp`에 둔 이유**(2026-07-09): 사용자가 지적한 대로, 타겟 영속화·goroutine 생명주기 관리·재조정(reconcile) 로직은 MariaDB에 특화된 게 하나도 없다 — 실제 MariaDB 종속 코드는 `internal/poll.New`(쿼리 실행+스캔) 하나뿐이다. 이 재사용 가능한 부분을 공유 패키지로 옮기고, `mariadb-poll-mcp`는 "내 `PollFunc`를 어떻게 만드는지"(`internal/targets.Build`)만 제공하는 얇은 어댑터로 남겼다 — 향후 다른 폴링 대상이 생겨도 이 `Manager`를 그대로 재사용할 수 있다.
- **`mariadb-poll-mcp`라는 서비스 이름 자체는 유지한 이유**(2026-07-09): `internal/poll`의 핵심 로직(SELECT 화이트리스트, 컬럼 스캔, 커서 인코딩)은 사실 `database/sql`의 범용 인터페이스로만 동작해 특정 DB 엔진에 종속되지 않는다 — 그래서 한때 `sql-poll-mcp` 같은 범용 이름 + `driver` 설정 필드로 여러 DB 엔진을 한 서비스가 지원하게 바꾸는 안을 검토했다. 하지만 사용자 판단으로, 실제로 다른 DB 엔진을 지원하려면 그 엔진 고유의 뉘앙스(따옴표 문법, 타입 변환, 커넥션 옵션 등)를 다루는 작업이 결국 필요해 "새로 만드는" 성격의 작업이 되므로, 지금 이름을 일반화해도 실질적 이득이 크지 않다고 판단했다(사용자 확인, 2026-07-09) — 다른 DB 엔진 지원은 필요해지는 시점에 별도 서비스로 추가한다.
- **타겟 추가·삭제를 MCP tool로 노출하지 않고 `config.yaml` hot reload로 대체한 이유**: "동적 타겟 관리" 섹션 참고 — DSN을 tool 인자로 받으면 자격증명이 MCP 대화 컨텍스트에 노출되고, SELECT 화이트리스트로는 데이터 유출(SSRF성 위험)을 막을 수 없어 신뢰 경계가 부적절하게 넓어진다고 판단했다(사용자 확인, 2026-07-09).
- **GitHub/GitLab/Dooray 폴링을 GitHub/GitLab API 직접 호출이 아니라 `go-integrations-sdk`부터 확장해서 시작한 이유**(2026-07-19): 착수 시점에 `go-integrations-sdk`의 `ListIssuesInput`/`ListMergeRequestsInput`/`ListWorkflowRunsInput`이 시간 필터를 노출하지 않는다는 게 드러났다. 클라이언트 사이드로 정렬된 목록을 매 tick 스캔하는 방식도 가능했지만(실제로 GitHub PR 목록엔 이 방식을 쓴다 — API 자체에 시간 필터가 없어서), 이슈·MR·워크플로우 실행처럼 기반 라이브러리가 이미 서버 사이드 필터를 지원하는 경우까지 클라이언트 사이드로 우회하면 API 호출량이 불필요하게 늘고, 새로 작성한 로컬 지침(`CLAUDE.local.md`: "MCP 서버가 외부 시스템을 다룰 땐 내부 SDK/CLI를 우선 참고·재사용한다")과도 맞지 않는다고 판단해 SDK부터 채웠다(사용자 확인, 2026-07-19). 상세는 `go-integrations-sdk`의 `docs/work-poll-since-filters-20260719.md`, 이 저장소의 `docs/work-github-poll-mcp-20260719.md`의 "커서 전략" 절 참고.
