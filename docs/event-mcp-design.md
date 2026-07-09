# 이벤트 수집 MCP 서버 설계

## 목적

웹훅 수신(GitLab, Dooray)과 폴링(MariaDB)으로 외부 시스템의 상태 변화를 수집해, 범용 MCP client가 `list_events`/`get_status`/`wait_for_event` 같은 tool로 소비할 수 있게 한다.

기존 `gitlab-mcp`/`dooray-mcp`(`docs/mcp-design.md`)와는 대상 클라이언트와 운영 모델이 다르다 — 그쪽은 Claude Code·Codex 같은 AI 코딩 호스트를 위해 stdio로 세션마다 spawn되는 무상태 CLI 어댑터이고, 이번 대상은 범용 MCP client이며 웹훅 수신·폴링이 클라이언트 접속 여부와 무관하게 계속 동작해야 하는 상시 daemon이다.

**구현 완료.** `pkg/eventmcp`, `services/mariadb-poll-mcp`, `services/gitlab-webhook-mcp`, `services/dooray-webhook-mcp` 모두 이 설계대로 구현했다 (`make build`/`make test` 통과). 아래 내용은 설계 결정과 그 근거이며, 실제 코드가 최종 근거다.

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
| **C. 외부 시스템 단위로 서비스 분리, 공통 배관만 공유** | `mariadb-poll-mcp` / `gitlab-webhook-mcp` / `dooray-webhook-mcp` 3개 서비스, `pkg/eventmcp` 공유 | **채택** |

## 기존 서비스와의 차이

| | `gitlab-mcp` / `dooray-mcp` | 신규 3서비스 |
|---|---|---|
| 대상 클라이언트 | Claude Code·Codex 같은 AI 코딩 호스트 | 범용 MCP client |
| Transport | stdio, 세션당 spawn | Streamable HTTP, 상시 daemon |
| 상태 | 무상태 (CLI 서브프로세스 결과 그대로 전달) | 상태 보유 (bbolt 이벤트 로그 + 커서) |
| 도메인 로직 출처 | PATH에 설치된 CLI 바이너리 (`gitlab-cli`/`dooray-cli`) | `gitlab-webhook-mcp`는 `xanzy/go-gitlab` 직접 의존, `dooray-webhook-mcp`는 `go-integrations-sdk/pkg/dooray` 의존 (아래 "go-integrations-sdk 의존" 참고) |
| 배포 | 로컬 바이너리 설치 (`build.sh` → `~/.local/bin`) | 로컬 daemon 실행 (MVP), 상주 배포는 이후 별도 검토 |

## 구조

```
go-mcp-server/
├── pkg/
│   └── eventmcp/                        공유 이벤트 수집 배관
│       ├── go.mod
│       ├── store/                        bbolt 이벤트 로그 + 커서
│       ├── scheduler/                     PollFunc 기반 주기 트리거
│       ├── webhookhttp/                   웹훅 HTTP 리시버 헬퍼
│       └── server/                        Streamable HTTP MCP 서버 부트스트랩
│                                           + 공통 tool(list_events/get_status/wait_for_event)
│
└── services/
    ├── mariadb-poll-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go
    │   └── internal/poll/                 MariaDB 조회 PollFunc 구현 (updated_at 커서)
    │
    ├── gitlab-webhook-mcp/
    │   ├── go.mod
    │   ├── cmd/main.go
    │   └── internal/webhook/              xanzy/go-gitlab 직접 사용 (go-integrations-sdk 미의존), 페이로드 정규화
    │
    └── dooray-webhook-mcp/
        ├── go.mod
        ├── cmd/main.go
        └── internal/webhook/              go-integrations-sdk/pkg/dooray 사용, 페이로드 정규화
```

모듈 등록·`require`+`replace`·`go.work` 등록 규칙은 `~/.claude/guidelines/go-monorepo.md`를 그대로 따른다.

### 모듈 경로

- `github.com/syakuis/pkg/eventmcp`
- `github.com/syakuis/mariadb-poll-mcp`
- `github.com/syakuis/gitlab-webhook-mcp`
- `github.com/syakuis/dooray-webhook-mcp`

