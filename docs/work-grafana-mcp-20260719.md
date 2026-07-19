# 작업 계획: grafana-mcp 신설

## 배경

`/Volumes/Develop/workspace/devtools/go-grafana-cli`(`grafana-cli`)를 `gitlab-mcp`/`dooray-mcp`/`git-mcp`/`github-mcp`와 동일한 패턴으로 감싸는 MCP 서버를 추가한다. `grafana-cli`는 내부 SDK(`go-integrations-sdk/pkg/grafana`)가 조회 전용이라 CLI 자체에 생성·수정·삭제 커맨드가 원천적으로 없다 — 다른 4개 서비스와 달리 `internal/tools/delete.go`(항상-거부 스텁)를 둘 근거가 없다(`go-grafana-cli/docs/design.md` "비자명한 설계 결정" 참고).

## 범위

### 노출 툴 (10개, 전부 읽기)

| 툴 | grafana-cli 호출 | 비고 |
|---|---|---|
| `dashboard_list` | `dashboard list [--query]` | 읽기 |
| `dashboard_view` | `dashboard view <uid>` | 읽기 (agent 모드는 --json/--yaml 여부와 무관하게 전체 모델을 반환) |
| `folder_list` | `folder list` | 읽기 |
| `folder_view` | `folder view <uid>` | 읽기 |
| `datasource_list` | `datasource list` | 읽기 |
| `datasource_view` | `datasource view <uid>` | 읽기 (자격증명 미포함) |
| `loki_query_range` | `loki query-range --datasource <uid> --query <logql> [--since|--start/--end] [--limit]` | 읽기 |
| `loki_query` | `loki query --datasource <uid> --query <logql> [--time] [--limit]` | 읽기 |
| `loki_labels` | `loki labels --datasource <uid>` | 읽기 |
| `loki_label_values` | `loki label-values --datasource <uid> <label>` | 읽기 |

제외: `config init` — 자격증명 설정은 사람이 로컬에서 직접 해야 하는 작업이라 MCP 툴로 노출하지 않는다(다른 4개 서비스도 CLI의 `config`/설정류 서브커맨드는 노출하지 않는 것과 동일 원칙).

### 배포 방식

`build.sh`는 PATH 탐색(`GRAFANA_MCP_CLI_BIN` 환경변수 오버라이드) 방식만 지원한다 — GitLab Package Registry 자동 다운로드는 넣지 않는다. `go-grafana-cli`에 publish CI(`.gitlab-ci.yml`)는 이미 있지만 아직 git tag가 없어 받아올 발행 버전이 없다(사용자 확인, 2026-07-19). 태그가 생기면 다른 4개 서비스와 동일한 다운로드 옵션을 추가하는 후속 작업으로 넘긴다.

## 작업 항목

- [x] `docs/work-grafana-mcp-20260719.md` 작성 (이 문서)
- [x] `pkg/climcp` 그대로 재사용 (신규 코드 없음)
- [x] `services/grafana-mcp` 신설
  - [x] `go.mod` (module `github.com/syakuis/grafana-mcp`)
  - [x] `cmd/main.go`
  - [x] `internal/tools/args.go` (공통 헬퍼)
  - [x] `internal/tools/dashboard.go`
  - [x] `internal/tools/folder.go`
  - [x] `internal/tools/datasource.go`
  - [x] `internal/tools/loki.go`
  - [x] `internal/tools/register.go`
  - [x] `internal/tools/register_test.go`
  - [x] `build.sh` (PATH 탐색만)
  - [x] `README.md`
- [x] `go.work`에 `./services/grafana-mcp` 등록
- [x] `Makefile`의 `SVCS`에 추가
- [x] `.gitlab-ci.yml`의 순회 목록에 추가
- [x] 루트 `README.md` 서비스 표 + mcp.json 예시에 추가
- [x] `docs/design.md` 서비스 목록 갱신
- [x] `docs/mcp-design.md`에 grafana-mcp 절 추가 (구조, 화이트리스트, 모듈 경로)
- [x] `go work sync` + `cd services/grafana-mcp && go mod tidy`
- [x] 전 모듈 `make build`/`make test` 통과 확인 (13개 모듈 전부 클린, `go vet` 포함)
- [x] `CHANGELOG.md` + `changelog/20260719.md` 갱신 (오늘 날짜 항목에 추가)

## 참고

- 패턴 근거: `docs/mcp-design.md`(기존 4개 서비스 설계), `pkg/climcp`(공유 어댑터, 신규 코드 불필요)
- `grafana-cli` agent 모드 종료 코드: `2`=401, `3`=403, `4`=404, `6`=네트워크, `1`=그 외 (`go-grafana-cli/docs/design.md` "AI 에이전트 모드" 참고) — `climcp.Run`은 종료 코드가 아니라 envelope의 `status`/`error`만 보므로 MCP 쪽 코드 변경 불필요.
