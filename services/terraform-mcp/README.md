# terraform-mcp

`terraform-cli`(`go-platform-cli`의 `cli/terraform`)를 MCP(Model Context Protocol) 서버로 감싼다. `terraform-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 바꾼다. `terraform-cli`는 다시 설치된 `terraform`을 부른다.

## 툴 (26개)

| 구분 | 툴 |
|---|---|
| 조회·계획 | `version` · `init` · `validate` · `fmt` · `plan` · `show` · `output` · `state_list` · `state_show` · `providers` · `graph` · `workspace_list` · `workspace_show` · `workspace_new` · `workspace_select` · `untaint` |
| 기본으로 막힘 | `apply` · `destroy` · `import` · `state_rm` · `state_mv` · `state_push` · `state_replace_provider` · `taint` · `force_unlock` · `workspace_delete` |

- 모든 툴이 `dir`(→ `--dir`, terraform `-chdir`)을 받는다. 계획 파일·`var_files`·`out` 경로는 `dir` 기준이다.
- `plan`은 `out`·`vars`·`var_files`·`targets`·`replace`·`refresh_only`·`destroy`를 받고, 추가·변경·삭제 수와 리소스별 변경·진단·`has_changes`를 돌려준다. `destroy: true`도 계획일 뿐이다.
- `fmt`는 기본이 검사(`-check -diff`)이고 `write: true`면 고쳐 쓴다.
- `output`·`show`·`state_show`는 terraform이 sensitive로 표시한 값을 가린다. `terraform-cli`의 `--show-sensitive`는 툴에 두지 않는다 — 에이전트 결과는 대화·로그에 남는다.
- 플래그는 늘 `--이름=값`으로 넘기고, 위치 인자(주소·이름·파일)가 `-`로 시작하면 CLI를 부르지 않고 툴 오류로 돌려준다(예: `output`의 `name: "--show-sensitive"`가 플래그로 읽히지 않게).
- 실패하면 `code: message` 뒤에 `terraform-cli` 오류 객체 전체(JSON — `exit_code`·`diagnostics`의 파일·줄, `fmt` diff인 `output`)를 붙여 돌려준다. `climcp.Run`은 `code`·`message`만 남겨 서비스 안의 작은 실행기(`internal/tools/run.go`)를 쓴다.

### 되돌릴 수 없는 툴 — 허용 목록

막힌 툴은 `terraform-cli`가 terraform을 부르기 전에 `not_allowed`로 거절하고 그 메시지가 툴 오류로 돌아간다. 여는 것은 사람이 `~/.config/hive-cli/allow.yaml`(`HIVE_CLI_ALLOW_FILE`로 경로만 바꿈)의 `terraform-cli` 목록에 명령 경로를 넣는 것뿐이다. 이 서버는 그 파일을 읽거나 우회하지 않고, 에이전트는 그 파일을 고치지 않는다.

```yaml
terraform-cli:
  - apply
  - state rm
  # - state push --force       # --force는 따로
  # - workspace delete --force
```

- `apply`는 `plan_file`을 주면 그 계획만 적용하고, 없으면 계획을 세워 그 계획을 적용한다(`-auto-approve` 없음). `destroy`도 삭제 계획을 저장해 적용한다.
- `state_rm`·`state_mv`의 `dry_run: true`는 막히지 않는다. `state_push`·`workspace_delete`의 `force: true`는 따로 허용해야 한다.
- 열린 명령은 `--agent`라 확인 프롬프트 없이 실행된다.

## 설정

| 환경변수 | 뜻 |
|---|---|
| `TERRAFORM_MCP_CLI_BIN` | `terraform-cli` 경로(없으면 PATH에서 찾는다) |
| `TERRAFORM_CLI_BIN` | `terraform` 경로(`terraform-cli`가 읽는다, 없으면 PATH의 `terraform`) |
| `HIVE_CLI_ALLOW_FILE` | 허용 목록 파일 경로(기본 `~/.config/hive-cli/allow.yaml`) |

공급자·백엔드 인증(`AWS_*`·`GOOGLE_*`·`TF_VAR_*` 등)은 MCP 서버 설정의 환경변수로 주면 그대로 terraform에 넘어간다.

## 빌드 및 설치

```bash
./build.sh
```

terraform-mcp를 `~/.local/bin`에 설치하고, `terraform-cli`가 없으면 공개 저장소 `hive-ao/hive-releases`의 `terraform-cli/<TERRAFORM_CLI_VERSION>` Release에서 인증 없이 받는다(`TERRAFORM_CLI_RELEASE_REPO`로 저장소 변경). terraform은 따로 설치한다.

## 테스트

```bash
go test ./...
# 실제 terraform-cli로(terraform은 테스트가 만드는 가짜): validate 해석, 허용 목록 없이 apply 거절
TERRAFORM_MCP_CLI_BIN=~/.local/bin/terraform-cli go test -run Integration -v ./internal/tools/
```