## 데이터 흐름

### 웹훅 수신 (GitLab 예시, Dooray도 동일 구조)

```mermaid
sequenceDiagram
    participant GitLab as "GitLab"
    participant Svc as "gitlab-webhook-mcp"
    participant Lib as "xanzy/go-gitlab"
    participant Store as "bbolt store"
    participant Client as "MCP Client"

    GitLab->>Svc: "POST /webhook (X-Gitlab-Token)"
    Svc->>Svc: "토큰 검증"
    Svc->>Lib: "ParseHook(eventType, payload)"
    Lib-->>Svc: "typed event (PushEvent 등)"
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

```mermaid
graph TD
    A["services/mariadb-poll-mcp"] --> D["pkg/eventmcp"]
    B["services/gitlab-webhook-mcp"] --> D
    C["services/dooray-webhook-mcp"] --> D
    B -->|"import"| E["xanzy/go-gitlab"]
    C -->|"import"| F["go-integrations-sdk<br>pkg/dooray"]
    A -->|"database/sql"| G["MariaDB"]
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

`wait_for_event`는 별도 SSE·메시지 큐 없이 프로세스 내부 채널(`Notifier`, fan-out broadcaster)로 구현한다 — 웹훅 리시버/스케줄러와 MCP 툴 핸들러가 같은 프로세스 안에 있으므로 그것으로 충분하다.

## 노출 tool (3서비스 공통)

| tool | 형태 | 설명 |
|---|---|---|
| `list_events` | pull | `since`(이벤트 ID)·`limit` 기반 조회 |
| `get_status` | pull | 마지막 수신/폴링 시각, 최근 이벤트 수 등 헬스 정보 |
| `wait_for_event` | blocking | `timeout`·`since_id` 지정, 새 이벤트 도착 시 즉시 반환·타임아웃 시 빈 응답 |

서비스별 고유 tool(예: MariaDB 테이블 스냅샷 조회 등)이 필요해지면 이 표에 추가한다.

## MariaDB 폴링 세부

- 변경 감지 기준: 설정 가능한 타임스탬프 컬럼(`timestamp_column`, 예: `updated_at`).
- 커서는 `(last_updated_at, last_pk)` 복합값으로 둔다 — 동일 타임스탬프에 여러 행이 걸릴 때 PK로 tie-break하지 않으면 일부 행이 누락될 수 있다. **PK 컬럼은 숫자형(auto-increment)만 지원한다** — 커서 비교 시 문자열 바인드 파라미터를 숫자 컬럼과 비교하는 MySQL의 암묵적 형변환에 기대기 때문이다.
- 실제 조회 쿼리: `` SELECT * FROM `table` WHERE `ts` > ? OR (`ts` = ? AND `pk` > ?) ORDER BY `ts`, `pk` LIMIT ? `` — `?`는 각각 (lastTS, lastTS, lastPK, batchSize).
- 테이블 스키마를 미리 알 필요가 없도록 `SELECT *`로 조회한 뒤 컬럼명→값 맵으로 스캔해 그대로 JSON 직렬화한다(`internal/poll.scanRows`).
- 최초 폴링(커서 없음) 시 기준 시각은 Go의 zero time 대신 `time.Unix(1, 0)`(1970-01-01 00:00:01 UTC)을 쓴다 — MySQL `TIMESTAMP` 컬럼의 최솟값과 맞춰, `DATETIME`/`TIMESTAMP` 어느 쪽이든 첫 폴링 WHERE절이 유효하도록 하기 위해서다.
- 타임스탬프 컬럼 값은 `time.Time`(DSN에 `parseTime=true` 설정 시) 또는 흔한 MySQL datetime 문자열 포맷 몇 가지를 파싱해 받아들인다.

## GitLab/Dooray 웹훅 검증

