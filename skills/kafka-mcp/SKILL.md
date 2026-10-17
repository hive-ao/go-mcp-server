---
name: kafka-mcp
description: Use when the user needs to inspect a Kafka cluster's topics, partitions, consumer groups, or lag through the kafka MCP server, or wants to peek at recent messages on a topic — such as diagnosing consumer lag, checking whether a topic exists, or sampling recent records. The server is read-only and never joins a consumer group or commits an offset; topic_delete always refuses.
---

# kafka-mcp

Kafka 클러스터·토픽·컨슈머 그룹을 조회 전용 MCP tools로 다룬다.

## 사전 확인

`kafka` MCP 서버가 연결되어 있는지 확인한다. bootstrap 서버에 접속할 수 없다는 오류가
나면 CLI 설정을 직접 바꾸려 하지 말고, 서버 운영자에게 `~/.kafka-cli/config.yaml`의
`bootstrap_servers`나 접속 경로(터널 등)를 확인하도록 안내한다 — 이 서버는 터널·프록시를
다루지 않는다.

## 클러스터(프로필) 고르기

클러스터(환경)가 여럿일 수 있다. 모든 tool(삭제 거부 스텁 제외)은 선택 입력
`profile`을 받고, 생략하면 기본 프로필이다. 사용자가 다른 클러스터·환경을 말하면
먼저 `profile_list`로 이름·bootstrap 서버를 확인해 `profile`에 넣는다. 목록에 없는
클러스터면 설정을 대신 만들지 말고 운영자에게 프로필 추가를 안내한다.

## tool 선택

- 클러스터: `cluster_info`
- 토픽: `topic_list`, `topic_view`, `topic_config`, `topic_offsets`
- 컨슈머 그룹: `group_list`, `group_view`
- 메시지: `message_peek`
- 프로필: `profile_list`
- `topic_delete`는 항상 거부된다 — 삭제가 필요하면 사람이 직접 해야 한다고 안내한다.

## 대표 워크플로우

### 컨슈머 그룹 lag 확인

1. `group_list`로 대상 그룹 이름을 찾는다(모르면 이름 패턴으로 훑어본다).
2. `group_view`로 파티션별 lag를 확인한다. `state: "Dead"`면 그룹이 존재하지 않는다는
   뜻이다 — 에러가 아니라 정상 응답이다.
3. lag가 큰 파티션이 있으면 `topic_offsets`로 해당 토픽의 전체 end offset과 비교해
   지연 규모를 가늠한다.

### 메시지 샘플링

1. `topic_view`로 토픽이 존재하는지, 파티션이 몇 개인지 확인한다.
2. `message_peek`으로 `mode: "latest"`(기본) 최근 메시지 몇 건을 미리 본다. 특정
   파티션만 보려면 `partition`을 지정한다.
3. 값이 UTF-8이 아니면 응답에 `encoding: "base64"`가 붙는다 — 텍스트가 아니라
   인코딩된 값이라는 뜻이다.

`message_peek`은 컨슈머 그룹에 절대 join하지 않는다 — 운영 컨슈머의 오프셋을 건드리지
않으므로 안전하게 반복 호출해도 된다.
