# 작업 계획: gitlab-mcp/github-mcp에 파이프라인/워크플로우 재시도·취소·로그 툴 추가

## 배경

`go-integrations-sdk`(pkg/gitlab v0.10.0, pkg/github v0.7.0) → `go-gitlab-cli`(v0.2.0)/`go-github-cli`(v0.2.0) 순서로 job 재시도·취소·로그 조회 기능이 이미 채워졌다(오늘, `go-integrations-sdk` 세션). CLAUDE.local.md의 "SDK → CLI → MCP" 순서에 따라 이 저장소가 마지막 단계다.

**CLI 쪽 변경이 파괴적이었다는 점이 중요하다** — `pipeline job <job-id>`/`pipeline jobs <id>`가 `pipeline job view <job-id>`/`pipeline job list <id>`로, `run job <job-id>`/`run jobs <id>`가 `run job view <job-id>`/`run job list <id>`로 바뀌었다. 이 저장소의 `services/gitlab-mcp/internal/tools/pipeline.go`(`pipeline_jobs`/`pipeline_job` 툴)와 `services/github-mcp/internal/tools/run.go`(`run_jobs`/`run_job` 툴)가 옛 CLI 서브커맨드(`pipeline jobs`/`pipeline job <id>`, `run jobs`/`run job <id>`)를 그대로 호출하고 있어, **CLI를 새 버전으로 교체하는 즉시 이 두 툴이 깨진다** — 단순 기능 추가가 아니라 리그레션 수정이 먼저다.

## 범위

1. **리그레션 수정(우선)**: `pipeline_jobs`/`pipeline_job`/`run_jobs`/`run_job` 4개 툴의 CLI 호출 인자를 새 서브커맨드(`pipeline job list`/`pipeline job view`/`run job list`/`run job view`)로 갱신한다. 툴 이름(MCP 인터페이스)은 바꾸지 않는다 — CLI 내부 구조가 바뀐 것이지 MCP 계약이 바뀐 게 아니다.
2. **신규 툴 추가**: `docs/mcp-design.md`의 "새 CLI 명령이 추가되어도 자동으로 MCP 툴이 되지 않는다" 원칙에 따라, 아래 신규 CLI 명령을 화이트리스트에 명시적으로 추가한다.
   - gitlab-mcp: `pipeline_retry`(`pipeline retry`), `pipeline_cancel`(`pipeline cancel`), `pipeline_job_retry`(`pipeline job retry`), `pipeline_job_cancel`(`pipeline job cancel`), `pipeline_job_trace`(`pipeline job trace`)
   - github-mcp: `run_rerun`(`run rerun`), `run_cancel`(`run cancel`), `run_job_rerun`(`run job rerun`), `run_job_log`(`run job log`)
   - 위험도 판단: `mr_merge`/`pr_merge`가 "되돌릴 수 없어 별도 논의"했던 것과 달리, 재시도/취소는 서로 되돌릴 수 있어(재시도→취소, 취소→재시도) `mr_close`/`issue_close`류(쓰기지만 화이트리스트에 바로 포함)와 같은 등급으로 포함한다 — 별도 사용자 재확인 없이 진행(오늘 SDK/CLI 세션에서 이미 "취소는 위험하지 않다"는 판단이 여러 번 확인됨).
3. **로컬 바이너리 갱신**: `services/gitlab-mcp/build.sh`/`services/github-mcp/build.sh`를 재실행해 `~/.local/bin/gitlab-cli`/`~/.local/bin/github-cli`를 v0.2.0으로 갱신한다 — MCP는 PATH의 바이너리를 그대로 spawn하므로, 코드만 고치고 로컬 바이너리가 예전 버전이면 여전히 동작하지 않는다.

## 작업 항목

### services/gitlab-mcp/internal/tools/pipeline.go

- [x] `pipeline_jobs` 핸들러: `["pipeline", "jobs", id]` → `["pipeline", "job", "list", id]`
- [x] `pipeline_job` 핸들러: `["pipeline", "job", jobID]` → `["pipeline", "job", "view", jobID]`
- [x] `pipeline_retry`(신규) — `PipelineViewInput` 재사용(ID만 필요), `["pipeline", "retry", id]`
- [x] `pipeline_cancel`(신규) — `["pipeline", "cancel", id]`
- [x] `pipeline_job_retry`(신규) — `PipelineJobInput` 재사용, `["pipeline", "job", "retry", jobID]`
- [x] `pipeline_job_cancel`(신규) — `["pipeline", "job", "cancel", jobID]`
- [x] `pipeline_job_trace`(신규) — `["pipeline", "job", "trace", jobID]`

### services/github-mcp/internal/tools/run.go

- [x] `run_jobs` 핸들러: `["run", "jobs", id]` → `["run", "job", "list", id]`
- [x] `run_job` 핸들러: `["run", "job", jobID]` → `["run", "job", "view", jobID]`
- [x] `run_rerun`(신규) — `RunViewInput` 재사용, `["run", "rerun", id]`
- [x] `run_cancel`(신규) — `["run", "cancel", id]`
- [x] `run_job_rerun`(신규) — `RunJobInput` 재사용, `["run", "job", "rerun", jobID]`
- [x] `run_job_log`(신규) — `["run", "job", "log", jobID]`

### 테스트

- [x] `services/gitlab-mcp/internal/tools/register_test.go`의 `wantCount`(41 → 46)
- [x] `services/github-mcp/internal/tools/register_test.go`의 `wantCount`(39 → 43)

### 문서

- [x] `docs/mcp-design.md` — gitlab-mcp/github-mcp 화이트리스트 표 갱신(`pipeline_jobs`/`pipeline_job`/`run_jobs`/`run_job`의 "CLI 명령" 열을 새 서브커맨드로 수정, 신규 9개 툴 행 추가), 위험도 판단 근거 기술

### 로컬 바이너리 반영

- [x] `./services/gitlab-mcp/build.sh` 재실행
- [x] `./services/github-mcp/build.sh` 재실행

## 완료 기준

- [x] `go build ./...`/`go vet ./...`/`go test ./...`(두 서비스 모듈) — 클린
- [x] `~/.local/bin/gitlab-cli`/`~/.local/bin/github-cli`/`~/.local/bin/gitlab-mcp`/`~/.local/bin/github-mcp` 재설치 완료, `gitlab-cli pipeline job trace --agent --json`로 설치된 바이너리 직접 호출 확인
- [ ] MCP 클라이언트(Claude Code)로 새 세션 시작 후 `pipeline_job_trace`/`run_job_log` 등 실제 호출 확인 — 현재 세션은 이미 로드된 이전 MCP 프로세스를 쓰고 있어(README "4. 세션 재시작 필요" 참고), 다음 세션 시작 시 사용자가 확인
