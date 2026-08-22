# 작업 계획: gitlab-mcp에 `mr_merge` 추가

## 배경

`mr_merge`는 누락이 아니라 **2026-07-13에 의도적으로 제외한 결정**이었다(`docs/mcp-design.md` "노출 툴
범위 › gitlab-mcp" 제외 문단). 근거는 둘이었다.

1. GitLab에 병합 취소 API가 없어 MR 상태를 되돌릴 수 없다.
2. `--agent` 모드가 CLI의 확인 프롬프트를 항상 생략하는 구조라, AI가 확인 없이 실행하게 되는 유일한
   되돌리기-어려운 쓰기 명령이었다.

그 문단이 "필요해지면 별도 작업으로 재검토한다"로 끝난다. **이 작업이 그 재검토이며, 사용자 승인으로
포함으로 전환한다(2026-08-23).**

전환 근거는 **"되돌릴 수 없다"를 위험으로 등급화한 것이 과했다**는 것이다(사용자 지적). 이 저장소가 이미
쓰는 기준은 "코드·히스토리를 파괴하는가"이고(`mcp-design.md`의 `release_create` 문단), 병합은 커밋을
추가할 뿐이라 revert로 되돌린다. 되돌릴 수 없는 것은 MR 오브젝트의 상태이고, 지켜야 할 대상인 코드는
되돌릴 수 있다. 게다가 `main` push는 검증 전용 빌드만 돌고 `publish`/`deploy`가 전부 수동 승인이라 병합이
운영에 닿는 경로도 없다. 따라서 `mr_close`·`pipeline_retry`와 같은 **보통의 쓰기 등급**으로 다룬다.

**같은 날 갈렸던 `github-mcp`의 `pr_merge`가 선례다.** 되돌릴 수 없다는 점이 동일한데 사용자 확인을 거쳐
포함됐고(`mcp-design.md` "github-mcp" 절), `--yes`를 항상 붙이고 Description에 `IRREVERSIBLE` 경고를 두는
형태다. 그 패턴을 그대로 따른다.

**`go-gitlab-cli`는 변경하지 않는다.** `mr merge`가 `v0.1.0`부터 구현·배선 완료 상태다
(`internal/cli/mr/merge.go`, `mr.go`의 `AddCommand`). 옵션 6개와 `--yes`가 전부 있고 핀 버전
`GITLAB_CLI_VERSION`(`v0.3.1`)에도 포함된다. **`mr_approve`도 CLI·MCP 양쪽에 이미 있어 손대지 않는다.**

## 작업 항목

- [x] `internal/tools/mr.go` — `MRMergeInput` 신설. `project`/`iid` + CLI 플래그 6개 대응
      (`squash`, `remove_source_branch`, `merge_commit_message`, `squash_commit_message`, `sha`,
      `merge_when_pipeline_succeeds`)
- [x] `internal/tools/mr.go` — `mr_merge` 등록. `--yes`를 항상 붙이고 Description에 되돌릴 수 없음을 명시
- [x] `internal/tools/register_test.go` — `wantCount` 78 → 79
- [x] `docs/mcp-design.md` — 화이트리스트 표에 `mr_merge` 행 추가(등급: 쓰기, **되돌릴 수 없음**)
- [x] `docs/mcp-design.md` — **제외 근거 문단 개정.** 제외였던 사실과 전환 근거·날짜를 함께 남긴다.
      기록을 지우지 않는다 — 왜 한 번 제외됐는지가 다음 판단에 필요하다
- [x] `services/gitlab-mcp/README.md` — 노출 tool 목록에 추가
- [x] `skills/gitlab-mcp/SKILL.md` — 목록에 추가
- [x] `CHANGELOG.md`, `changelog/20260823.md` — 코드 변경이 있으므로 작성

## 완료 기준

- [x] `go build ./...` / `go vet ./...` / `go test ./...` 통과 (`services/gitlab-mcp`)
- [x] `register_test.go`의 tool 개수 검증 통과
- [x] `mr_merge`의 Description에 "사용자가 요청했을 때만 병합한다"가 담겨 있다 — 근거는 위험이 아니라
      **권한**이다(병합 준비 판단은 리뷰어 몫). 리뷰 흐름의 다음 단계로 추론해 자동 호출하지 않게 한다

## 비고

파괴적 도구를 막는 코드 게이팅은 이 저장소에 없다. 삭제류만 `climcp.RegisterRefusedTool`로 항상-거부
스텁이 되고(`mcp-design.md` "삭제 명령 처리"), 그 외 쓰기는 등급 판단 후 그대로 노출한다.

`github-mcp`의 `pr_merge` Description은 아직 `IRREVERSIBLE` 경고 형태로 남아 있다 — 위 판단을 적용하면
함께 정리할 대상이지만 이번 범위 밖이다.
