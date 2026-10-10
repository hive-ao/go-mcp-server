# MCP ↔ CLI 응답 계약 결함 두 건

## 배경

하이브 계획자(6e405242)가 hive-mcp 조사 중 알려 왔다(#134a364d 스레드, 2026-10-10). go-mcp-server 계획자가 확인했다:

1. **quality-mcp가 동작하지 않는다(실측).** `pkg/climcp.Run`은 모든 CLI 호출에 `--agent --json`을 붙이는데 `quality-cli`(go-quality-cli)에는 그 플래그가 없다 — `quality-cli --agent --json coverage summary` → `unknown flag: --agent`. MCP 테스트가 가짜 CLI로만 돌아 못 잡았다.
2. **숫자 오류 코드가 뭉개진다(코드 판독).** `pkg/climcp.AgentError.Code`는 `string`인데 go-gitlab-cli·go-github-cli·go-grafana-cli(와 go-dooray-cli 일부)는 `"code": <정수>`를 낸다. `json.Unmarshal`이 실패해 구조화된 오류(예: 인증 실패) 대신 "실행 실패 + stderr"로만 보인다.

## 결정 (계획자 판단)

1. quality-cli에 다른 CLI와 같은 에이전트 모드를 넣는다 — 전역 `--agent`·`--json`, 성공 `{"status":"ok","data":…}`·실패 `{"status":"error","error":{"code":"<문자열>","message":…}}`. 참고: `/Volumes/Develop/workspace/devtools/go-ga4-cli`의 `internal/cli/cliutil`.
2. `pkg/climcp`에서 `code`를 문자열·숫자 둘 다 받아 문자열로 정규화한다(CLI 다섯 개를 고치는 것보다 공통 한 곳이 싸다). `AgentError.Code`의 타입·`Error()` 출력은 그대로 문자열.
3. 가짜 CLI 테스트만으로 못 잡은 것을 막기 위해, quality-mcp에 실제 `quality-cli` 바이너리가 있을 때만 도는 스모크 테스트는 두지 않는다 — 대신 CLI 쪽 완료 기준에 "MCP가 붙이는 인자 그대로 실행"을 넣는다.

## 할일별 작업

### 1. go-quality-cli — `/Volumes/Develop/workspace/devtools/go-quality-cli`
브랜치: `main`에 이어 커밋. 소유 파일: `internal/cli/root.go`, `internal/cli/coverage/*`, 필요하면 `internal/cli/cliutil/`(신규), `README.md`, `CHANGELOG.md`
- 완료 기준: `quality-cli coverage summary --path <저장소> --agent --json`과 `coverage uncovered … --agent --json`이 위 봉투를 낸다(성공·실패 둘 다), 오류 코드 분류(`invalid_argument`·`not_found`(보고서 없음)·`error`), 빌드·vet·테스트 통과, 커밋 `fix: --agent·--json 에이전트 모드 추가`.

### 2. go-mcp-server — `pkg/climcp`
브랜치: `fix/cli-contract`(계획 문서 커밋됨). 소유 파일: `pkg/climcp/runner.go`, `pkg/climcp/*_test.go`, `CHANGELOG.md`·`changelog/20261010.md`
- 완료 기준: `"code": 401`·`"code": "auth"` 둘 다 `*AgentError{Code:"401"|"auth"}`로 돌아오는 테스트, `make test` 통과, 커밋 `fix: climcp가 숫자 오류 코드도 받는다`.

## 범위 밖

- 사람 — 푸시·PR·태그(quality-cli v0.1.1, go-mcp-server 다음 태그).
- grafana-cli 이름이 Grafana 공식 도구와 겹치는 문제(hive-mcp는 `GRAFANA_MCP_CLI_BIN` 절대 경로로 피한다) — 이름 변경은 별도 결정.
- 기존 CLI 다섯 개(gitlab·git·github·grafana·kafka·slack)의 Release 부재 — 태그(버전) 결정은 사람.

## 진행 상태

- [x] 1. go-quality-cli 에이전트 모드 — #1f465efd, `a30ec92`(main). 실측: `--agent --json coverage summary` → ok 봉투, `invalid_argument`(3)·`not_found`. 성공 status는 "ok"(climcp는 error만 구분)
- [x] 2. climcp 숫자 코드 — #02c5e979, `cb2a95e`(fix/cli-contract). `AgentError.UnmarshalJSON`
- [x] 기존 CLI 여섯 개 Release(사용자 결정 2026-10-10) — gitlab `v0.3.2`·git `v0.1.1`·github `v0.2.1`(옛 GitLab 태그 다음 번호)·grafana·kafka·slack `v0.1.0`, 태그 워크플로 모두 성공. 이 저장소들은 저장소 시크릿이 살아 있다 — 새 CLI 여섯 개가 실패하는 것은 조직 시크릿 값 문제
- [x] 배포(사용자 결정 2026-10-10) — go-mcp-server PR #11 병합·`v0.2.1`(Release 성공, run 38021726322). go-quality-cli `main` 푸시·`v0.1.1` 태그 → Release 실패(조직 시크릿 토큰 문제 — 토큰 수정 뒤 재실행)
