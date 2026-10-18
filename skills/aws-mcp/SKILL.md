---
name: aws-mcp
description: Use when the user wants to inspect AWS through the aws MCP server — which account is active, EC2 instances, ECS services and tasks, CloudWatch logs, S3 object listings, RDS instances, SSM parameter names. The server is read-only; it cannot create, change, or delete anything and never returns secret values.
---

# aws-mcp

AWS 리소스를 조회 전용 MCP tools로 본다.

## 사전 확인

`aws` MCP 서버가 연결되어 있는지 확인한다. 먼저 `caller_identity`로 어느 계정·역할인지 확인하고 의도한 계정이 아니면 `profile_list`로 프로필 이름을 확인해 `profile`을 바꾼다(생략하면 `default`). `auth` 오류는 그 프로필이 aws-ro-cli 설정에 없거나 키가 비었거나 권한이 없는 것이다 — 자격증명을 직접 만지거나 `~/.aws`를 찾지 말고, 사용자에게 `aws-ro-cli config init --profile <이름>`으로 프로필을 넣도록 안내한다. 리전을 모르면 `region`을 사용자에게 묻는다.

## tool 선택

- 계정 확인: `caller_identity`, 프로필 목록: `profile_list`
- 서버: `ec2_instance_list`(`state`·`tags`로 좁힘), `rds_instance_list`
- ECS: `ecs_service_list`(원하는 수 vs 실행 수·배포 상태) → `ecs_task_list`(중지 사유)
- 로그: `logs_tail` — `since`·`filter`·`limit`로 좁힌다. 범위를 넓게 잡으면 응답이 커진다.
- 저장소·설정: `s3_object_list`(키·크기·수정 시각만), `ssm_parameter_list`(이름만, 값 없음)

## 규칙

- `s3_object_delete`는 항상 거부된다 — 거부 메시지를 그대로 사용자에게 전한다. 우회하지 않는다.
- 파라미터 값이나 S3 본문이 필요하면 이 서버로는 얻을 수 없다고 말하고 사용자가 직접 확인하게 한다.
