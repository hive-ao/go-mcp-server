# 아이디어 백로그

당장 결론이 안 난 논의나 보류된 아이디어를 기록한다. 채택된 결정 사항은 `docs/design.md`/`docs/event-mcp-design.md`로, 진행 중인 작업은 `docs/work-YYYYMMDD.md`로 옮긴다.

---

## 이벤트 수집 서비스(webhook/poll) 구조 재검토 + CLI-MCP 의존 관계 점검 (2026-07-11 논의, 진행 중)

### 배경

`docs/q.md`(Perplexity 아이데이션)가 제안한 `SDK → Service → MCP Server/CLI → Host` 계층과, `go-mcp-server`가 실제로 구현한 구조(`gitlab-mcp`/`dooray-mcp`는 CLI subprocess 어댑터, `mariadb-poll-mcp`/`gitlab-webhook-mcp`/`dooray-webhook-mcp`는 상시 daemon)가 얼마나 일치하는지, 어긋나는 지점이 있다면 왜인지를 점검하기 위해 시작한 논의. 아래 저장소 5개의 실제 코드·설계문서를 근거로 삼았다.

- `go-claude-cli` — claude-cli(워커). Nexus/Hive(호스트 역할)는 `docs/worker.md`에 개념만 있고 미구현(`docs/design.md` §4 확인).
- `go-mcp-server` — 이 저장소. `gitlab-mcp`/`dooray-mcp`(stdio, CLI subprocess) + `mariadb-poll-mcp`/`gitlab-webhook-mcp`/`dooray-webhook-mcp`(Streamable HTTP daemon, `pkg/eventmcp`).
- `go-dooray-cli`/`go-gitlab-cli` — CLI. `internal/cli`가 SDK를 직접 호출(Service 레이어 없음).
- `go-integrations-sdk` — `pkg/dooray`/`pkg/gitlab`/`pkg/grafana`. API client + 웹훅 payload 파싱만 제공, HTTP 서버 없음.

---

### 논의 1: 웹훅/폴링/스케줄러가 MCP server 프로세스 안에 있어도 되는가

#### 원 질문

`q.md` 마지막 절이 "웹훅은 MCP server가 아니라 Incident Host 앞에 둬야 한다"는 취지의 답변을 냈는데, 실제로 `go-mcp-server`는 웹훅(`gitlab-webhook-mcp`/`dooray-webhook-mcp`)과 폴링(`mariadb-poll-mcp`)을 전부 MCP server(`pkg/eventmcp`)로 구현했다. 이게 안티패턴인지, Host 레벨로 올려야 하는지.

#### 1차 검토 (Host 존재 여부 기준)

`event-mcp-design.md`가 이미 "도메인별 독립 Integration Service"(현재 채택) vs "중앙 Incident Host로 상관분석" 두 갈래를 검토하고 전자를 택했다는 사실을 확인. 5개 저장소 어디에도 실제 Host 프로세스는 없음(Nexus/Hive는 미구현). → 1차 결론: Host가 아직 없다는 사실 자체가 문제는 아니고, cross-domain correlation 요구가 실제로 생기기 전까지는 지금 구조가 과설계가 아니다.

**사용자 재질문**: "Host 존재 여부와 무관하게, 웹훅/폴링을 MCP server로 구현하는 것 자체가 유효한 선택인지"를 물은 것 → 질문을 잘못 좁혀서 들었다는 지적을 받고 재검토.

#### 재검토: MCP 프로토콜 성격 vs 인제스천 작업 성격

- MCP tool 모델은 client가 필요할 때 pull로 호출하는 RPC(스키마 검증, 구조화 응답)다.
- 웹훅 수신(push, 외부가 아무 때나 보냄)과 폴링(client와 무관하게 스스로 도는 타이머)은 "누가 요청했는가"라는 개념이 아예 없는 순수 인제스천 작업이다.
- 실제로 MCP다운 부분은 `list_events`/`get_status`/`wait_for_event` 세 tool뿐이고, 이건 사실상 REST API 3개를 MCP tool 옷을 입힌 것에 가깝다. 웹훅 리시버·스케줄러·bbolt 저장소는 MCP를 몰라도 되는 순수 인프라 코드(실제로 `pkg/eventmcp` 내부에서 `store`/`scheduler`/`webhookhttp`가 `server`와 별도 패키지로 이미 분리돼 있음).
- 이 관점에서는 "웹훅/폴링을 MCP server 안에 둔 것"이 이상적 설계라기보다 "지금 유일한 소비자가 MCP client(LLM)뿐이라서 어댑터를 생략한 실용적 지름길"이라는 평가를 냄.

