---
name: ga4-mcp
description: Use when the user wants to look at Google Analytics (GA4) data through the ga4 MCP server — sessions, active users, events, conversions by country/page/source over a date range, or realtime activity. The server is read-only; it cannot create or change properties or conversion events.
---

# ga4-mcp

Google Analytics(GA4) 지표를 조회 전용 MCP tools로 본다.

## 사전 확인

`ga4` MCP 서버가 연결되어 있는지 확인한다. `auth` 오류가 나면 구글 로그인이 만료됐거나
(다시 로그인), 서비스 계정 연결이면 그 계정이 GA 속성에 뷰어로 없거나 키 경로가 틀린 것이다
— CLI 설정을 직접 바꾸려 하지 말고 사용자에게 설정 화면의 「구글 로그인」(또는
`ga4-cli auth login --profile <이름>`)을 안내한다.

## 계정(프로필) 고르기

계정(구글 로그인 또는 서비스 계정)·속성 묶음(프로필)이 여럿일 수 있다. `profile_list`를 뺀 모든 tool은 선택 입력
`profile`을 받고, 생략하면 기본 프로필이다. 사용자가 다른 계정·사이트를 말하면 먼저
`profile_list`로 이름을 확인해 `profile`에 넣는다. 같은 서비스 계정 안의 다른 속성이면
`profile`이 아니라 `property`로 고른다. 목록에 없는 계정이면 설정을 대신 만들지 말고
사용자에게 프로필 추가를 안내한다.

## tool 선택

- 속성 찾기: `account_summaries` (속성 ID를 모를 때), `property_view` (시간대·통화)
- 이름 찾기: `metadata` — `query`·`kind`로 좁힌다. 필터 없이 부르면 수백 개 이름이 나온다.
- 조회: `report_run`(기간 보고서), `realtime_report`(최근 N분)
- 조합 검증: `compatibility_check` — 실패한 보고서 호출을 줄인다.
- 프로필: `profile_list`

## 대표 워크플로우

### 지난 7일 국가별 세션

1. `account_summaries`로 속성 ID를 확인한다(기본 속성이 설정돼 있으면 생략).
2. 측정항목·차원 이름이 불확실하면 `metadata`(`query: "session"`, `kind: "metric"`).
3. 조합이 불확실하면 `compatibility_check`.
4. `report_run` — `metrics: ["sessions"]`, `dimensions: ["country"]`, `order_by: ["sessions:desc"]`, `limit: 20`.
   `truncated: true`면 `row_count`보다 적게 받은 것이다.

필터는 `dim==값`·`dim=~부분문자열`·`dim=^접두`만, 여러 개는 AND다. 날짜는 `7daysAgo`·`yesterday`·`2026-10-01` 형식.
