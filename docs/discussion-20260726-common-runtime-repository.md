# 공통 실행 기능과 저장소 분리 논의

## 배경

`go-mcp-server`는 MCP 서버를 만드는 곳이며, 외부 기능을 MCP 프로토콜로 감싸는 어댑터 역할에 가깝다.

한편 스케줄러, 폴링, 작업 실행, 상태 저장 같은 기능은 MCP에만 한정되지 않는다.

- CLI에서는 메모리 기반 시간 간격으로 폴링할 수 있다.
- 웹서버에서는 저장소에 등록된 특정 작업을 정해진 기간이나 시각에 수행할 수 있다.
- MCP 서버에서는 작업을 실행하거나 작업 상태를 MCP tool/resource로 노출할 수 있다.

현재 관련 Go 프로젝트는 다음과 같이 운영된다.

- 개별 CLI 저장소: `/Volumes/Develop/workspace/devtools/go-*-cli`
- API 통합 SDK 모노레포: `/Volumes/Develop/workspace/devtools/go-integrations-sdk`
- MCP 서버 모노레포: `/Volumes/Develop/workspace/devtools/go-mcp-server`

프로젝트 수가 계속 늘어날 가능성이 있어, 공통 기능을 별도 저장소로 분리할지와 CLI를 계속 개별 저장소로 관리할지가 논의 대상이다.

## 기본 판단

공통 기능을 MCP 서버에서 분리하려는 방향 자체는 맞다. 다만 “다른 곳에서도 쓸 수 있을 것 같다”는 예상만으로 새 저장소부터 만드는 것은 피한다.

저장소 수가 아니라 기능의 책임과 변경 주기를 기준으로 경계를 잡는다.

```mermaid
flowchart LR
    Core["공통 실행 코어<br>scheduler · job · event"]
    SDK["외부 시스템 SDK<br>GitHub · GitLab · Dooray"]
    Adapter["전달 어댑터<br>CLI · HTTP · MCP"]

    Adapter --> Core
    Adapter --> SDK
    Core --> SDK
```

## 권장 책임 경계

### `go-integrations-sdk`

외부 시스템과 통신하는 기능을 담당한다.

- GitHub, GitLab, Dooray API 호출
- webhook payload 파싱
- 외부 시스템 타입과 요청·응답
- 특정 시스템의 조회·변경 기능

범용 scheduler는 외부 시스템 연동 SDK의 현재 책임과 다르므로 여기에 넣지 않는다.

### 공통 실행 코어

scheduler, polling, job 실행, 상태 저장과 같이 전달 방식과 무관한 기능을 담당한다.

- `scheduler`: 작업 실행 시점과 주기 결정
- `runner`: 작업 실행, 재시도, timeout, cancellation
- `jobstore`: 작업 정의와 실행 상태 저장
- `eventstore`: 실행 결과나 외부 변경 이벤트 저장
- `lease`: 여러 인스턴스에서 중복 실행 방지
- `clock`: 메모리 기반 시간 제어와 테스트 지원

이 계층은 Cobra, HTTP, MCP 타입을 알지 않아야 한다.

```go
type Job interface {
	Run(ctx context.Context) error
}

type Schedule interface {
	Next(after time.Time) time.Time
}

type JobStore interface {
	Due(ctx context.Context, now time.Time) ([]JobDefinition, error)
	RecordResult(ctx context.Context, result JobResult) error
}
```

각 전달 계층은 공통 실행 코어를 환경에 맞게 조립한다.

- CLI: 메모리 저장소 + interval schedule + 프로세스 종료까지 실행
- 웹서버: DB 저장소 + cron/calendar schedule + 상시 실행
- MCP 서버: 실행 코어의 상태를 MCP tool/resource로 노출하거나 MCP tool 호출로 작업 등록
- 테스트: fake clock + in-memory store

MCP 서버는 전문화된 capability를 MCP primitive로 노출하는 역할에 집중한다. 복잡한 오케스트레이션은 Host 쪽 책임이고 Server는 작고 명확한 기능에 집중하도록 권장하는 공식 아키텍처에도 부합한다.

