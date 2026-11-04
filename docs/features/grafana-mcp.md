# grafana-mcp 확장 — 공식 Grafana MCP 수준으로

> CLI는 `go-platform-cli` 모노레포로 옮겼다(2026-11-04) — `go-grafana-cli` → `go-platform-cli/cli/grafana`. 아래 이력의 옛 저장소 이름은 그때 기록 그대로다.

기존 `grafana` 라인(SDK 10함수 → CLI → MCP)에 조회 영역을 추가한다. 공식 Grafana MCP가 커버하는 범위를 목표로 하되, **우리 환경에 실재하고 설계 원칙에 맞는 것만** 넣는다.

이 문서가 이 확장의 **유일한 진입점**이다. 저장소 3곳에 작업이 걸쳐 있다.

## 📌 업무 지침

- 🔴 **`/api/ds/query` 범용 실행기를 절대 쓰지 않는다.** 데이터소스 타입별 프록시 경로(`/api/datasources/proxy/uid/{uid}/<타입별 경로>`)만 쓴다. 이미 코드에 명시된 원칙이다 — `pkg/grafana/query.go:29` 참고. **근거:** 이 Grafana에는 MySQL 데이터소스(`frf-dev-db`=개발 DB, `n8n-data`)와 CloudWatch가 붙어 있어서, 범용 실행기를 열면 AI가 Grafana를 통해 임의 SQL을 실행할 수 있게 된다.
- **조회 전용을 유지한다.** SDK에 쓰기 함수를 만들지 않으므로 CLI·MCP에도 경로가 생기지 않는다 (`go-grafana-cli` README·`docs/design.md`가 이미 이 방침을 선언한 상태).
- **환경에 없는 영역은 계획하지 않는다.** 플러그인·데이터소스 실측(아래)에서 없는 것으로 확인된 영역은 범위에서 뺀다 — 나중에 설치되면 그때 별도 작업으로 추가한다.
- **계층 순서 SDK → CLI → MCP.** 세 저장소 모두 이미 존재하므로 각자 작업 문서를 갖는다.
- **계획 문서는 별도 커밋.**

## 🎯 Why

- 현재 grafana 라인은 dashboard·folder·datasource·Loki 조회만 된다. Prometheus 메트릭과 알림 상태를 AI가 못 본다 — 장애 조사에서 가장 먼저 필요한 두 가지다.
- 공식 Grafana MCP를 쓰면 되지만, 그건 우리 관례(`--agent --json` 봉투, 삭제 미제공, 조회 전용)를 따르지 않고 쓰기·플러그인 설치 툴까지 노출한다.
- 이미 3계층이 다 있으므로 **함수·커맨드·툴만 늘리면 된다.** 새 구조를 만들지 않는다.

## ⚠️ 확인할 것 (Brain Dump)

- **실측 결과(2026-08-23) 공식 MCP의 절반은 이 환경에서 불가능하다.**
  - 데이터소스 7개: `prometheus`, `loki`, `tempo`, `cloudwatch-dev`, `cloudwatch-prod`, `frf-dev-db`(mysql, 기본), `n8n-data`(mysql)
  - **Pyroscope 데이터소스 없음** → 프로파일링 영역 불가
  - `grafana-incident-app` **미설치** → Incidents 불가
  - `grafana-oncall-app` **미설치** → OnCall 불가
  - `grafana-ml-app` **미설치** → Sift 조사 불가
- **Prometheus는 프록시 경로로 전부 된다.** `/api/datasources/proxy/uid/{uid}/api/v1/{query,query_range,labels,label/*/values,metadata,series}` — Prometheus 자체 HTTP API가 그대로 노출되므로 범용 실행기가 필요 없다.
- **Alerting·Annotations는 데이터소스와 무관한 코어 API다.** 프록시 제약과 관계없이 바로 된다.
- **Tempo 경로는 버전에 따라 다르다.** 검색·태그 엔드포인트가 `/api/search`와 `/api/v2/search/*`로 갈린다 — 구현 시 실제 인스턴스로 확인한다.
- **Loki가 선례다.** `lokiProxyBase`(`pkg/grafana/query.go:36`)가 타입별 프록시 경로를 만드는 방식을 그대로 복제한다. Loki 쓰기 엔드포인트(`/loki/api/v1/push`)를 아예 감싸지 않은 것과 같은 방식으로, Prometheus·Tempo도 쓰기 경로는 감싸지 않는다.

## 🔥 Priority To Do

- [x] **1단계 SDK**: `pkg/grafana`에 조회 함수 18개 추가
- [x] **2단계 CLI**: `go-grafana-cli`에 커맨드 18개 추가
- [x] **3단계 MCP**: `services/grafana-mcp`에 툴 18개 추가
- [ ] **4단계(조건부)**: 플러그인이 설치되면 Incidents·OnCall·Sift 추가 — 착수 시점 미정

## 🛠 Task Breakdown