**사용자 정정**: 이건 지름길이 아니라 **의도한 설계**다 — "우리는 MCP를 위해 개발하고 있고, 웹훅/폴링이 유입되면 그걸 client(=MCP host)에게 서버가 내려주길 원해서 이렇게 결정한 것"이라는 목적을 명시. 다만 어떤 액터(`q.md`의 Perplexity 답변)가 "이 방향이 유효하지 않다"고 했으니, **현 시점에 웹훅/폴링/스케줄러가 MCP server에 있으면 구체적으로 뭐가 문제가 되는지**를 물음 → 이게 이 논의의 진짜 질문.

#### 구체적 리스크 4가지 (최초 제시)

| # | 리스크 | 근거 |
|---|---|---|
| 1 | 이중화/스케일아웃 시 `wait_for_event` 붕괴 | `Notifier`가 프로세스 내부 채널이라 인스턴스 여러 개를 띄우면 이벤트 로그·notifier가 인스턴스마다 분리됨. `event-mcp-design.md` "현재 구현 한계"에 이미 기록된 항목. |
| 2 | 신뢰 경계가 다른 트래픽(웹훅 발신자 vs MCP client)이 같은 프로세스·포트를 공유 | 최초엔 "웹훅 발신자는 외부(인터넷), MCP client는 내부"라는 전제로 제시 |
| 3 | 가용성이 서로에게 전이(coupling) | MCP tool 스키마 변경 재배포가 웹훅 리시버도 같이 내림. 반대로 웹훅 파싱 버그 긴급수정이 Claude Code가 물고 있는 MCP 세션도 끊음. |
| 4 | 트래픽 패턴 혼재로 용량 설계가 애매해짐 | 웹훅/폴링(짧고 빈번) vs `wait_for_event`(길게 물고 있는 blocking call)가 같은 리스너·프로세스 리소스를 공유 |

#### 사용자 피드백 → #2 정정

실제 배포 환경은 **AWS 비공개 호스트 + 허용된 서버(회사망)만 접근 가능**이라는 사실 확인. → "웹훅 발신자가 외부(공개 인터넷)"라는 전제가 틀렸음을 인정하고 서비스별로 재검토:

| 서비스 | #2(신뢰 경계 혼재) 적용 여부 |
|---|---|
| `gitlab-webhook-mcp` | **철회** — GitLab(`gitlab.frefins.link`)이 사내 self-hosted라 웹훅 발신자와 MCP client(Claude Code)가 이미 같은 신뢰 경계(회사망) 안에 있음 |
| `dooray-webhook-mcp` | **미확정, 열린 질문** — Dooray는 외부 SaaS(NHN Dooray)라 어떤 경로로든(SG의 Dooray IP 허용 룰, 별도 public 경유지 등) 비공개 호스트에 진입할 구멍이 필요함. 그 구멍의 정확한 형태가 리스크를 좌우함. **사용자가 "생각 못 했다"고 인정, 인프라 쪽에서 별도로 검토하기로 함.** |
| `mariadb-poll-mcp` | **해당 없음** — 능동 폴링이라 애초에 외부 발신자·inbound 트래픽이 없음 |

이 단계에서 논의를 실수로 Dooray 하나로 좁혀버림 — **사용자가 "Dooray만 야기한 게 아니라 전체 설계를 야기했다"고 지적, 전체 관점으로 재정리함.**

#### 최종 정리 매트릭스 (3서비스 × 4근거)

| 근거 | `gitlab-webhook-mcp` | `dooray-webhook-mcp` | `mariadb-poll-mcp` |
|---|---|---|---|
| #1 이중화 시 `wait_for_event` 붕괴 | 적용됨 | 적용됨 | 적용됨 |
| #2 신뢰 경계 혼재 | 철회(이미 같은 망) | **열린 질문**(Dooray 진입 경로 확인 필요) | 해당 없음(inbound 자체가 없음) |
| #3 가용성 전이(재배포 반경 공유) | 적용됨 | 적용됨 | 적용됨 |
| #4 트래픽 패턴 혼재 | 적용됨 | 적용됨 | 부분 적용(폴링은 inbound 요청은 아니지만 `wait_for_event`와 프로세스 리소스는 공유) |

**핵심 재확인**: #2(네트워크 노출)는 애초에 이 논의의 핵심 근거가 아니었다 — 사내망/AWS 비공개 여부와 무관하게, **#1·#3·#4는 "상태를 가진 상시 인제스천 작업과 MCP 프로토콜 서빙을 한 프로세스에 묶었다"는 사실 자체**에서 나오는 문제라 세 서비스 전부에 그대로 남는다.

