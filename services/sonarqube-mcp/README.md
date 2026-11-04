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