- **GitLab**: `X-Gitlab-Token` 헤더를 설정된 시크릿과 `crypto/subtle.ConstantTimeCompare`로 비교한다(`internal/webhook.VerifySecret`). 페이로드 파싱은 `xanzy/go-gitlab`의 `HookEventType(r)`(헤더 읽기)+`ParseHook(eventType, payload)`를 그대로 쓴다 — **`go-integrations-sdk/pkg/gitlab`은 아예 의존하지 않는다.** 설계 당시엔 SDK를 거쳐 쓸 걸로 예상했지만, 구현하면서 보니 이 서비스가 필요한 건 웹훅 파싱뿐이고 그건 `xanzy/go-gitlab`이 이미 직접 제공하므로 SDK를 경유할 이유가 없었다(아래 "비자명한 설계 결정" 참고).
- **Dooray**: `go-integrations-sdk/pkg/dooray`의 웹훅 등록(`CreateProjectHook`)·파싱(`ParseWebhook(payload) (HookEventType, any, error)`)을 그대로 쓴다. **다만 Dooray의 웹훅 등록 API(`CreateProjectHookInput`)엔 시크릿/서명 필드가 없다** — GitLab의 `X-Gitlab-Token` 같은 검증 수단이 없다는 뜻이다. 따라서 `dooray-webhook-mcp`는 시크릿 헤더 검증 자체를 두지 않는다 — 대신 **추측 불가능한 랜덤 경로 세그먼트를 웹훅 URL에 포함**시키고(`webhook_path`, 예: `/webhook/dooray/{random-token}`), `http.ServeMux`가 그 정확한 경로로만 라우팅하는 것 자체가 인증 게이트 역할을 한다(security by obscurity) — 별도 `VerifyFunc` 없이 `webhookhttp.Handler`에 `verify=nil`을 넘긴다.

## go-integrations-sdk 의존

`go-mcp-server`와 `go-integrations-sdk`는 별도 저장소이므로, 같은 저장소 안의 `pkg/climcp`처럼 relative `replace`를 커밋할 수 없다. SDK 자신의 문서(`go-integrations-sdk/docs/design.md`)에 이미 정의된 하이브리드 방식을 그대로 따른다.

