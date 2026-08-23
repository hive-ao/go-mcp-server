# 작업 계획: gitlab-mcp에 `pipeline_job_play` 추가

## 배경

파이프라인 수동 잡("when: manual", GitLab 웹 UI의 ▶ 재생 버튼)을 실행하는 기능이 SDK
(`go-integrations-sdk/pkg/gitlab/pipeline.go:115`의 `PlayJob`)에는 있었지만 `gitlab-cli`·`gitlab-mcp`
어느 쪽에도 배선되지 않아 누락돼 있었다(2026-08-23 사용자 확인).

**선행 조건:** `go-gitlab-cli`에 `pipeline job play <job-id>` 커맨드가 먼저 추가돼야 한다
([작업 문서](../../go-gitlab-cli/docs/work-20260823-pipeline-job-play.md)).

## 등급

`pipeline_job_retry`/`pipeline_job_cancel`과 동일한 **보통의 쓰기**다 — 잘못 실행해도 `pipeline_job_cancel`로
멈추거나 실패 후 `pipeline_job_retry`로 재시도할 수 있어 되돌릴 수 있다(2026-07-22 판단 근거,
`mcp-design.md:354`). `mr_merge`처럼 별도 사용자 승인 논의가 필요한 되돌릴 수 없는 쓰기가 아니다.

## 작업 항목

- [ ] `internal/tools/pipeline.go` — `pipeline_job_play` 등록. `PipelineJobInput`(기존 재사용)을 그대로 쓰고
      `args := []string{"pipeline", "job", "play", strconv.Itoa(in.JobID)}` 형태로 `pipeline_job_retry`를 그대로 본뜬다
- [ ] `internal/tools/register_test.go` — `wantCount` 79 → 80
- [ ] `docs/mcp-design.md` — 화이트리스트 표에 `pipeline_job_play` 행 추가(등급: 쓰기, 되돌릴 수 있음 —
      `pipeline_job_cancel`/`pipeline_job_retry`와 같은 이유)
- [ ] `services/gitlab-mcp/README.md` — 노출 tool 목록에 추가
- [ ] `skills/gitlab-mcp/SKILL.md` — 목록에 추가 (있으면)
- [ ] `CHANGELOG.md`, `changelog/20260823.md`

## 완료 기준

- [ ] `go build ./...` / `go vet ./...` / `go test ./...` 통과 (`services/gitlab-mcp`)
- [ ] `register_test.go`의 tool 개수 검증 통과 (80)