- **1단계 SDK**: Prometheus 7 / Alerting 5 / Annotations 2 / Tempo 4 → [작업 문서](../../../go-integrations-sdk/docs/work-20260823-grafana-expansion.md)
- **2단계 CLI**: 서브커맨드 그룹 `prometheus`·`alert`·`annotation`·`tempo` 신설 → [작업 문서](../../../go-platform-cli/cli/grafana/docs/work-20260823-expansion.md)
- **3단계 MCP**: `RegisterCLITool` 18개 추가. 거부 스텁 없음(SDK가 조회 전용) → [작업 문서](../work-20260823-grafana-mcp-expansion.md)

## 범위 요약

| 영역 | 함수/커맨드/툴 | 상태 |
|---|---|---|
| Prometheus 쿼리·메타데이터 | 7 | 포함 |
| Alerting 조회(규칙·contact point·정책·발화 알림) | 5 | 포함 |
| Annotations 조회 | 2 | 포함 |
| Tempo 트레이스 조회 | 4 | 포함 |
| Incidents / OnCall / Sift | — | **제외** — 플러그인 미설치 |
| Pyroscope | — | **제외** — 데이터소스 없음 |
| CloudWatch / MySQL 조회 | — | **제외** — 범용 실행기 금지 원칙 |
| 쓰기 전체(annotation 생성, 규칙 수정, dashboard 저장, snapshot, 플러그인 설치) | — | **제외** — 조회 전용 방침 |

## ✅ 결과

**AS-IS → TO-BE**
- AS-IS: `grafana` MCP 서버가 대시보드·폴더·데이터소스·Loki 로그만 조회했다(툴 10개)
- TO-BE: Prometheus 메트릭, 알림 규칙·컨택트 포인트·라우팅·발화 상태, annotation, Tempo
  트레이스까지 조회한다(툴 28개)

**결정**
- `/api/ds/query` 범용 실행기를 SDK·CLI·MCP 어디에도 쓰지 않았다 — 이 Grafana에 MySQL
  데이터소스가 붙어 있어, 열면 임의 SQL 실행 경로가 생긴다. Prometheus/Tempo는 데이터소스
  타입별 프록시 경로만, Alerting/Annotations는 코어 API만 쓴다
- Incidents·OnCall·Sift·Pyroscope는 만들지 않았다 — 실측(2026-08-23) 결과 대응 플러그인·
  데이터소스가 이 인스턴스에 없다
- `loki`에만 있던 비공개 시간범위 파싱 로직을 `cliutil.ResolveTimeRange`로 옮겨 `prometheus`/
  `annotation`/`tempo` 4개 CLI 패키지가 공유하게 했다 — 형제 패키지 간 직접 참조를 피하기 위해
- Prometheus `query`/`query-range`, Tempo `trace view`는 human 모드에서 요약만 보여주고 전체는
  `--json`/`--yaml`로 미룬다(`dashboard view`가 이미 세운 선례) — 결과 구조가 크거나 가변적이다

**변경**
- `go-integrations-sdk/pkg/grafana`에 함수 18개, `go-grafana-cli`에 커맨드 18개,
  `services/grafana-mcp`에 툴 18개 추가. 세 저장소 모두 실제 바이너리로 검증했다: CLI는
  존재하지 않는 호스트 대상으로 18개 커맨드 전부, MCP는 stdio로 실제 바이너리에 연결해 툴
  목록·일부 호출까지

**핵심 팩트**
- **(2026-08-23) 실제 `grafana.frefins.link` 인스턴스 대상으로 전 영역 조회 검증 완료.**
  `dashboard list`/`folder list`/`datasource list`(7개 확인), `prometheus metrics`/`query`,
  `loki labels`, `alert rule list`/`contact-point list`(민감 설정값 `***` 마스킹 확인)/
  `policy view`, `annotation list`, `tempo tags`까지 실 데이터로 성공을 확인했다.
- `go-integrations-sdk/pkg/grafana/v0.3.0` 태그를 발행·push했다(2026-08-23, 이 확장 함수 18개
  포함) — `go-grafana-cli`의 committed `go.mod`를 `v0.2.0` → `v0.3.0`으로 올려 로컬 `go.work`
  오버레이 없이도 `prometheus`/`alert`/`annotation`/`tempo` 커맨드가 빌드된다

## 📝 Notes

- **공식 Grafana MCP를 그대로 쓰지 않는 이유**를 남긴다: 쓰기·삭제·플러그인 설치 툴을 노출하고, `--agent --json` 봉투를 쓰지 않아 `pkg/climcp` 어댑터 구조에 맞지 않는다. 다만 **툴 이름·의미는 공식 쪽에 맞춰두면** 나중에 갈아타거나 병행할 때 프롬프트가 덜 깨진다.
- CloudWatch 데이터소스가 2개(dev/prod) 붙어 있다. 언젠가 "CloudWatch 메트릭도 보고 싶다"는 요청이 올 수 있는데, **그때도 `/api/ds/query`를 열지 않는다** — CloudWatch 전용 프록시 경로가 실용적이지 않으면 그 영역은 포기하는 쪽이 맞다.
