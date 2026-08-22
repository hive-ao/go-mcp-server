# 작업 계획: gitlab-mcp에 `mr_merge` 추가

## 배경

`mr_merge`는 누락이 아니라 **2026-07-13에 의도적으로 제외한 결정**이었다(`docs/mcp-design.md` "노출 툴
범위 › gitlab-mcp" 제외 문단). 근거는 둘이었다.

1. GitLab에 병합 취소 API가 없어 MR 상태를 되돌릴 수 없다.
2. `--agent` 모드가 CLI의 확인 프롬프트를 항상 생략하는 구조라, AI가 확인 없이 실행하게 되는 유일한
   되돌리기-어려운 쓰기 명령이었다.

그 문단이 "필요해지면 별도 작업으로 재검토한다"로 끝난다. **이 작업이 그 재검토이며, 사용자 승인으로
포함으로 전환한다(2026-08-23).** 위 두 근거는 사라지지 않았다 — 안전장치는 도구 Description의 경고
문구뿐이라는 것을 확인하고 승인받았다.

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
- [x] `mr_merge`의 Description에 "되돌릴 수 없음"과 "사용자가 명시적으로 병합을 요청했을 때만 호출"이
      담겨 있다 — 코드 게이팅이 없어 이 문구가 유일한 안전장치다

## 비고

파괴적 도구를 막는 코드 게이팅은 이 저장소에 없다. 삭제류만 `climcp.RegisterRefusedTool`로 항상-거부
스텁이 되고(`mcp-design.md` "삭제 명령 처리"), 그 외 쓰기는 등급 판단 후 그대로 노출한다. `mr_merge`는
**삭제류가 아니지만 되돌릴 수 없는** 첫 gitlab-mcp 도구다 — 이 등급이 새로 생기는 것이므로 화이트리스트
표에 그대로 표기한다.
