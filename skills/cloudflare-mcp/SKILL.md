---
name: cloudflare-mcp
description: Use when the user wants to look at Cloudflare through the cloudflare MCP server — zones, DNS records, Workers scripts, Pages projects and deployment status — or add a DNS record. It can only add records; it cannot modify or delete anything.
---

# cloudflare-mcp

Cloudflare 존·DNS·Workers·Pages를 조회하고 DNS 레코드를 추가한다.

## 사전 확인

`cloudflare` MCP 서버가 연결되어 있는지 확인한다. `auth` 오류가 나면 토큰이 없거나 그 작업의 권한이 없는 것이다 — CLI 설정을 직접 바꾸려 하지 말고 사용자에게 `go-platform-cli/cli/cloudflare`의 「토큰 권한」 절차를 안내한다. 계정이 여럿이면 `profile`로 고른다.

## tool 선택

- 도메인 찾기: `zone_list`(`name`으로 좁힘) → `zone_view`(상태·네임서버·플랜)
- DNS 조회: `dns_record_list` — `type`·`name`으로 좁힌다.
- Workers·Pages: `worker_list`, `pages_project_list`, `pages_deployment_list`(최근 배포 상태)
- 생성: `dns_record_create` — 추가 전용이다. 같은 타입·이름이 이미 있으면 `conflict`로 만들지 않는다.

## 규칙

- `dns_record_create`는 값을 사용자와 확인한 뒤 부른다. 기존 레코드를 바꿔야 하면 하지 않고 사용자가 대시보드에서 직접 하도록 안내한다.
- `dns_record_delete`는 항상 거부된다 — 거부 메시지를 그대로 사용자에게 전한다. 우회하지 않는다.
