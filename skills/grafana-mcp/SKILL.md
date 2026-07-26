---
name: grafana-mcp
description: Use when the user needs to investigate Grafana dashboards, folders, datasources, or Loki logs through the grafana MCP server, such as diagnosing an incident, inspecting dashboard panels and targets, discovering Loki labels, or querying recent error logs. The server is read-only and does not expose create, update, delete, or alerting management.
---

# grafana-mcp

Grafana 대시보드·폴더·데이터소스와 Loki 로그를 조회 전용 MCP tools로
다룬다.

## 사전 확인

`grafana` MCP 서버가 연결되어 있는지 확인한다. 인증이나 연결 오류가
발생하면 내부 CLI를 직접 실행하거나 토큰을 tool 인자로 전달하지 말고,
서버 운영자에게 Grafana 연결 설정을 확인하도록 안내한다.

## tool 선택

- 대시보드: `dashboard_list`, `dashboard_view`
- 폴더: `folder_list`, `folder_view`
- 데이터소스: `datasource_list`, `datasource_view`
- Loki 조회: `loki_query_range`, `loki_query`, `loki_labels`,
  `loki_label_values`

## 대표 워크플로우

### 장애 조사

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

## 안전 경계

서버는 읽기 전용이다. 생성·수정·삭제·Alerting 관리 기능을 내부 CLI나
직접 HTTP 요청으로 우회하지 않는다.
