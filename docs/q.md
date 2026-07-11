<img src="https://r2cdn.perplexity.ai/pplx-full-logo-primary-dark%402x.png" style="height:64px;margin-right:32px"/>

# 아래 내용으로 아이데이션 하겠다.

구조 방향은 좋습니다. 다만 **SDK, CLI/API adapter, Webhook ingress, MCP Server, Incident Host를 명확히 분리**하면 훨씬 유지보수하기 좋은 형태가 됩니다. MCP SDK는 MCP client/server를 구현하기 위한 것이고, MCP Server는 tools/resources/prompts를 노출하는 capability provider입니다. [modelcontextprotocol](https://modelcontextprotocol.io/docs/sdk)

## 구조 해석

당신이 말한 구조를 역할별로 다시 쓰면 이렇습니다.

```text
[외부 시스템]
Grafana / Loki / Prometheus / Dooray / GitLab
       │
       ├── Webhook ──> go-incident-host
       │                  ├─ /grafana
       │                  ├─ /dooray
       │                  └─ /gitlab
       │
       └── REST API <── go-*-sdk <── go-*-cli / service adapter
                                      │
                                      └── go-mcp-server
                                             ├─ gitlab MCP server
                                             └─ dooray MCP server
```

이 방향 자체는 **Clean/Hexagonal Architecture** 관점에서 자연스럽습니다.

- SDK: 외부 시스템의 HTTP API 모델·인증·요청/응답 구현
- CLI 또는 Service Adapter: SDK를 사용해 업무 의미가 있는 명령 제공
- MCP Server: CLI/Service Adapter를 MCP tool로 노출
- Incident Host: 웹훅을 받아 workflow를 시작하고, 정책·상태·후속 처리를 조정

Grafana webhook contact point는 HTTP endpoint로 알림을 보내는 외부 이벤트 전달 방식이므로, `go-incident-host`의 HTTP handler에서 처리하는 것이 적절합니다. [grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

## 좋은 점

이 구조의 가장 큰 장점은 **외부 API 구현을 한 번만 만들고 여러 입구에서 재사용**하는 점입니다.

```text
go-gitlab-sdk
    ├─ go-gitlab-cli
    ├─ gitlab-mcp-server
    └─ go-incident-host

go-dooray-sdk
    ├─ go-dooray-cli
    ├─ dooray-mcp-server
    └─ go-incident-host
```

예를 들어 GitLab API 인증 방식, pagination, rate limit, API 오류 변환은 `go-gitlab-sdk`에만 구현합니다. 그 위에서 CLI, MCP Server, Incident Host가 같은 기능을 재사용합니다. MCP Server는 LLM이 호출할 수 있는 tool을 제공하면 되고, 실제 GitLab REST 호출의 세부 구현까지 다시 가질 필요가 없습니다. [modelcontextprotocol](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)

## 다듬어야 할 부분

### SDK는 “모든 API”보다 “외부 시스템 Client”

“SDK는 모든 API 정의를 구현한 것”은 대체로 맞습니다. 다만 실제로는 **전체 API를 100% 구현하는 것을 목표로 하기보다, 필요한 API를 type-safe client 형태로 제공**하는 것이 좋습니다.

예:

```text
go-gitlab-sdk
├─ Projects
├─ Pipelines
├─ Jobs
├─ MergeRequests
├─ Repositories
├─ Webhooks
└─ Auth / pagination / retry / error mapping
```

웹훅도 포함할 수 있지만 웹훅은 두 종류로 나뉩니다.


| 구분 | SDK 책임 |
| :-- | :-- |
| Webhook 등록/삭제 API | SDK에 포함 |
| 외부 시스템이 보내는 webhook payload model | SDK에 포함 가능 |
| `/webhook/gitlab` HTTP endpoint | Incident Host 책임 |
| 서명 검증·멱등성·queue enqueue | Incident Host 책임 |

즉 GitLab SDK는 “GitLab webhook을 생성하거나 payload 타입을 파싱하는 라이브러리”가 될 수 있지만, **실제 수신 endpoint를 제공하는 웹서버는 Host**에 두는 것이 맞습니다.

### CLI는 실행 프로그램보다 Application Service가 핵심

`go-gitlab-cli`, `go-dooray-cli`라는 이름도 가능하지만, 여기서 말하는 CLI가 실제 shell command라면 MCP Server가 subprocess로 CLI를 실행하는 방식은 피하는 편이 좋습니다.

권장 구조는:

```text
go-gitlab-sdk        # GitLab HTTP API client
go-gitlab-service    # create branch, create MR, get CI logs 같은 use case
gitlab-mcp-server    # MCP tool → gitlab-service 호출
gitlab-cli           # 선택 사항: 사람이 shell에서 쓰는 command
```

즉 MCP Server와 CLI가 **같은 `gitlab-service`를 직접 import**하는 방식이 좋습니다.

```text
MCP tool ─┐
          ├─ GitLabService ─ GitLabSDK ─ GitLab API
CLI ──────┘
```

이렇게 하면 MCP Server가 CLI process 실행 결과를 해석할 필요가 없고, 입력 타입·오류·권한·테스트가 명확해집니다.

## 추천 레이어

Go 모듈 또는 패키지 기준으로는 아래 구조를 권합니다.

```text
go-gitlab-sdk
  └─ GitLab HTTP API와 data model

go-dooray-sdk
  └─ Dooray HTTP API와 data model

go-gitlab-service
  └─ GitLab 업무 use case
     - GetFailedJobLog
     - CreateFixBranch
     - CommitChanges
     - CreateMergeRequest
     - FindRelatedMergeRequests

go-dooray-service
  └─ Dooray 업무 use case
     - CreateIncidentTask
     - PostChannelMessage
     - UpdateIncidentTask

gitlab-mcp-server
  └─ MCP tools → go-gitlab-service

dooray-mcp-server
  └─ MCP tools → go-dooray-service

go-incident-host
  ├─ HTTP webhook handlers
  │  ├─ POST /webhook/grafana
  │  ├─ POST /webhook/gitlab
  │  └─ POST /webhook/dooray
  ├─ workflow / policy / state / queue worker
  └─ MCP clients → 각 MCP server
```

Grafana는 contact point에서 webhook integration을 지원하므로, `POST /webhook/grafana`를 Host에 두고 Grafana가 그 endpoint로 alert를 보내게 하는 구조가 맞습니다. [grafana](https://grafana.com/docs/grafana/latest/alerting/fundamentals/notifications/contact-points/)

## Grafana/Loki/Prometheus는 구분

여기서 한 가지 구조상 차이가 있습니다.

- **Grafana Alert**: 보통 Host로 들어오는 webhook 이벤트 source.
- **Loki**: Host 또는 Observability MCP Server가 능동적으로 LogQL 조회하는 데이터 source.
- **Prometheus**: Host 또는 Observability MCP Server가 PromQL 조회하는 데이터 source.
- **Dooray/GitLab**: webhook event source이기도 하고, Host가 API로 명령하는 action target이기도 함.

그러므로 `go-incident-host(/grafana/loki, /grafana/prometheus, /dooray, /gitlab)`라고 모두 같은 방식의 endpoint로 두기보다 아래처럼 나누는 편이 정확합니다.

```text
Inbound HTTP endpoints
  /webhook/grafana
  /webhook/gitlab
  /webhook/dooray

Outbound API clients
  grafana/loki client
  prometheus client
  gitlab client
  dooray client
```

Loki와 Prometheus는 보통 webhook을 보내는 주체가 아니라 Host가 조회하는 대상입니다. Grafana는 alert를 webhook으로 보내고, contact point가 notification integration을 통해 전달합니다. [grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

## MCP Server의 경계

`go-mcp-server` 안에 GitLab과 Dooray MCP Server를 모두 넣는 것도 가능합니다. 다만 운영과 권한을 생각하면 보통 다음 둘 중 하나를 택합니다.


| 방식 | 장점 | 추천 상황 |
| :-- | :-- | :-- |
| `gitlab-mcp-server`, `dooray-mcp-server` 분리 배포 | 권한·장애·배포 격리 | 운영 자동화, production 권한 분리 |
| 하나의 `company-integrations-mcp-server` | 초기 구현이 단순 | 내부 소규모 도구, 낮은 권한 위험 |

GitLab은 branch, push, MR 같은 쓰기 권한을 다루고 Dooray는 업무·메시지 권한을 다루므로, 운영 환경에서는 **GitLab MCP Server와 Dooray MCP Server를 분리**하는 편을 권장합니다. MCP Server의 tools는 모델이 호출 가능한 외부 동작을 제공하므로, 권한 경계를 도메인별로 분리하는 편이 안전합니다. [github](https://github.com/cyanheads/model-context-protocol-resources/blob/main/guides/mcp-server-development-guide.md)

## 최종 추천 구조

```text
                         ┌──────────────────────┐
                         │ Grafana Alerting      │
                         │ GitLab / Dooray       │
                         └──────────┬───────────┘
                                    │ HTTP Webhook
                                    v
┌─────────────────────────────────────────────────────────┐
│ go-incident-host                                         │
│                                                         │
│  /webhook/grafana  /webhook/gitlab  /webhook/dooray     │
│  ─ validate → normalize → store → dedup → queue         │
│                                                         │
│  workflow engine / policy / approvals / state / worker  │
└───────────────────────────┬─────────────────────────────┘
                            │ MCP Client
             ┌──────────────┼─────────────────┐
             v              v                 v
   ┌────────────────┐ ┌──────────────┐ ┌──────────────────┐
   │ observability  │ │ gitlab MCP   │ │ dooray MCP       │
   │ MCP server     │ │ server       │ │ server           │
   └───────┬────────┘ └──────┬───────┘ └──────┬───────────┘
           │                 │                │
    Loki/Prometheus   GitLab Service     Dooray Service
           │                 │                │
    observability SDK   GitLab SDK         Dooray SDK
```

여기서 관건은 `go-incident-host`가 SDK를 직접 마구 호출하지 않고, 가능하면 **MCP client를 통해 MCP Server를 호출한다**는 점입니다. 그래야 Host는 workflow와 정책에 집중하고, GitLab·Dooray의 tool/capability는 각각의 MCP Server에 격리됩니다. MCP SDK는 server와 client 모두를 만들 수 있고, server는 tools/resources/prompts를 제공하며 client는 어떤 MCP server에도 연결할 수 있습니다. [modelcontextprotocol](https://modelcontextprotocol.io/docs/sdk)

다만 성능이 중요하고 Host와 SDK가 같은 코드베이스·같은 프로세스라면, Host가 SDK/service를 직접 호출하는 구조도 유효합니다. 그 경우에는 **MCP가 필요한 이유가 LLM/Claude Code 등 다른 Host에게도 동일 기능을 공개하기 위해서인지**를 기준으로 결정하면 됩니다.

한 줄로 정리하면: **제안한 구조는 좋고, SDK → Service → MCP Server/CLI → Host라는 의존성 방향으로 정리하면 매우 건강한 구조가 됩니다. Webhook 수신은 Host, 외부 API 구현은 SDK, MCP 노출은 Server라는 경계를 유지하세요.**

좋습니다. 아이데이션 내용을 구조적으로 정리합니다.

***

## 전체 아키텍처 아이데이션

이 설계는 **SDK → Service → MCP Server/CLI → Host** 의존성 방향을 유지하는 Clean/Hexagonal Architecture로, 외부 API 구현을 한 번만 만들고 여러 진입점(MCP, CLI, Host)에서 재사용하는 구조입니다.

***

## 레이어별 역할 정의

각 레이어의 책임을 명확히 분리하는 것이 핵심입니다.


| 레이어 | 모듈 예시 | 책임 |
| :-- | :-- | :-- |
| **SDK** | `go-gitlab-sdk`, `go-dooray-sdk` | HTTP client, 인증, pagination, rate limit, error mapping, payload 타입 |
| **Service** | `go-gitlab-service`, `go-dooray-service` | 업무 use case (CreateMR, PostMessage 등) |
| **MCP Server** | `gitlab-mcp-server`, `dooray-mcp-server` | LLM이 호출할 MCP tool 노출 → Service 호출 |
| **CLI** | `gitlab-cli` | 사람이 shell에서 쓰는 명령 → Service 호출 |
| **Incident Host** | `go-incident-host` | Webhook 수신, workflow, policy, MCP client |

MCP Server와 CLI는 **동일한 Service를 직접 import**하므로, MCP가 CLI subprocess를 실행하는 방식은 피해야 합니다.

***

## 의존성 흐름

```text
MCP tool ─┐
          ├─ GitLabService ── GitLabSDK ── GitLab API
CLI ──────┘
```

이 구조의 핵심은 `go-incident-host`가 SDK를 직접 호출하지 않고, **MCP client → MCP Server** 경로로 GitLab·Dooray의 capability를 사용한다는 점입니다. Host는 workflow와 정책에만 집중하고, 외부 시스템 세부 구현은 각 MCP Server에 격리됩니다.

***

## Inbound vs Outbound 구분

Loki와 Prometheus는 webhook을 보내지 않으므로, 모든 외부 시스템을 동일한 `/webhook/*` endpoint로 처리하면 안 됩니다.

- **Inbound (webhook 수신)**: `/webhook/grafana`, `/webhook/gitlab`, `/webhook/dooray`
- **Outbound (능동 조회/명령)**: Loki LogQL, Prometheus PromQL, GitLab API, Dooray API

Grafana는 contact point webhook으로 alert를 Host에 push하고, Loki/Prometheus는 Host 또는 Observability MCP Server가 pull하는 데이터 소스입니다.

***

## MCP Server 분리 전략

GitLab은 branch/push/MR 등 **쓰기 권한**, Dooray는 **업무·메시지 권한**을 다루므로 운영 환경에서는 분리 배포를 권장합니다.

- **분리 배포** (`gitlab-mcp-server`, `dooray-mcp-server`): 권한·장애·배포 격리 → 운영 자동화, production 권장
- **통합 배포** (`company-integrations-mcp-server`): 초기 구현 단순 → 내부 소규모 도구, 낮은 권한 위험 시

***

## Webhook 처리 세부 흐름

Host의 webhook 처리는 단순 수신 이상의 책임을 가집니다.

```text
POST /webhook/grafana
  → validate signature
  → normalize payload
  → dedup check
  → enqueue
  → workflow engine trigger
```

Webhook 서명 검증, 멱등성 보장, queue enqueue는 모두 **Host 책임**이며, SDK는 payload 타입 파싱 라이브러리 역할까지만 담당합니다.

***

## 아이데이션 포인트 (다음 단계)

구조가 확정되면 아래 항목을 구체화할 수 있습니다.

1. **go-incident-host workflow engine**: 상태 머신 설계 (triggered → investigating → resolved), approval 흐름
2. **MCP tool 목록 정의**: `GetFailedJobLog`, `CreateFixBranch`, `CreateMergeRequest`, `CreateIncidentTask` 등 use case별 tool 명세
3. **Observability MCP Server 범위**: Loki LogQL, Prometheus PromQL 쿼리를 MCP tool로 노출할지 여부
4. **Host ↔ MCP Server 통신 방식**: stdio vs HTTP SSE (운영 환경에서는 HTTP SSE 권장)
5. **Go module 경계**: monorepo vs polyrepo 선택, 공유 타입 패키지 설계
6. **테스트 전략**: SDK mock → Service unit test, MCP Server integration test

MCP Server가 LLM(Claude Code 등)에게도 동일 기능을 공개해야 한다면 분리 배포가 필수이고, Host 내부 전용이라면 직접 Service 호출도 유효한 트레이드오프입니다.

---

```
# <q>MCP Server와 CLI는 동일한 Service를 직접 import하므로, MCP가 CLI subprocess를 실행하는 방식은 피해야 합니다.</q> ai mcp server 가 cli 명령 방식이 더 효과적이라고 생각했는데?
```

--help 를 활용할 수 있고 직접 명령할수있다보니 이게 효과적이라 생각했는 데 mcp server 도 결국 프로그램이니까 cli 보다 함수 콜방식이 유리한거겠지?

위에 이유가 맞다면 서비스가 존재해야 되것네. 서비스는 공통의 기능이고 cli 나 mcp server 각자 역할에서 확장기능을 구현한거니까.

맞습니다. **CLI를 AI에게 직접 제공하는 방식도 충분히 효과적**이며, 특히 기존 운영 명령과 `--help` 생태계가 이미 갖춰져 있다면 초기 도입 속도가 매우 빠릅니다. 다만 MCP Server가 CLI를 subprocess로 호출하는 구조와, CLI와 MCP Server가 공통 Service를 호출하는 구조는 목적과 장단점이 다릅니다. MCP tool은 입력·출력 스키마를 선언하고 구조화된 결과를 줄 수 있으므로, LLM 연동의 기본 경계로는 함수/Service 호출이 더 안정적입니다.[^2_1]

## 결론

당신의 해석이 맞습니다.

```text
공통 도메인 기능 = Service
사람용 인터페이스 = CLI
AI/MCP용 인터페이스 = MCP Server
외부 연동 구현 = SDK
```

즉 CLI와 MCP Server는 각각 “기능 자체”가 아니라, 동일 기능을 다른 소비자에게 노출하는 **adapter**입니다.

```text
                        ┌──────────────┐
사용자 ── shell ───────>│ CLI          │
                        └──────┬───────┘
                               │
AI Host ── MCP ─────────>┌─────▼────────┐
                         │ MCP Server    │
                         └─────┬────────┘
                               │
                         ┌─────▼────────┐
                         │ Service       │
                         │ use cases     │
                         └─────┬────────┘
                               │
                         ┌─────▼────────┐
                         │ SDK / Client  │
                         └─────┬────────┘
                               │
                             GitLab
```

MCP는 여러 AI 클라이언트가 외부 시스템·도구·workflow에 연결할 수 있도록 만든 개방형 프로토콜이고, MCP Server는 이를 위해 tool을 공개하는 역할입니다.[^2_2]

## CLI 방식이 좋은 경우

AI가 CLI를 직접 실행하게 하는 방식은 다음 경우에 특히 합리적입니다.

- 이미 검증된 사내 CLI가 있고, 명령이 안정적이다.
- 운영자도 동일한 명령을 사용해야 한다.
- `--help`, `--json`, `--dry-run`, `--verbose` 같은 CLI UX가 잘 갖춰져 있다.
- 기능 수가 적고 단순하다.
- 로컬 개발도구 또는 에이전트 환경에서 실행한다.
- OS 권한, kubeconfig, SSH agent 등 로컬 실행 환경을 그대로 활용해야 한다.

예를 들어 다음은 AI agent가 다루기에 좋은 CLI입니다.

```bash
incident gitlab failed-job-log \
  --project platform/api \
  --pipeline-id 12345 \
  --format json

incident dooray create-task \
  --incident INC-2026-001 \
  --title "API 5xx increase" \
  --assignee oncall@example.com \
  --format json \
  --dry-run
```

특히 `--help`는 AI가 명령의 하위 명령, 옵션, 인자 의미를 발견하는 데 도움이 됩니다. 그러나 AI가 자유 형식의 help 텍스트를 해석해야 하므로, 명령 인터페이스가 바뀌거나 오류 메시지가 비정형이면 자동화 안정성은 낮아질 수 있습니다.

## MCP가 CLI를 호출해도 되는 경우

따라서 “MCP Server가 CLI subprocess를 호출하면 안 된다”는 절대 규칙은 아닙니다. 아래 상황에서는 현실적인 선택입니다.

```text
MCP Tool
  → internal CLI subprocess
  → existing operational command
  → external system
```

이 방식은 특히 **기존 CLI를 MCP로 빠르게 전환하는 어댑터/마이그레이션 단계**에 좋습니다.

```go
// 개념 예시
func GetFailedJobLog(ctx context.Context, in GetFailedJobLogInput) (JobLog, error) {
    cmd := exec.CommandContext(
        ctx,
        "incident",
        "gitlab",
        "failed-job-log",
        "--project", in.Project,
        "--pipeline-id", strconv.Itoa(in.PipelineID),
        "--format", "json",
    )

    output, err := cmd.Output()
    if err != nil {
        return JobLog{}, err
    }

    var result JobLog
    return result, json.Unmarshal(output, &result)
}
```

단, 이 경우 CLI는 반드시 다음 계약을 지켜야 합니다.

- 성공 결과는 `--format json`으로 **기계가 읽을 수 있는 안정된 JSON** 반환
- 오류는 stderr, 성공 데이터는 stdout으로 분리
- exit code를 명확히 정의
- interactive prompt 금지 또는 `--non-interactive` 제공
- `--yes`, `--dry-run`, `--timeout` 지원
- 버전 고정 또는 호환성 정책 운영
- 비밀값을 명령행 인자로 넘기지 않고 환경변수·secret manager 사용
- 실행 가능한 명령을 allowlist로 제한

MCP tool은 입력 schema와 선택적으로 output schema를 제공할 수 있고, output schema가 있다면 서버는 이에 맞는 구조화된 결과를 반환해야 합니다. 따라서 CLI 기반 MCP라도 MCP 경계에서는 CLI의 문자열 출력이 아니라 **검증된 typed result**로 변환해 반환하는 것이 좋습니다.[^2_1]

## 함수 호출이 유리한 이유

Service를 직접 호출하면 subprocess 방식에서 발생하는 운영 비용을 줄일 수 있습니다.


| 항목 | MCP → CLI subprocess | MCP → Service 직접 호출 |
| :-- | :-- | :-- |
| 재사용 | 기존 CLI를 즉시 활용 | CLI·MCP가 공통 기능 공유 |
| 초기 구현 | 빠름 | Service 설계 필요 |
| 타입 안정성 | JSON 파싱과 CLI 계약에 의존 | Go 타입과 인터페이스로 보장 |
| 성능 | 프로세스 생성 비용 발생 | 같은 프로세스 내 호출 가능 |
| 오류 처리 | exit code, stdout/stderr 변환 필요 | 도메인 오류를 직접 반환 |
| 테스트 | E2E/CLI fixture 비중 큼 | Service 단위 테스트 용이 |
| 보안 | shell injection·환경 의존성 주의 | 권한 검증을 코드 경계에 집중 |
| 관측성 | 프로세스 로그/trace 연결 필요 | trace context 전파가 단순 |
| 유지보수 | CLI 출력 호환성이 API 계약이 됨 | 명시적인 Service API가 계약 |

특히 사고 대응 자동화처럼 `CreateFixBranch → CommitChanges → CreateMergeRequest → NotifyDooray` 같은 workflow가 길어질수록, CLI 출력 파싱보다 Service의 명시적 입력·출력 모델이 훨씬 다루기 쉽습니다.

## 권장 하이브리드

처음부터 CLI를 버릴 이유는 없습니다. 가장 실용적인 형태는 아래입니다.

```text
go-gitlab-sdk
  └─ GitLab REST, auth, retry, pagination

go-gitlab-service
  ├─ GetFailedJobLog
  ├─ CreateFixBranch
  ├─ CommitChanges
  └─ CreateMergeRequest

gitlab-cli
  └─ Service 호출
     ├─ 사람이 사용
     ├─ --help 제공
     ├─ --format json 제공
     └─ --dry-run 제공

gitlab-mcp-server
  └─ Service 호출
     ├─ inputSchema
     ├─ outputSchema
     ├─ authorization
     └─ audit logging
```

이 경우 CLI는 사람과 AI agent가 직접 쓸 수 있는 훌륭한 운영 인터페이스로 남습니다. MCP Server는 CLI의 UX를 재현하려 하지 말고, LLM이 안정적으로 사용할 **작고 명확한 capability API**를 제공하면 됩니다.

## 도구 설계 예시

CLI 명령 하나가 MCP tool 하나와 반드시 1:1일 필요는 없습니다.

```text
CLI:
  incident gitlab mr create
    --project ...
    --source-branch ...
    --target-branch ...
    --title ...

MCP tool:
  gitlab_create_merge_request(
    project,
    source_branch,
    target_branch,
    title,
    description,
    draft
  ) -> {
    merge_request_id,
    url,
    state
  }
```

CLI는 사람이 탐색하기 좋도록 계층형 command와 `--help`를 갖고, MCP tool은 모델이 실패 없이 호출하기 좋도록 입력 schema, validation, 구조화된 결과를 갖는 편이 이상적입니다. MCP의 tool 모델은 바로 이런 선언적 입력과 구조화된 출력 계약을 지원합니다.[^2_1]

## 의사결정 기준

- **기존 CLI를 빠르게 AI에 연결**: MCP → CLI subprocess를 허용
- **로컬 DevOps assistant / Claude Code 보조**: CLI 직접 실행도 매우 유효
- **사고 대응 workflow 자동화**: Service 중심 설계 권장
- **여러 MCP client에 공개할 capability**: MCP Server → Service 권장
- **권한이 강한 GitLab write 작업**: MCP tool 단에서 별도 authorization, approval, audit 적용
- **CLI와 MCP를 모두 장기 운영**: Service를 공통 코어로 둠

즉, CLI는 좋은 인터페이스이고 AI에게도 유용합니다. 다만 장기적으로는 **CLI를 핵심 비즈니스 로직의 유일한 실행 경로로 만들기보다, Service를 중심에 두고 CLI와 MCP가 각각 그것을 호출하게 하는 방식**이 가장 확장성과 안정성이 높습니다.
<span style="display:none">[^2_10][^2_11][^2_12][^2_13][^2_14][^2_15][^2_3][^2_4][^2_5][^2_6][^2_7][^2_8][^2_9]</span>

<div align="center">⁂</div>

[^2_1]: https://modelcontextprotocol.io/specification/2025-06-18/server/tools

[^2_2]: https://modelcontextprotocol.io/docs/getting-started/intro

[^2_3]: https://forgecode.dev/blog/mcp-spec-updates/

[^2_4]: https://github.com/modelcontextprotocol/modelcontextprotocol

[^2_5]: https://sko.kr/en/blog/json-schema-for-mcp

[^2_6]: https://www.webfuse.com/mcp-cheat-sheet

[^2_7]: https://github.com/modelcontextprotocol/modelcontextprotocol/blob/b98f9805e963af7f67f158bdfa760078be4675a3/schema/2025-06-18/schema.ts

[^2_8]: https://github.com/cyanheads/model-context-protocol-resources

[^2_9]: https://mintkdevlog.tistory.com/7

[^2_10]: https://ai-sdk.dev/docs/ai-sdk-core/mcp-tools

[^2_11]: https://modelcontextprotocol.io/specification/draft/schema

[^2_12]: https://modelcontextprotocol.info/docs/concepts/tools/

[^2_13]: https://modelcontextprotocol.info/specification/

[^2_14]: https://github.com/microsoft/mcp

[^2_15]: https://github.com/modelcontextprotocol/modelcontextprotocol/issues/610


---

# 그래 내 cli 는 claude code 가 사용하거든 그래서 mcp server 가 cli 를 의존되도록한건데?

그렇다면 **MCP Server가 CLI를 의존하도록 둔 판단은 타당합니다.** Claude Code가 이미 당신의 CLI를 직접 사용하고 있다면, CLI는 단순 사람용 도구가 아니라 **AI agent가 사용하는 실행 가능한 운영 capability**입니다.

핵심은 “CLI를 쓸지 말지”가 아니라, **CLI를 어떤 계층으로 취급할지**입니다.

## 현재 구조의 의미

당신의 구조는 다음처럼 이해하면 자연스럽습니다.

```text
Claude Code
   │
   ├─ 직접 CLI 실행
   │    └─ incident gitlab mr create ...
   │
   └─ MCP tool 호출
        └─ gitlab-mcp-server
             └─ incident CLI 실행
                  └─ GitLab / Dooray / Observability API
```

Claude Code는 MCP Server를 연결해 tool을 사용할 수 있고, stdio 기반 MCP Server도 command/args로 실행하도록 지원합니다.  따라서 내부 CLI를 MCP Server의 실행 엔진으로 쓰는 것은 MCP 사용 방식과 충돌하지 않습니다.[^3_1]

## CLI 중심이 특히 맞는 이유

이미 Claude Code가 CLI를 잘 다룬다면 CLI는 다음 장점을 갖습니다.

- `--help`로 명령·옵션·서브커맨드를 탐색할 수 있음
- 사람이 재현 가능한 실행 경로를 그대로 AI도 사용
- 장애 대응 절차를 shell 명령으로 문서화하고 검증 가능
- `--dry-run`, `--yes`, `--format json`, `--non-interactive` 같은 운영 제어를 제공하기 쉬움
- MCP 없이도 Claude Code가 로컬 환경에서 바로 실행 가능
- Kubernetes context, cloud credential, VPN, SSH agent 같은 로컬 실행 권한을 활용 가능

즉 CLI를 **운영 자동화 capability의 표준 인터페이스**로 정하면, MCP Server는 그 CLI를 LLM 친화적인 tool 계약으로 감싸는 adapter가 됩니다.

```text
CLI = 실행 capability의 표준 진입점
MCP = AI tool protocol adapter
```


## 그래도 Service는 필요한가

**필수는 아닙니다.** CLI가 내부적으로 이미 잘 구조화되어 있고, 각 command handler가 SDK/client를 호출하며 테스트 가능하다면 당장은 Service를 추가하지 않아도 됩니다.

다만 기능이 늘어나면 Service를 두는 쪽이 유리합니다. 이때 Service는 MCP를 위해 만드는 레이어가 아니라, CLI command와 MCP tool이 공유해야 하는 **도메인 use case**를 추출하는 레이어입니다.

```text
초기 단계

gitlab-mcp-server
  └─ incident gitlab mr create --format json
       └─ GitLab SDK
```

```text
성장 단계

gitlab-mcp-server ─┐
                   ├─ GitLabService ─ GitLab SDK
gitlab-cli ────────┘
```

즉 현실적인 진화 경로는 아래와 같습니다.

1. **현재:** MCP Server → CLI subprocess
2. **안정화:** CLI의 성공 출력과 오류 계약을 고정
3. **복잡도 증가:** 반복되는 핵심 command logic을 Service로 추출
4. **최종:** CLI → Service, MCP → Service로 전환하거나, MCP가 계속 CLI를 호출하도록 유지

4번의 선택은 절대적인 정답이 아닙니다. CLI가 조직의 표준 execution boundary라면, Service를 도입한 뒤에도 MCP → CLI 경로를 유지할 수 있습니다.

## MCP가 제공하는 추가 가치

MCP는 `--help`보다 더 엄격한 계약을 제공합니다. MCP tool은 `inputSchema`로 허용 인자를 선언하고, 선택적인 `outputSchema`로 구조화된 결과를 정의할 수 있습니다.  Claude Code는 연결된 MCP Server의 tool 목록을 인식하고 사용할 수 있습니다.[^3_2][^3_1]

따라서 같은 기능을 다음처럼 분리하는 것이 좋습니다.

```text
CLI:
  incident gitlab mr create \
    --project platform/api \
    --source fix/payment-timeout \
    --target main \
    --title "fix: payment timeout" \
    --format json

MCP tool:
  gitlab_create_merge_request(
    project,
    source_branch,
    target_branch,
    title,
    description,
    draft
  )
```

MCP tool 내부에서는 CLI를 호출하되, 호출 전 input schema를 검증하고, 호출 후 JSON을 파싱해서 tool output schema에 맞는 결과로 반환합니다.

```text
Claude Code
  → MCP inputSchema 검증
  → MCP Server
  → CLI --format json --non-interactive
  → JSON 결과 파싱·검증
  → MCP outputSchema 결과 반환
```

이 구조는 CLI의 강점과 MCP의 강점을 모두 가져갑니다.

## CLI 계약은 엄격하게

MCP가 CLI를 안정적으로 의존하려면, CLI를 “사람이 보는 콘솔 도구”가 아니라 **버전 관리되는 프로그램 API**처럼 운영해야 합니다.

- 모든 자동화 대상 command에 `--format json` 제공
- stdout에는 성공 결과 JSON만 출력
- stderr에는 로그·진행 상태·오류 설명만 출력
- exit code를 일관되게 정의
- 대화형 입력을 없애거나 `--non-interactive`로 차단
- 파괴적 작업에는 `--dry-run`, `--yes`, `--request-id` 제공
- 명령·JSON schema의 호환성 정책과 버전 관리
- 토큰·비밀번호·개인정보를 옵션 값이나 로그에 노출하지 않음
- shell string 조합 대신 argument array로 실행하여 injection 방지
- MCP Server에서 실행 가능한 command/subcommand를 allowlist로 제한

예를 들면 다음과 같은 결과는 MCP가 소비하기 좋습니다.

```json
{
  "ok": true,
  "data": {
    "merge_request_id": 481,
    "url": "https://gitlab.example.com/platform/api/-/merge_requests/481",
    "state": "opened"
  },
  "request_id": "inc-2026-001-01"
}
```

반대로 사람이 읽기 좋은 표 형식, 진행바, ANSI 색상, 여러 줄 로그가 stdout에 섞이면 MCP adapter가 취약해집니다.

## 추천 구조

당신의 전제를 반영하면 다음 구조가 가장 실용적입니다.

```text
                         ┌─────────────────────┐
                         │ Claude Code         │
                         └───────┬─────────────┘
                                 │
              ┌──────────────────┴──────────────────┐
              │                                     │
              v                                     v
      직접 CLI 실행                           MCP Tool 호출
              │                                     │
              │                             ┌───────v──────────┐
              │                             │ MCP Server         │
              │                             │ schema/auth/audit  │
              │                             └───────┬──────────┘
              │                                     │
              └───────────────────┬─────────────────┘
                                  v
                 ┌────────────────────────────────┐
                 │ incident CLI                   │
                 │ --help / --format json         │
                 │ --dry-run / --non-interactive  │
                 └───────────────┬────────────────┘
                                 v
                      SDK / API clients
                                 │
                    GitLab / Dooray / Grafana
```

여기서는 **CLI가 capability provider**, MCP Server는 **typed AI adapter**입니다. Service는 나중에 CLI 내부의 command logic이 복잡해지고 재사용·테스트·트랜잭션 조합이 어려워질 때 추출하면 됩니다.

따라서 지금의 방향은 이렇게 정리할 수 있습니다: **Claude Code가 CLI를 직접 사용하는 환경이라면 MCP Server가 CLI에 의존하는 구조는 유효하다. 단, CLI를 사람이 보는 출력 도구가 아니라 JSON 기반의 안정적인 automation API로 설계해야 한다.**
<span style="display:none">[^3_10][^3_11][^3_12][^3_13][^3_14][^3_15][^3_3][^3_4][^3_5][^3_6][^3_7][^3_8][^3_9]</span>

<div align="center">⁂</div>

[^3_1]: https://code.claude.com/docs/en/mcp

[^3_2]: https://modelcontextprotocol.io/specification/2025-11-25/server/tools

[^3_3]: https://sko.kr/en/blog/json-schema-for-mcp

[^3_4]: https://code.claude.com/docs/en/cli-reference

[^3_5]: https://code.claude.com/docs/ko/cli-reference

[^3_6]: https://ai-sdk.dev/docs/ai-sdk-core/mcp-tools

[^3_7]: https://github.com/auchenberg/claude-code-mcp

[^3_8]: https://hexdocs.pm/mcp_server/structures.html

[^3_9]: https://code.claude.com/docs/en/agent-sdk/mcp

[^3_10]: https://code.claude.com/docs/de/mcp

[^3_11]: https://github.com/modelcontextprotocol/modelcontextprotocol/blob/b98f9805e963af7f67f158bdfa760078be4675a3/schema/2025-06-18/schema.ts

[^3_12]: https://code.claude.com/docs/fr/mcp

[^3_13]: https://github.com/modelcontextprotocol/modelcontextprotocol/pull/356

[^3_14]: https://code.claude.com/docs/ja/mcp

[^3_15]: https://code.claude.com/docs/en/commands


---

# 새로운 질문이다.

웹훅은 mcp server 로 두지말고 호스트 앞에 둬야한다고 했다.

나는 dooray 웹훅 gitlab 웹훅, 그라파나 웹훅, 디비 폴링 기능도 mcp server 로 만들었다.

이건 안티패턴인건가? mcp server 가 아니라 서버 호스트로 두고 mcp 호스트에 같이 구동해야하나? 어떻게 생각하나?

**안티패턴은 아닙니다.** 다만 Dooray·GitLab·Grafana webhook과 DB polling을 MCP Server에 넣는다면, 그 MCP Server는 단순 capability provider가 아니라 **항상 실행되는 Integration/Event Worker** 역할까지 겸하게 됩니다. 그 책임을 의도적으로 운영할 수 있다면 유효한 구조입니다.

웹훅은 외부 시스템이 이벤트 발생 시 등록된 URL로 HTTP 요청을 보내는 push 기반 통합 방식입니다.  MCP Server는 로컬 subprocess, 원격 HTTP/HTTPS, 또는 MCP gateway 형태로 호스팅할 수 있으므로, 상시 HTTP endpoint를 가진 MCP Server 자체가 기술적으로 부적절한 것은 아닙니다.[^4_1][^4_2]

## 판단 기준

중요한 질문은 “웹훅이 MCP Server에 있으면 안 되는가?”가 아니라 다음입니다.

> **이벤트 수신·저장·중복 제거·재시도·workflow 시작이 해당 도메인 MCP Server의 책임인가, 아니면 중앙 Incident Host의 책임인가?**

두 설계 모두 가능합니다.


| 구조 | 적합한 경우 | 주의점 |
| :-- | :-- | :-- |
| `Webhook → 도메인 MCP Server` | GitLab/Dooray 이벤트가 각 도메인 내부에서 독립 처리됨 | MCP Server가 상시 서버·worker·queue 책임까지 가짐 |
| `Webhook → Incident Host → MCP Server` | 여러 소스 이벤트를 하나의 incident/workflow로 상관관계 분석 | Host가 커질 수 있음 |
| `Webhook → Event Ingress → Queue → Worker/MCP` | 규모·신뢰성·재처리 요구가 큼 | 구성 요소와 운영 복잡도 증가 |

## 현재 설계가 맞는 경우

아래처럼 MCP Server마다 자체 이벤트 lifecycle이 명확하면, webhook과 polling을 함께 둬도 자연스럽습니다.

```text
gitlab-mcp-server
  ├─ MCP tools
  │  ├─ get_pipeline
  │  ├─ get_failed_job_log
  │  └─ create_merge_request
  │
  ├─ GitLab webhook ingress
  │  └─ merge_request / pipeline / push event
  │
  └─ GitLab polling worker
     └─ pipeline 상태 동기화
```

```text
dooray-mcp-server
  ├─ MCP tools
  │  ├─ create_task
  │  └─ post_message
  │
  ├─ Dooray webhook ingress
  │  └─ task / message event
  │
  └─ Dooray polling worker
     └─ webhook 누락·상태 동기화
```

이 경우 각 서버는 “GitLab integration service”, “Dooray integration service”이며, MCP는 그 서비스가 제공하는 인터페이스 중 하나입니다.

```text
GitLab ─ webhook ──> GitLab Integration / MCP Server
Claude Code ─ MCP ─> GitLab Integration / MCP Server
```

이렇게 보면 MCP Server가 webhook을 받는 것은 잘못이 아닙니다. 다만 모듈 명칭과 책임을 실제 역할에 맞춰야 합니다.

```text
gitlab-mcp-server
```

보다 다음 같은 이름이 더 정확할 수 있습니다.

```text
gitlab-integration-service
  ├─ webhook ingress
  ├─ polling worker
  ├─ outbound GitLab client
  └─ MCP endpoint
```


## 분리해야 하는 경우

반면 Grafana, GitLab, Dooray, DB polling 이벤트가 모두 “하나의 incident”를 만들고 같은 workflow로 흘러가야 한다면, 각 MCP Server가 webhook을 직접 처리한 뒤 각자 판단하는 방식은 분산된 workflow가 되기 쉽습니다.

예를 들어 다음 이벤트들이 같은 사고를 의미할 수 있습니다.

```text
Grafana: API 5xx 급증
GitLab: production deploy 완료
DB polling: error row 급증
Dooray: 온콜 담당자가 incident task 생성
```

이 이벤트들을 다음처럼 하나의 correlation key와 상태 머신으로 묶어야 한다면 중앙 Host/Ingress가 유리합니다.

```text
Grafana / GitLab / Dooray / DB Polling
                    │
                    v
       incident-event-ingress / incident-host
                    │
     validate → normalize → persist → dedup
          → correlate → queue → workflow
                    │
          ┌─────────┼──────────┐
          v         v          v
     Observability GitLab     Dooray
      MCP Server   MCP Server MCP Server
```

이 경우 Host는 GitLab API·Dooray API 구현을 갖지 않고, **이벤트의 전체 lifecycle과 cross-domain workflow**만 책임집니다.

## 추천: Ingress와 Capability 분리

당신의 요구를 고려하면 가장 균형 좋은 구조는 다음입니다.

```text
                     ┌───────────────────┐
                     │ Incident Host     │
                     │ / Event Ingress   │
                     │                   │
Grafana webhook ────>│ POST /webhook/... │
GitLab webhook ─────>│ validate          │
Dooray webhook ─────>│ normalize         │
DB poller ──────────>│ dedup             │
                     │ persist / enqueue │
                     └─────────┬─────────┘
                               │
                    event / workflow command
                               │
            ┌──────────────────┼──────────────────┐
            v                  v                  v
  observability-mcp      gitlab-mcp          dooray-mcp
  query / analyze        action tools        action tools
```

여기서 DB polling은 HTTP webhook과 성격이 다르지만, 최종적으로는 동일한 정규화 이벤트 모델에 넣으면 됩니다.

```text
WebhookEvent:
  source = grafana | gitlab | dooray
  source_event_id = ...
  occurred_at = ...
  payload = ...

PolledEvent:
  source = database
  cursor = ...
  detected_at = ...
  payload = ...
```

Host는 이들을 공통 `IncidentEvent`로 바꿉니다.

```text
IncidentEvent:
  event_id
  source
  event_type
  occurred_at
  correlation_key
  severity
  raw_payload_ref
  idempotency_key
```

웹훅 수신에서는 서명 검증, 빠른 응답, 재시도·중복 수신을 고려한 멱등성 처리가 특히 중요합니다.[^4_3]

## 함께 구동할지

“Host에 같이 구동”은 배포 방식과 논리적 경계를 구분해서 판단하면 됩니다.

### 초기 단계: 같은 프로세스도 가능

규모가 작다면 `go-incident-host` 프로세스 안에서 ingress handler, DB polling worker, MCP client를 같이 띄워도 됩니다.

```text
go-incident-host
  ├─ HTTP webhook handlers
  ├─ DB polling worker
  ├─ queue worker
  ├─ incident state store
  └─ MCP clients
```

이는 배포가 단순하고 디버깅도 쉽습니다.

### 운영 단계: 프로세스 분리 권장

신뢰성, 스케일, 권한, 장애 격리가 필요하면 논리적 책임에 따라 분리합니다.

```text
incident-ingress
  └─ webhook validate / persist / enqueue

incident-worker
  └─ poll / correlate / workflow / retry

gitlab-integration-service
  └─ GitLab MCP endpoint / GitLab action

dooray-integration-service
  └─ Dooray MCP endpoint / Dooray action
```

여기서 `incident-ingress`와 `incident-worker`는 같은 코드베이스·같은 배포 단위로 시작한 뒤 나중에 분리해도 됩니다.

## 실용적인 결론

당신이 만든 MCP Server에 webhook과 polling이 있는 구조는 **그 자체로 안티패턴이 아닙니다.** 다만 아래 둘 중 어느 역할인지 명확히 해야 합니다.

- **도메인 이벤트를 독립적으로 처리하는 Integration Service**라면: webhook/polling을 각 MCP Server에 두어도 좋습니다. 이때 MCP Server는 부가 인터페이스이며, 서비스 이름과 운영 책임을 명확히 하세요.
- **여러 소스에서 발생한 사건을 하나의 incident workflow로 묶는 시스템**이라면: webhook과 polling 결과는 중앙 Incident Host/Event Ingress로 모으고, MCP Server는 조회·조치 capability에 집중시키는 편이 더 유지보수하기 좋습니다.

제안한 Grafana·GitLab·Dooray·DB polling 구성을 보면 후자, 즉 **중앙 Incident Host가 이벤트를 수신·정규화·상관분석하고 MCP Server가 도메인별 조회/조치를 수행하는 구조**를 기본안으로 권합니다.
<span style="display:none">[^4_10][^4_11][^4_12][^4_13][^4_14][^4_15][^4_4][^4_5][^4_6][^4_7][^4_8][^4_9]</span>

<div align="center">⁂</div>

[^4_1]: https://docs.aws.amazon.com/ko_kr/prescriptive-guidance/latest/mcp-strategies/mcp-hosting-strategy.html

[^4_2]: https://velog.io/@wjdghks963/Webhook-개념

[^4_3]: https://itsang.tistory.com/entry/웹훅-지옥-탈출-재시도와-멱등성-설계-노트

[^4_4]: https://didit.me/ko/blog/high-velocity-webhooks-ptbr/

[^4_5]: https://didit.me/ko/blog/webhook-security-patterns/

[^4_6]: https://apidog.com/kr/blog/comprehensive-guide-to-webhooks-and-eda-2/

[^4_7]: https://blog.dudaji.com/oebu-peulraespom-tonghabyi-bogjabdoreul-gyeogrihaneun-webhug-beurisji-seolgye/

[^4_8]: https://appmaster.io/ko/blog/webhug-tonghab-dibeoging-seomyeong-jaesido-jaesaeng-ibenteu-rogeu

[^4_9]: https://solapi.com/developers/api/webhook

[^4_10]: https://jinwookoh.tistory.com/245

[^4_11]: https://www.youtube.com/watch?v=_JKbckt0WvU

[^4_12]: https://developers.xsolla.com/ko/webhooks/section/faq/https

[^4_13]: https://github.com/modelcontextprotocol/modelcontextprotocol/discussions/523

[^4_14]: https://developers.kakao.com/docs/latest/ko/getting-started/callback

[^4_15]: https://kim-gpt.tistory.com/entry/Webhook
