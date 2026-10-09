# aws-mcp

`aws-ro-cli`(`go-aws-cli`)를 MCP(Model Context Protocol) 서버로 감싼다. `aws-ro-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

`aws-ro-cli`가 조회 전용이라 노출 툴 전부 읽기 전용이고, `s3_object_delete`는 항상 거부된다. 비밀 값은 돌려주지 않는다(SSM은 값 없음, S3는 본문을 읽지 않음).

## 사전 준비

`aws-ro-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-aws-cli` 저장소를 clone해 `./build.sh`로 빌드
- `AWS_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

자격증명은 AWS 표준 체인(`~/.aws/config`·`~/.aws/credentials`, 환경변수)을 따른다. 이 서버와 CLI는 자격증명을 저장하지 않는다. 이 서버를 등록하면 AI가 그 프로필의 조회 권한에 닿으므로 읽기 전용 IAM 프로필을 쓰는 것을 권한다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처를 감지해 `~/.local/bin/aws-mcp`에 설치한다 (sudo 불필요). 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "aws": {
      "command": "aws-mcp"
    }
  }
}
```

전체 등록 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`caller_identity`, `ec2_instance_list`, `ecs_service_list`, `ecs_task_list`, `logs_tail`, `s3_object_list`, `rds_instance_list`, `ssm_parameter_list`, `s3_object_delete`(항상 거부)

모든 툴은 `profile`·`region`을 받고, 비우면 기본 자격증명 체인·프로필 기본 리전을 쓴다. 목록은 `limit` 기본 50·최대 500, 로그는 기본 최근 15분·100줄이다.
