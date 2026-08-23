# services/grafana-mcp 확장 — 툴 10개 → 28개

`grafana-cli`에 추가되는 커맨드 18개를 MCP 툴로 노출한다. 기능 3단계(마지막).

전체 진행 상태와 업무 지침은 [`docs/features/grafana-mcp.md`](features/grafana-mcp.md)가 소유한다.

## 전제

- **선행 조건:** `pkg/grafana` 함수 18개 → `grafana-cli` 커맨드 18개가 먼저 완료돼야 한다. `grafana-cli`를 `./build.sh`로 재빌드해 `~/.local/bin`에 최신 바이너리가 있어야 한다.
- **거부 스텁은 여전히 두지 않는다.** SDK가 조회 전용이라 삭제·쓰기 커맨드가 애초에 없다 — `services/grafana-mcp/README.md`가 이미 이 이유를 설명하고 있고, 그 상태를 유지한다.
- 기존 툴 10개는 건드리지 않는다.

## 범위 — 추가할 툴 18개

| MCP 툴 | CLI 커맨드 |
|---|---|
| `prometheus_query` | `prometheus query` |
| `prometheus_query_range` | `prometheus query-range` |
| `prometheus_metrics` | `prometheus metrics` |
| `prometheus_labels` | `prometheus labels` |
| `prometheus_label_values` | `prometheus label-values` |
| `prometheus_metadata` | `prometheus metadata` |
| `prometheus_series` | `prometheus series` |
| `alert_rule_list` | `alert rule list` |
| `alert_rule_view` | `alert rule view` |
| `alert_contact_point_list` | `alert contact-point list` |
| `alert_policy_view` | `alert policy view` |
| `alert_firing` | `alert firing` |
| `annotation_list` | `annotation list` |
| `annotation_tags` | `annotation tags` |
| `tempo_search` | `tempo search` |
| `tempo_trace_view` | `tempo trace view` |
| `tempo_tags` | `tempo tags` |
| `tempo_tag_values` | `tempo tag-values` |

## 작업 순서

- [x] `prometheus` 툴 7개 `RegisterCLITool`
- [x] `alert` 툴 5개
- [x] `annotation` 툴 2개
- [x] `tempo` 툴 4개
- [x] `services/grafana-mcp/README.md` — 툴 목록·조회 전용 근거 갱신
- [x] `docs/mcp-design.md` — 툴 매핑 표에 18행 추가 + 제외 영역과 근거 기록
- [x] `README.md` 서비스 설명 갱신 (툴 수 10 → 28)
- [x] `CHANGELOG.md` + `changelog/20260823.md`
- [x] 실제 MCP 클라이언트로 툴 호출 검증 — stdio로 실제 grafana-mcp 바이너리에 연결해 툴 28개 목록 확인, prometheus_query/alert_firing/annotation_tags/tempo_tags 호출(연결 거부 정상 전달) 검증

## 결정 사항

- **툴 이름을 공식 Grafana MCP의 의미에 맞춘다.** `query_prometheus` → `prometheus_query`처럼 어순만 이 저장소 관례(`<명사>_<동작>`)로 바꾸고 의미는 1:1로 유지한다. 나중에 공식 서버로 갈아타거나 병행할 때 프롬프트·Skill이 덜 깨진다.
- **`--datasource`는 필수 파라미터로 승격한다.** CLI에서는 기본값을 둘 수 있지만, MCP 호출에는 사람이 개입할 여지가 없으므로 AI가 명시하게 한다 (`dooray-mcp`가 `--body`를 필수로 승격한 것과 같은 이유, [mcp-design.md:247](mcp-design.md)).
- **Incidents·OnCall·Sift·Pyroscope 툴은 만들지 않는다.** 플러그인 미설치·데이터소스 없음으로 실측 확인됐다(2026-08-23). 설치되면 그때 별도 작업으로 추가한다.
- **`/api/ds/query` 기반 툴을 만들지 않는다.** CloudWatch·MySQL 데이터소스가 붙어 있어 임의 SQL 실행 경로가 열린다 — SDK 단계에서 이미 막혀 있으므로 MCP에 경로가 생기지 않는다.

## 주의

- 툴이 28개가 되면 한 서버의 툴 목록이 길어진다. `gitlab-mcp`(79개)·`dooray-mcp`(40개) 선례가 있으므로 분할하지 않는다.
- `prometheus_query_range`는 응답이 클 수 있다. `--step`을 AI가 지정하지 않으면 포인트 수가 폭증하므로, 툴 `Description`에 "구간이 길면 `step`을 크게 잡아라"를 명시한다.
- `alert_contact_point_list` 응답에 민감값이 섞이지 않는지 확인한다 — SDK에서 마스킹하지만 MCP 응답 경로에서 원본이 새지 않는지 한 번 더 본다.