#### 현재 결론

- 로컬 MVP·저 트래픽 단계에서는 #1·#3·#4 전부 **잠재적**이라 지금 당장 쪼갤 필요는 없다.
- `pkg/eventmcp`가 이미 `store`/`scheduler`/`webhookhttp`(인제스천)와 `server`(MCP 프로토콜 wiring)를 별도 패키지로 분리해뒀기 때문에, 나중에 쪼개기로 결정해도 재작성 비용은 크지 않다 — 바이너리 진입점만 나누면 됨.
- **트리거 조건**(아래 중 하나라도 현실화되면 세 서비스를 한꺼번에 재검토):
  - 이중화/HA 요구가 생김 (#1)
  - 실제 상주 배포(systemd/CI/Docker)로 전환하며 재배포 빈도·독립성이 문제가 됨 (#3)
  - 웹훅/폴링 트래픽 볼륨이 늘어 `wait_for_event`용 리소스와 경합함 (#4)

#### 열린 질문 (사용자가 확인 후 이어서 논의)

- **Dooray 웹훅이 비공개 AWS 호스트로 실제 어떻게 진입하는지** — SG에 Dooray 쪽 IP를 허용하는 별도 룰이 있는지, 아니면 public 경유지(API Gateway 등)를 거쳐 내부로 전달되는 구조인지. 이 답에 따라 `dooray-webhook-mcp`만 별도 노출 정책이 필요한지, 아니면 지금처럼 같은 프로세스에 둬도 되는지가 갈림.

---

### 논의 2: CLI와 MCP server가 공통 Service를 의존해야 하는가

#### 원 질문

`q.md`가 제안한 `SDK → Service → MCP Server/CLI` 계층에서 "Service"가 실제로 필요한지, 아니면 지금처럼 MCP가 CLI를 subprocess로 감싸는 구조를 유지해도 되는지.

#### 실제 의존 그래프 확인 결과

```
go-integrations-sdk (SDK)
    ↑ import
go-gitlab-cli / go-dooray-cli (internal/cli가 SDK를 직접 호출 — Service 레이어 없음)
    ↑ subprocess exec (pkg/climcp, --agent --json)
gitlab-mcp / dooray-mcp (MCP server)
```

- `go-gitlab-cli/docs/design.md`: 2026-07-09에 `internal/api`를 SDK(`go-integrations-sdk/pkg/gitlab`)로 이미 전환 완료. CLI의 `--agent --json` 출력이 `{status, data, error}` 구조화 봉투라 `climcp`가 자유 텍스트가 아니라 타입 있는 JSON을 파싱함.
- `gitlab-webhook-mcp`/`dooray-webhook-mcp`/`mariadb-poll-mcp`는 CLI를 거치지 않고 SDK(또는 `xanzy/go-gitlab`)를 직접 호출 — "웹훅 수신"·"DB 폴링"은 애초에 대응하는 CLI 명령이 없는 이벤트 수집 작업이라 자연스러운 차이.

#### 결론

- **Service 레이어 도입은 지금 불필요.** CLI(`--agent --json`)가 이미 안정된 타입 계약을 제공해 climcp가 구조화 파싱을 하고, CLI 프로세스 spawn 비용도 세션당 1회라 핫패스가 아니다.
- 두 가지 패턴이 공존하는 게 자연스럽다: **action류(사람도 칠 수 있는 명령)는 SDK→CLI→MCP subprocess**, **이벤트 수집(대응하는 CLI 명령이 없음)은 SDK→MCP 직접 호출**.
- **재검토 트리거**: CLI를 거칠 수 없는 제3의 소비자가 생기거나, CLI subprocess spawn 비용이 실제로 문제가 되는 시점.

---

---

### 논의 3: 넥서스/하이브가 존재한다고 가정할 때 웹훅·폴링을 어디에 둘 것인가 (2026-07-11, 논의 1의 결론을 뒤집음)

#### 배경

논의 1의 결론(웹훅/폴링을 MCP server로 두는 현재 구조를 유지하고, HA·재배포·트래픽 혼재 문제가 실제로 생길 때만 재검토)은 **"소비자가 MCP client(LLM)"라는 전제** 위에 서 있었다. 그런데 실제 목표 시나리오(두레이 업무 등록 → 자동으로 브랜치/코드/PR/댓글까지 처리하는 워크플로우)를 구체화하면서, 진짜 소비자가 누구인지가 명확해졌다 — 이 전제 자체를 재검토해야 했다.

#### 질문

넥서스(관찰·판단·지시하는 MCP Host) 또는 하이브(워커 세션 관리하는 MCP Server)가 존재한다고 가정할 때, 웹훅·폴링·스케줄러를:
- **(A)** 지금처럼 별도 MCP server로 두고 넥서스/하이브가 MCP client로 소비하는가
- **(B)** MCP server가 아니라 Service 패키지로 만들고, 넥서스가 그 패키지를 직접 의존(import)해서 자기 프로세스 안에서 실행하는가 — 이 경우 넥서스 자신이 웹훅을 받는 서버 호스트가 됨

#### 하이브는 제외

`worker.md`의 역할 정의상 하이브는 "세션 관리"(워커 생성/제어)이고, 넥서스가 "관찰·판단·지시"다. 이벤트를 지켜보는 건 정의상 관찰이라 넥서스 책임이지 하이브 책임이 아니다.

#### A vs B 판단

CLI-Service 논의(논의 2)와 같은 논리를 대입: **MCP는 "우리가 코드를 직접 넣을 수 없는 외부 client"를 위한 프로토콜 어댑터**다. Claude Code는 정확히 그런 존재(닫힌 바이너리, stdio로만 접근)라서 `gitlab-mcp`가 CLI를 MCP로 감싸는 게 정당했다.

넥서스는 다르다 — 우리가 직접 만드는 프로세스다. 넥서스 안에 이미 "지켜보고 판단하는" 루프를 구현할 것이므로, 그 루프가 이벤트를 읽는 데 MCP 프로토콜(JSON-RPC, 세션 협상, tool schema 검증)을 거칠 이유가 없다 — 같은 프로세스 안이면 함수 호출/채널이면 충분하다.

**→ (B) 채택.** 웹훅 수신·폴링·저장은 Service 패키지로 만들고, 넥서스가 직접 의존해서 자기 프로세스 기동 시 내부에서 실행한다. 넥서스 자신이 "웹훅을 받는 서버 호스트"가 된다.

#### 기존 구현(`pkg/eventmcp`, 3개 webhook/poll 서비스)은 어떻게 되나

**"유지하고 넥서스용을 추가로 만든다"가 아니다.** 웹훅은 소스당 캐노니컬 수신자가 하나여야 한다 — 기존 서비스를 독립 프로세스로 계속 띄운 채 넥서스도 같은 패키지로 별도 수신자를 만들면, 웹훅 등록을 두 곳에 해야 하고 bbolt store가 두 벌로 갈라져 상태가 어긋난다.

**→ 이관(흡수)이 맞다.** `pkg/eventmcp`의 `store`/`scheduler`/`webhookhttp`(순수 로직) 알맹이를 넥서스가 그대로 가져다 쓰고, 지금의 독립 배포 바이너리 형태(`gitlab-webhook-mcp`/`dooray-webhook-mcp`/`mariadb-poll-mcp`)는 넥서스 프로세스 안으로 흡수된다. `server`(MCP tool 노출) 부분은 폐기하거나, 넥서스 말고 다른 외부 client가 실제로 생기면 그때 넥서스 프로세스 위에 선택적으로 얹는다(지금은 그 소비자가 없음).

#### 저장소 배치 — go-mcp-server에서 뺄 것인가

**뺀다. 다만 "패키지가 새 집이 필요해서"가 아니라 "넥서스 자체가 새 프로젝트로 필요해서, 그 안으로 흡수되는 것"이다.**

- `go-mcp-server/docs/design.md`가 이미 이 저장소의 목적을 "여러 **MCP 서버**를 관리"로 명시했다. 넥서스는 MCP server가 아니라 MCP Host(client)라 이 저장소 헌장과 안 맞는다.
- 그렇다고 별도 공유 라이브러리 저장소(`go-integrations-sdk`처럼)로 뺄 필요도 없다 — `go-integrations-sdk`가 별도 저장소인 이유는 소비자가 2개 이상(go-dooray-cli + go-dooray-hub)이기 때문이었다(`go-integrations-sdk/docs/design.md` 비자명한 설계 결정 참고). 지금 이 로직의 소비자는 넥서스 하나뿐 — 소비자 하나짜리를 공유 저장소로 빼는 건 과설계.
- **결론**: 넥서스가 새 프로젝트로 만들어지면(현재 `go-claude-cli`엔 Worker만 있고 넥서스/하이브는 어디에도 없음), `store`/`scheduler`/`webhookhttp`는 그 저장소의 `internal/` 패키지로 이관된다 — 공유 라이브러리가 아니라 넥서스 전용 내부 로직으로.
- `go-mcp-server`에는 `pkg/climcp` + `gitlab-mcp`/`dooray-mcp`만 남는다 — Claude Code(진짜 외부의 닫힌 client)를 위한 것이라 이 논의와 무관하게 그대로 유효.
- `mariadb-poll-mcp`/`gitlab-webhook-mcp`/`dooray-webhook-mcp` 3개 서비스는 넥서스 프로젝트가 만들어지는 시점에 그쪽으로 이관되고, `go-mcp-server`에서는 빠진다.
- **지금 당장 실행할 일은 아니다** — 넥서스 프로젝트가 실제로 착수될 때 진행할 이관 작업이다.

---

### 전체 결론 요약 (2026-07-11 기준, 논의 3으로 갱신)

1. **논의 1의 결론은 폐기한다.** "웹훅/폴링을 MCP server로 유지하고 트리거 조건이 오면 재검토"는 소비자가 MCP client(LLM)라는 잘못된 전제 위에 있었다. 실제 1차 소비자는 넥서스이고, 넥서스는 우리가 직접 만드는 프로세스라 MCP 프로토콜을 거칠 이유가 없다.
2. **웹훅/폴링/스케줄러는 MCP server가 아니라 넥서스 프로젝트의 내부 Service 패키지로 간다.** 하이브는 이 역할과 무관(세션 관리가 하이브의 책임, 관찰은 넥서스 책임).
3. 기존 `pkg/eventmcp`의 로직 알맹이(`store`/`scheduler`/`webhookhttp`)는 버리는 게 아니라 **넥서스 프로젝트로 이관**된다. `server`(MCP wiring)는 넥서스 외 다른 외부 client가 실제로 생길 때만 선택적으로 부활시킨다.
4. `go-mcp-server`는 이 이관 이후 `pkg/climcp` + `gitlab-mcp`/`dooray-mcp`(Claude Code용 stdio MCP 서버)만 남는다 — 이 저장소의 헌장("MCP 서버 모노레포")과 정확히 일치하는 범위로 좁혀진다.
5. Host(넥서스/하이브)는 아직 어느 저장소에도 없다 — 이번 논의는 넥서스가 새 프로젝트로 착수될 때를 대비한 **방향성 결정**이며, 지금 당장 이관을 실행하지는 않는다.
6. CLI-MCP 간 공통 Service 레이어는 지금 불필요 — 현재 구조(SDK→CLI→MCP subprocess / SDK→MCP 직접)가 `q.md`의 최종 결론과 일치한다. (논의 2, 변경 없음)
7. **미해결**: Dooray 웹훅이 비공개 AWS 호스트로 진입하는 실제 경로 확인 필요. 넥서스가 이 수신을 흡수하게 되면 이 질문은 넥서스 프로젝트의 배치 문제로 그대로 옮겨간다.

---

### 논의 3 결론 정정 (2026-07-11, `go-nexus` 저장소 착수 후 뒤집힘)

논의 3의 "웹훅/폴링을 MCP server가 아니라 넥서스 프로젝트의 내부 Service 패키지로 이관한다"(위 요약 2·3·4번)는 **`go-nexus` 프로젝트를 실제로 시작하면서 다시 뒤집혔다.** 최신 결론과 그 근거는 `go-nexus/docs/design.md`("이벤트 인입 방식 — 결론" 절)에 있다. 요지만 남긴다:

- 논의 3은 "넥서스가 MCP 프로토콜 없이 직접 소비해도 된다"(프로토콜 선택 문제)와 "그러니 코드를 넥서스로 이관해야 한다"(프로세스/레포 배치 문제)를 혼동했다. 전자는 맞지만 후자로 이어지지 않는다.
- `gitlab-webhook-mcp`/`dooray-webhook-mcp`/`mariadb-poll-mcp`는 이미 구현·테스트 완료된 코드라, 넥서스 안으로 재작성하는 건 순수 비용이다.
- **최종 결론(뒤집힌 결론)**: 이 3개 서비스는 `go-mcp-server`에 **그대로 남는다**. 이관하지 않는다. 넥서스는 이들의 **MCP client**가 되어 `wait_for_event`를 구독한다. 그라파나는 `mariadb-poll-mcp`에 `go-dooray-agent`의 `grafana_alerts` 테이블을 겨냥한 폴링 타겟을 추가하는 것으로 해결(새 코드 없이 config만 추가).
- 위 "전체 결론 요약"의 2·3·4번, 그리고 이 절 바로 위 "미해결" 중 "넥서스가 이 수신을 흡수하게 되면"이라는 전제는 더 이상 유효하지 않다 — 최신 결론은 `go-nexus/docs/design.md`를 따른다.