- **`dooray-webhook-mcp`만 실제로 의존한다** — committed `go.mod`에 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray v0.2.0`을 `require`. (`gitlab-webhook-mcp`는 위에서 설명한 대로 `xanzy/go-gitlab`을 직접 쓰므로 SDK 의존이 없다.)
- 로컬 개발: 두 저장소가 `devtools/` 아래 형제 디렉터리라는 점을 이용해, 커밋하지 않는 `go.work`로 로컬 경로를 오버레이할 수 있다(이번 구현에서는 원격 태그 `v0.2.0`을 그대로 받아 썼다).
- `GOPRIVATE=gitlab.frefins.link/*` 필요 — 로컬 env에 이미 설정되어 있어 태그 fetch가 바로 됐다.
- `pkg/dooray`의 웹훅 지원은 `v0.1.0` 이후 커밋(`f94c97d`)이라 이번 작업 중 `v0.2.0` 태그를 새로 컷했다(2026-07-09).

## 배포

- 로컬 MVP: `Procfile`에 3개 서비스를 추가해 `go run ./cmd`로 실행한다 (`make run` → `goreman start`). 포트는 `mariadb-poll-mcp` `:8081`, `gitlab-webhook-mcp` `:8082`(웹훅+MCP 겸용), `dooray-webhook-mcp` `:8083`(웹훅+MCP 겸용)로 겹치지 않게 배정했다.
- 상주 배포(systemd, CI/CD)는 이번 범위 밖이다 — 기존 두 서비스와 달리 이 3개는 실제로 상시 켜져 있어야 하므로, 배포가 필요해지는 시점에 `~/.claude/guidelines/go.md`의 CI/CD 섹션(GitLab CI → S3 → CodeDeploy → EC2)을 적용하는 걸 검토한다.

## 현재 구현 한계

- 상주 배포(systemd, CI/CD, Docker)는 아직 구성하지 않았다 — 로컬 `go run ./cmd`/`goreman`까지가 이번 범위다.
- 웹훅 *등록* 자동화는 없다 — GitLab/Dooray 프로젝트에 이 서비스들의 URL을 Webhook으로 추가하는 것은 수동(GitLab 프로젝트 설정 화면, 또는 `go-integrations-sdk`의 `ApplyWebhooks`/`CreateProjectHook`)으로 해야 한다.
- `mariadb-poll-mcp`는 한 인스턴스가 테이블 하나만 폴링한다. 여러 테이블이 필요하면 설정을 달리한 인스턴스를 여러 개 띄운다. PK 컬럼은 숫자형(auto-increment)만 지원한다.
- `wait_for_event`는 단일 프로세스 내 in-memory notifier라, 서비스를 여러 인스턴스로 스케일아웃하면(로드밸런서 뒤 다중 프로세스) 인스턴스마다 별도 이벤트 로그·notifier를 가지게 되어 클라이언트가 어느 인스턴스에 붙었는지에 따라 결과가 달라진다 — 지금은 단일 인스턴스 실행을 전제로 한다.

## 비자명한 설계 결정

- **서비스 경계를 "외부 시스템 단위"로 잡은 이유**: "핵심 결정" 표 참고 — 수집 메커니즘(폴링/웹훅) 단위로 나누면 같은 시스템의 웹훅+백필폴링 상태가 쪼개지기 때문.
- **`wait_for_event`를 별도 SSE/메시지 큐 없이 in-memory 채널로 구현하는 이유**: 이벤트를 만드는 쪽(웹훅 리시버, 폴링 스케줄러)과 MCP tool 핸들러가 항상 같은 프로세스 안에 있다 — 프로세스 간 통신이 필요한 상황이 아니므로 외부 인프라를 끌어올 이유가 없다.
- **기존 `gitlab-mcp`/`dooray-mcp`와 통합하지 않고 별도 서비스로 분리한 이유**: stdio 세션당 spawn(무상태 어댑터) vs Streamable HTTP 상시 daemon(상태 보유)은 운영 모델이 근본적으로 달라, 한 서비스가 두 실행 모드를 동시에 가지면 배포·수명주기 관리가 복잡해진다(사용자 확인).
- **`scheduler`를 `PollFunc` 인터페이스로 범용화한 이유**: 현재는 MariaDB만 지원하지만 향후 다른 폴링 대상이 추가될 수 있다 — 공유 패키지가 특정 데이터소스를 알면 안 되므로, 조회 로직은 전부 서비스 쪽 구현체로 밀어내고 공유 패키지는 인터페이스만 정의한다.
- **SQLite 대신 `bbolt`를 선택한 이유**: 실제로 필요한 연산이 append, ID 기준 range 조회(`since`/`limit`), 단일 키 커서 upsert뿐이라 SQL의 조인·복합 WHERE·집계를 전혀 쓰지 않는다. 게다가 서비스 하나가 자신의 소스 이벤트만 저장하므로 `source` 필터링조차 필요 없다. `bbolt`는 key가 정렬된 순서로 순회되어 range 조회가 기본 기능이고, pure Go라 cgo 크로스 컴파일 문제(`build.sh`의 arm64/amd64 동시 빌드)도 없다. 다만 향후 `type`별 필터링처럼 복잡한 질의가 필요해지면 SQLite보다 보조 인덱스를 직접 관리해야 하는 부담이 있다 — 지금 정의된 tool 셋 수준에서는 그 비용보다 이점이 크다고 판단했다(사용자 확인, 2026-07-09).
- **`gitlab-webhook-mcp`가 `go-integrations-sdk/pkg/gitlab`을 의존하지 않는 이유**: 설계 시점엔 SDK를 경유해서 쓸 걸로 예상했지만, 구현하면서 보니 이 서비스가 필요로 하는 건 웹훅 헤더 읽기(`HookEventType`/`HookEventToken`)와 페이로드 파싱(`ParseHook`)뿐이었고 이건 `xanzy/go-gitlab`이 이미 직접 제공한다. `pkg/gitlab`은 프로젝트/MR/코멘트 등 REST API 클라이언트 기능이 중심이라 이 서비스엔 불필요한 의존이 되므로 뺐다 — CLAUDE.md의 "필요한 것만 만든다" 원칙과 같은 맥락.
