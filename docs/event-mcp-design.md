# 이벤트 수집 MCP 서버 설계

## 목적

GitLab·Dooray 웹훅과 GitHub·GitLab·Dooray API 폴링으로 외부 시스템의
상태 변화를 수집하고, 범용 MCP client가 `list_events`·`get_status`·
`wait_for_event` tool로 소비할 수 있게 한다.

기존 `gitlab-mcp`·`dooray-mcp` 등 CLI 어댑터는 AI 코딩 Host가 세션마다
stdio로 실행하는 무상태 서버다. 이벤트 수집 서버는 client 연결 여부와
무관하게 웹훅 수신과 폴링을 계속해야 하므로 Streamable HTTP 상시
daemon으로 실행한다.

## 운영 환경과 제약

- 이벤트와 폴링 커서는 daemon 재시작 후에도 유지해야 하므로 bbolt에
  영속화한다.
- 웹훅 리시버·폴링 스케줄러·MCP tool handler는 같은 프로세스에서
  실행한다.
- 로컬 실행까지만 지원한다. systemd·Docker 상주 배포는 아직 없다.
- GitHub·GitLab·Dooray 도메인 로직은 `go-integrations-sdk`를 사용하고
  이 저장소에서 외부 API client를 중복 구현하지 않는다.
- 타겟과 자격증명은 운영자가 `config.yaml`과 환경변수로 관리한다.
  MCP tool로 동적 등록하지 않는다.

## 서비스 경계

외부 시스템과 수집 방식 단위로 서비스를 분리하고 공통 배관만
`pkg/eventmcp`로 공유한다.

| 서비스 | 수집 방식 | 대상 |
|---|---|---|
| `gitlab-webhook-mcp` | webhook | GitLab 이벤트 |
| `dooray-webhook-mcp` | webhook | Dooray 이벤트 |
| `github-poll-mcp` | polling | GitHub 이슈·PR·workflow run |
| `gitlab-poll-mcp` | polling | GitLab 이슈·MR |
| `dooray-poll-mcp` | polling | Dooray 업무 |
| `slack-poll-mcp` | polling | Slack 채널 메시지 |

GitLab과 Dooray는 웹훅형과 폴링형이 함께 있다. 웹훅 수신이 가능한
환경에서는 웹훅형을 사용하고, 방화벽이나 네트워크 제약으로 수신할 수
없으면 폴링형을 사용한다. Slack은 웹훅형이 없다 — Slack 자체의 수신
메커니즘(Socket Mode)이 상시 WebSocket 연결을 전제해 이 저장소의
웹훅/폴링 두 모양과 다르기 때문에 폴링형만 둔다(상세는
`docs/work-slack-poll-mcp-20260823.md` 참고).

## 구조

```text
go-mcp-server/
├── pkg/eventmcp/
│   ├── store/          bbolt 이벤트 로그와 커서
│   ├── notify/         프로세스 내부 fan-out 알림
│   ├── scheduler/      PollFunc 실행과 동적 타겟 reconcile
│   ├── webhookhttp/    웹훅 검증·파싱·저장 배관
│   └── server/         Streamable HTTP MCP 서버와 공통 tool
└── services/
    ├── gitlab-webhook-mcp/
    ├── dooray-webhook-mcp/
    ├── github-poll-mcp/
    ├── gitlab-poll-mcp/
    ├── dooray-poll-mcp/
    └── slack-poll-mcp/
```

각 서비스는 독립 Go 모듈이며 루트 `go.work`, `Makefile`, `Procfile`,
GitLab CI에 등록한다.

## 데이터 흐름

### 웹훅

```mermaid
sequenceDiagram
    participant External as "GitLab / Dooray"
    participant Service as "webhook MCP server"
    participant SDK as "go-integrations-sdk"
    participant Store as "bbolt store"
    participant Client as "MCP client"

    External->>Service: "POST webhook"
    Service->>Service: "헤더·토큰 검증"
    Service->>SDK: "payload 파싱"
    SDK-->>Service: "typed event"
    Service->>Store: "event append"
    Service->>Service: "Notifier.Broadcast"
    Client->>Service: "wait_for_event / list_events"
    Service-->>Client: "이벤트 반환"
```

### 폴링

```mermaid
sequenceDiagram
    participant Scheduler as "scheduler.Manager"
    participant Poll as "source PollFunc"
    participant SDK as "go-integrations-sdk"
    participant API as "GitHub / GitLab / Dooray API"
    participant Store as "bbolt store"
    participant Client as "MCP client"

    loop "poll interval"
        Scheduler->>Poll: "cursor 이후 조회"
        Poll->>SDK: "List*"
        SDK->>API: "HTTP 요청"
        API-->>SDK: "변경 항목"
        SDK-->>Poll: "typed result"
        Poll->>Store: "event append + cursor update"
        Poll->>Poll: "Notifier.Broadcast"
    end
    Client->>Poll: "wait_for_event / list_events"
    Poll-->>Client: "이벤트 반환"
```