- 참고: [MCP 공식 Architecture](https://modelcontextprotocol.io/specification/2025-06-18/architecture)

## 새 공통 저장소를 지금 만들어야 하는가

현재는 바로 만들지 않는다.

확인되는 실제 소비자는 `go-mcp-server`이고, CLI와 웹서버 활용은 아직 예상 단계다. 이 시점에 `go-common`, `go-utils` 같은 저장소를 만들면 다음 문제가 생긴다.

- 실제 요구보다 지나치게 범용적인 API가 만들어진다.
- 한 소비자의 요구가 공통 규격처럼 굳어진다.
- 버전과 배포 대상만 하나 더 늘어난다.
- 실제 소비자가 생겼을 때 기능 경계를 다시 변경해야 할 수 있다.

다음 조건 중 하나가 생길 때 분리한다.

- 동일한 scheduler/job 모델을 사용하는 두 번째 실제 소비자가 생긴다.
- `go-mcp-server/pkg/eventmcp`에서 MCP와 무관한 코드가 명확히 구분된다.
- MCP 타입을 제거해도 독립 테스트 가능한 패키지가 만들어진다.
- 두 저장소에서 같은 구현을 복사하려는 상황이 발생한다.

현재는 `pkg/eventmcp` 내부에서도 경계를 분명히 해 두고, 두 번째 소비자가 생기는 시점에 추출하는 방식을 우선한다.

현재 `eventmcp`가 다음 역할을 모두 담당한다면 내부 분리는 먼저 검토할 가치가 있다.

```text
eventmcp
├── polling/scheduling       MCP와 무관
├── event/job persistence    MCP와 무관
└── MCP tools/resources      MCP 전용
```

장기적으로는 다음 형태가 명확하다.

```text
공통 저장소
├── pkg/scheduler
├── pkg/job
├── pkg/eventstore
└── pkg/memory

go-mcp-server
└── pkg/eventmcp       공통 코어를 MCP로 노출

웹서버
└── internal/http      공통 코어를 HTTP로 노출

CLI
└── internal/cli       공통 코어를 명령으로 노출
```

새 저장소가 실제로 필요해지면 책임이 불분명한 `go-common`, `go-utils`보다 다음처럼 역할이 드러나는 이름을 사용한다.

- `go-task-runtime`
- `go-automation-runtime`
- `go-job-runtime`

scheduler뿐 아니라 job 실행과 상태 저장까지 포함할 가능성이 크므로 현재 후보 중에서는 `go-task-runtime`이 가장 명확하다.

## CLI를 개별 저장소로 관리하는 것이 적절한가

현재 여섯 개 정도의 CLI를 개별 저장소로 관리하는 것은 잘못된 구조가 아니다.

각 CLI는 다음 항목이 독립적이다.

- 바이너리와 릴리스
- 설정과 인증
- 사용자와 명령 체계
- Package Registry 배포
- 변경 빈도
- 장애 영향 범위

`gitlab-cli`, `dooray-cli`, `git-cli`는 이름만 비슷할 뿐 서로 다른 제품에 가깝다. SDK와 MCP 서버처럼 강하게 함께 변경되는 코드도 아니다.

다만 다음 관리 비용이 반복되기 시작하면 CLI 모노레포를 검토한다.

- 동일한 CI, build script, release 설정을 계속 복제한다.
- agent JSON 출력, config, formatter, 오류 형식이 반복된다.
- 여러 CLI를 한 번에 수정하는 일이 빈번하다.
- 저장소별 dependency update와 태그 관리가 부담된다.

그 시점에는 다음 구조를 사용할 수 있다.

```text
go-integrations-cli/
├── pkg/cliapp
├── services/dooray-cli
├── services/github-cli
├── services/gitlab-cli
└── services/grafana-cli
```

각 CLI를 독립 `go.mod`와 독립 바이너리로 두면 모노레포에서도 개별 릴리스가 가능하다. `git-cli`처럼 성격이 다른 도구는 별도 저장소로 유지할 수 있다.

현재 모든 CLI를 한꺼번에 합치는 이전 작업은 얻는 효과보다 비용이 클 가능성이 크다. 신규 CLI가 계속 생긴다면 먼저 공통 템플릿과 CI 구조를 표준화하고, 저장소가 약 10개 수준으로 늘어날 때 운영 부담을 다시 평가한다.

## 현재 결론

- `go-integrations-sdk`는 외부 시스템 API 연동만 유지한다.
- 개별 CLI 저장소는 당분간 유지한다.
- `go-mcp-server`는 MCP 전용 adapter와 조립 책임만 유지한다.
- polling/scheduler 코어는 현재 저장소에서 MCP 비의존 패키지로 먼저 경계를 설정한다.
- 두 번째 실제 소비자가 생기면 `go-task-runtime` 모노레포로 추출한다.
- `go-common`, `go-utils` 같은 무제한 공통 저장소는 만들지 않는다.

공통 코드를 만들지 않는 것이 아니라, 공통성이 실제로 증명된 뒤 프로토콜 비의존 코어만 추출한다.
