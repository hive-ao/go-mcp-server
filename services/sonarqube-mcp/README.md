# sonarqube-mcp

`sonar-cli`(`go-platform-cli`의 `cli/sonar`)를 MCP(Model Context Protocol) 서버로 감싼다. `sonar-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

자체 설치형(SonarQube Server)과 SonarQube Cloud를 같은 툴로 쓴다. 어느 인스턴스를 볼지는 `sonar-cli` 프로필이 정하고, 모든 툴의 `profile` 입력으로 고른다. `sonar-cli`가 조회 전용이라 노출 툴 전부 읽기 전용이다.

## 사전 준비

`sonar-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 — `go-platform-cli` 소스를 체크아웃해 `cli/sonar`에서 `./build.sh`로 빌드
- `SONARQUBE_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`sonar-cli` 자체의 설정(`~/.sonar-cli/config.yaml` 또는 `SONAR_CLI_*` 환경변수)이 되어 있어야 한다 — Server/Cloud 프로필 예와 토큰 발급 위치는 `go-platform-cli`의 `cli/sonar/README.md`를 따른다. 이 서버는 자격증명을 다루지 않는다.

## 빌드 및 설치

```bash
./build.sh
```

## 툴 (7개, 전부 읽기 전용)

| 툴 | sonar-cli 호출 | 비고 |
|---|---|---|
| `project_list` | `project list` | 프로젝트 키 찾기 |
| `quality_gate_status` | `qualitygate status <project>` | 실패한 조건(지표·기준값·실제값) |
| `issue_list` | `issue list <project>` | 기본: 새 코드 + 심각도 HIGH 이상, 50건. `new_code=false`·`severity=ALL`·`limit`으로 넓힘 |
| `measures` | `measure get <project>` | 커버리지·버그·취약점·코드 스멜·중복 |
| `coverage_files` | `coverage files <project>` | 미커버 줄 많은 파일 순, 기본 새 코드·20개 |
| `uncovered_lines` | `coverage lines <fileKey>` | 미커버 줄 번호만(소스 본문 없음) |
| `rule_view` | `rule view <ruleKey>` | 규칙 설명과 고치는 법 |

프로젝트를 다루는 툴은 `branch` 또는 `pull_request`(둘 중 하나)를 받는다. 비면 기본 브랜치다.

## 사용 흐름

품질 게이트 실패 → `quality_gate_status` → `issue_list`(새 코드) / `coverage_files` → `uncovered_lines` → 로컬에서 테스트 보강·수정 → `rule_view`로 고치는 법 확인.

## 하이브 설정 표준 (`config` 명령)

`sonarqube-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `sonar-cli`의 설정 파일(`~/.sonar-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `token`.
- 칸: `url`(text, 필수, 기본 `http://localhost:9000`)·`token`(secret, 필수)·`type`(choice `server|cloud`)·`organization`(text, Cloud일 때 필수).
- 프로필 `default`는 항상 `default` 섹션(`default.url` 등)이고 나머지는 `profiles.<이름>`이다. 기본 프로필은 언제나 `default`라서 다른 프로필에 `default:true`를 보내도 파일에 쓰지 않는다.
- `config schema|get|export|apply`는 `sonar-cli` 없이 동작한다. `config verify [--profile <이름>]`만 `sonar-cli project list`를 실행해 연결을 확인한다(실패는 `ok:false`, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다(없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다). `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 새 프로필에 필수 값이 없으면 아무것도 쓰지 않고 오류다. 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
