---
name: grafana-mcp
description: Use when the user needs to investigate Grafana dashboards, folders, datasources, Loki logs, Prometheus metrics, alert rules/contact points/routing/firing state, annotations, or Tempo traces through the grafana MCP server, such as diagnosing an incident, inspecting dashboard panels, querying metrics or logs, checking why an alert fired, or following a trace. The server is read-only and does not expose create, update, delete, or alert-rule/contact-point/routing management.
---

# grafana-mcp

Grafana 대시보드·폴더·데이터소스, Loki 로그, Prometheus 메트릭, 알림 규칙·컨택트
포인트·라우팅·발화 상태, annotation, Tempo 트레이스를 조회 전용 MCP tools로 다룬다.

## 사전 확인

`grafana` MCP 서버가 연결되어 있는지 확인한다. 인증이나 연결 오류가
발생하면 내부 CLI를 직접 실행하거나 토큰을 tool 인자로 전달하지 말고,
서버 운영자에게 Grafana 연결 설정을 확인하도록 안내한다.

Incidents·OnCall·Sift·Pyroscope에 대응하는 tool은 없다 — 이 Grafana 인스턴스에
해당 플러그인·데이터소스가 설치되어 있지 않다. 요청받으면 없다고 안내한다.

## 인스턴스(프로필) 고르기

Grafana 인스턴스·조직이 여럿일 수 있다. 모든 tool은 선택 입력 `profile`을 받고,
생략하면 기본 프로필이다. 사용자가 다른 Grafana·조직·환경을 말하면 먼저
`profile_list`로 이름·호스트를 확인해 `profile`에 넣는다. 목록에 없는 인스턴스면
설정을 대신 만들지 말고 운영자에게 프로필 추가를 안내한다.

## tool 선택

- 대시보드: `dashboard_list`, `dashboard_view`
- 폴더: `folder_list`, `folder_view`
- 데이터소스: `datasource_list`, `datasource_view`
- Loki 조회: `loki_query_range`, `loki_query`, `loki_labels`,
  `loki_label_values`
- Prometheus 조회: `prometheus_query`, `prometheus_query_range`,
  `prometheus_metrics`, `prometheus_labels`, `prometheus_label_values`,
  `prometheus_metadata`, `prometheus_series`
- 알림: `alert_rule_list`, `alert_rule_view`, `alert_contact_point_list`,
  `alert_policy_view`, `alert_firing`
- Annotation: `annotation_list`, `annotation_tags`
- Tempo: `tempo_search`, `tempo_trace_view`, `tempo_tags`, `tempo_tag_values`
- 프로필: `profile_list`

## 대표 워크플로우

### 장애 조사 (로그)

1. `dashboard_list`로 서비스나 장애 이름과 관련된 대시보드를 찾는다.
2. `dashboard_view`로 패널, target, template variable을 확인한다.
3. `datasource_list` 또는 `datasource_view`로 Loki datasource UID를
   확인한다.
4. 라벨 구조를 모르면 `loki_labels`와 `loki_label_values`로 조회
   조건을 구성한다.
5. `loki_query_range`로 최근 범위를 조회한 뒤 필요한 경우
   `start`/`end`를 좁혀 재조회한다.

로그 타임스탬프는 RFC3339Nano이며 여러 stream의 결과는 시간순으로
병합된다.

### 장애 조사 (메트릭 + 알림)

1. `alert_firing`으로 현재 발화 중인 알림을 확인한다.
2. 관련 알림 규칙은 `alert_rule_list`/`alert_rule_view`로 조건(`condition`,
   `for`)을 확인한다.
3. `prometheus_query_range`로 관련 메트릭의 시간대별 변화를 조회한다.
   구간이 길면 `step`을 크게 잡는다 — 작으면 포인트 수가 과도해진다.
4. 라벨 구조를 모르면 `prometheus_labels`/`prometheus_label_values`로
   먼저 훑어본다.
5. `prometheus_query`/`prometheus_query_range` 결과의 `resultType`에
   따라 `result`의 모양이 달라진다(vector/matrix/scalar/string) — 그대로
   해석해서 답한다.

### 트레이스 추적

1. `tempo_search`로 TraceQL 조건에 맞는 트레이스를 찾는다. 태그를 모르면
   `tempo_tags`/`tempo_tag_values`로 먼저 훑어본다.
2. `tempo_trace_view`로 특정 트레이스의 전체 스팬 트리를 조회한다 — 응답이
   클 수 있다.

### 특정 시점의 배포/이벤트 확인

- `annotation_list`로 시간대·태그로 이벤트 마커를 조회한다. 어떤 태그가
  쓰이는지 모르면 `annotation_tags`를 먼저 본다.

## 안전 경계

서버는 읽기 전용이다. 생성·수정·삭제, 알림 규칙/컨택트 포인트/라우팅 변경 기능을
내부 CLI나 직접 HTTP 요청으로 우회하지 않는다. `alert_contact_point_list`의
`settings`는 이미 마스킹된 값이다 — 마스킹을 우회해 원본 값을 알아내려 하지 않는다.
