# 작업 계획: SDK/CLI 기능 확장에 맞춰 gitlab-mcp 도구 추가

## 배경

`go-integrations-sdk/pkg/gitlab v0.11.0` → `go-gitlab-cli v0.3.0` 순서로
MR 담당자·리뷰어 다중 지정/마일스톤/전역 검색/시간 추적/커밋/변경
이력/저장소 트리/Releases가 추가됐다. `docs/mcp-design.md`의 화이트리스트
원칙(읽기 전부 노출, 되돌릴 수 있는 쓰기 노출, 삭제류는 항상-거부)에 따라
gitlab-mcp에도 대응 tool을 추가한다.

## 작업 항목

- [x] `GITLAB_CLI_VERSION`을 `v0.3.0`으로 갱신
- [x] `mr.go`: `MRCreateInput`/`MRUpdateInput`을 `Assignees`/`Reviewers
      []string`, `MilestoneID`로 변경
- [x] `milestone.go` 신설 — milestone_list/view/create/update
- [x] `search.go` 신설 — search_issues/mrs/commits/projects
- [x] `timetrack.go` 신설 — `registerTimeTrack(entity)`로 mr/issue
      공유, get/estimate/reset-estimate/spend/reset-spend
- [x] `events.go` 신설 — `registerEvents(entity)`로 mr/issue 공유,
      read-only 라벨/상태/마일스톤 변경 이력
- [x] `commit.go` 신설 — list/view/compare/comment_list/comment_create/
      status_list/status_set
- [x] `release.go` 신설 — list/view/create/update.
      `release_create`는 tag 자동 생성 부작용을 Description에 명시
- [x] `file.go`에 `file_tree` 추가
- [x] `register.go`에 신규 registerX 호출 연결
- [x] `register_test.go`의 `wantCount`를 46 → 78로 갱신
- [x] `docs/mcp-design.md` 화이트리스트 표·비자명한 설계 결정 갱신
- [x] `services/gitlab-mcp/README.md` 노출 tool 목록 갱신
- [x] `skills/gitlab-mcp/SKILL.md` 갱신

## 완료 기준

- [x] `go build`/`go vet`/`go test ./...` 통과 (`services/gitlab-mcp`)
- [x] `register_test.go`의 tool 개수 검증 테스트 통과
