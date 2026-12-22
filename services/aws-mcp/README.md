# aws-mcp

`aws-ro-cli`(`go-platform-cli`의 `cli/aws`)를 MCP(Model Context Protocol) 서버로 감싼다. `aws-ro-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

`aws-ro-cli`가 조회 전용이라 노출 툴 전부 읽기 전용이고, `s3_object_delete`는 항상 거부된다. 비밀 값은 돌려주지 않는다(SSM은 값 없음, S3는 본문을 읽지 않음).

## 사전 준비

`aws-ro-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 저장소를 clone해 `cli/aws`에서 `./build.sh`로 빌드
- `AWS_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

자격증명은 `aws-ro-cli` 설정 파일(`~/.aws-ro-cli/config.yaml`)의 프로필에 넣은 값만 쓴다 — `~/.aws`·`AWS_*` 환경변수·SSO는 읽지 않는다. 프로필은 `aws-ro-cli config init --profile <이름> [--region <리전>]`으로 넣는다(키는 `AWS_RO_CLI_ACCESS_KEY_ID`·`AWS_RO_CLI_SECRET_ACCESS_KEY` 또는 프롬프트). 이 서버는 자격증명을 다루지 않는다. 설정 파일 프로필을 지원하는 `aws-ro-cli`(v0.1.1 다음 릴리스)가 필요하다. 이 서버를 등록하면 AI가 그 프로필의 조회 권한에 닿으므로 읽기 전용 IAM 프로필을 쓰는 것을 권한다.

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

`caller_identity`, `ec2_instance_list`, `ecs_service_list`, `ecs_task_list`, `logs_tail`, `s3_object_list`, `rds_instance_list`, `ssm_parameter_list`, `profile_list`, `s3_object_delete`(항상 거부)

모든 툴(`profile_list`·삭제 거부 스텁 제외)은 `profile`·`region`을 받는다. `profile`은 aws-ro-cli 프로필 이름이고 비우면 `default`(정확히는 `AWS_RO_CLI_PROFILE` → `default.profile` → `default`), `region`을 비우면 프로필의 리전을 쓴다. `profile_list`가 프로필 이름·리전·기본 여부를 알려 준다(키 없음). 목록은 `limit` 기본 50·최대 500, 로그는 기본 최근 15분·100줄이다.

## 하이브 설정 표준 (`config` 명령)

`aws-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `aws-ro-cli`의 설정 파일(`~/.aws-ro-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `access_key_id`·`secret_access_key`.
- 칸: `access_key_id`(secret, 필수)·`secret_access_key`(secret, 필수)·`region`(text).
- 프로필은 `profiles.<이름>`만이다. 기본 프로필은 `default.profile`.
- `config schema|get|export|apply`는 `aws-ro-cli` 없이 동작한다. `config verify [--profile <이름>]`만 `aws-ro-cli whoami`를 실행해 연결을 확인한다(실패는 `ok:false`, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다(없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다). `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 새 프로필에 필수 값이 없으면 아무것도 쓰지 않고 오류다. 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