## `pkg/eventmcp` 책임

### store

- 이벤트를 증가하는 ID 순서로 저장하고 `since`·`limit` 조회를 제공한다.
- 폴링 대상별 opaque cursor를 별도 bucket에 저장한다.
- 서비스별 payload 의미와 cursor 인코딩을 알지 않는다.

### scheduler

- `PollFunc`를 시작 직후 한 번 실행한 다음 고정 interval로 반복한다.
- 반환된 이벤트와 다음 cursor를 저장하고 이벤트가 있으면 알림을 보낸다.
- `Manager`는 설정 hot reload 결과에 따라 여러 target을
  시작·중지·교체한다.
- 외부 시스템과 API 타입을 알지 않는다.

### webhookhttp

- 서비스가 제공한 검증 함수와 파싱 함수를 호출한다.
- 파싱한 이벤트를 저장하고 대기 중인 client를 깨운다.

### server

공통 MCP tool을 등록하고 Streamable HTTP handler로 제공한다.

| tool | 설명 |
|---|---|
| `list_events` | `since` 이벤트 ID와 `limit` 기반 조회 |
| `get_status` | 저장 상태와 최근 이벤트 정보 조회 |
| `wait_for_event` | 새 이벤트 도착 또는 timeout까지 blocking |

공통 tool이 세 개뿐이고 호출 순서가 단순하므로 event 서버에는 별도 Agent
Skill을 제공하지 않는다.

## 폴링 커서

각 폴링 서비스는 `(updated_at, ID)`를 하나의 opaque cursor 값으로
인코딩한다. 같은 timestamp를 가진 항목이 여러 개여도 ID를 tie-break로
사용해 누락과 중복을 방지한다.

- GitHub: issue/PR number 또는 workflow run ID
- GitLab: issue/MR IID
- Dooray: 업무 번호의 숫자 부분

`slack-poll-mcp`만 예외다 — Slack 메시지 `ts`는 채널 내에서 이미 유일하고
고정 자릿수 십진 문자열이라 사전식 비교가 시간 비교와 일치해, 복합 인코딩
없이 `ts` 문자열 하나만 커서로 쓴다.

API가 시간 필터를 지원하면 서버 사이드 필터를 사용한다. 지원하지 않는
리소스는 정렬된 목록을 client에서 순회하고 cursor 이후 항목만 수집한다.

## 설정과 보안 경계

- `config.yaml`은 시작 시 읽고 파일 변경을 감지해 target을 reconcile한다.
- API token 값은 설정 파일에 직접 넣지 않고 `token_env`가 가리키는
  환경변수에서 읽는다.
- token·host·project를 MCP tool 인자로 받아 동적 등록하지 않는다.
  자격증명이 대화와 tool 로그에 노출되고 임의 외부 시스템에 접근할 수
  있는 권한이 MCP client로 확대되기 때문이다.
- webhook 서비스는 공유 secret을 검증한 뒤 payload를 파싱한다.

## 현재 구현 한계

- 상주 배포와 프로세스 감독 구성이 없다.
- `list_events`는 여러 target의 이벤트를 한 저장소에 보관하며 source별
  서버 사이드 필터를 제공하지 않는다.
- 폴링 API rate limit에 대한 공통 retry·backoff가 없다.
- 웹훅 등록과 폴링 target 등록은 운영자가 수동으로 수행한다.
- `wait_for_event` 알림은 in-memory이므로 프로세스 간 fan-out은
  지원하지 않는다. 이벤트 자체는 bbolt에 영속화된다.

## 비자명한 결정

- bbolt는 append, ID range 조회, cursor upsert만 필요한 현재 접근
  패턴에 맞고 pure Go라 크로스 컴파일이 단순하다.
- `wait_for_event`는 생산자와 소비 tool이 같은 프로세스에 있으므로
  외부 메시지 큐 대신 in-memory fan-out을 사용한다.
- 폴링 서비스는 외부 API를 직접 호출하지 않고 SDK부터 확장한다. 외부
  라이브러리와 payload 파싱을 한 경계에서 검증·관리하기 위해서다.
- 수집 타겟을 MCP tool로 관리하지 않는다. 운영 설정의 신뢰 경계를
  연결된 MCP client까지 넓히지 않기 위해서다.
