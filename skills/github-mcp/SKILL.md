---
name: github-mcp
description: Use when the user needs to manage GitHub (github.com or a configured GitHub Enterprise profile) repositories, issues, pull requests, reviews, labels, Actions runs, files, or webhooks through the github MCP server. Use for reviewing a PR, investigating or recovering a failed Actions run, and managing issues or repository settings. Repository and label deletion always refuse; PR merge is irreversible and requires explicit user intent.
---

# github-mcp

GitHub의 저장소·이슈·PR·리뷰·라벨·Actions·웹훅을 MCP tools로
다룬다. GitHub Enterprise는 운영자가 그 호스트로 프로필을 설정해 둔 경우에만
`profile`로 다룬다.

## 사전 확인

`github` MCP 서버 연결을 확인하고 대상 저장소를 `owner/repo`로
명확하게 식별한다. 연결이나 인증 오류를 내부 CLI 직접 실행으로 우회하지
않는다.

## 계정·호스트(프로필) 고르기

GitHub 계정(토큰)이나 GitHub Enterprise 호스트가 여럿일 수 있다. 모든 tool(삭제 거부
스텁 제외)은 선택 입력 `profile`을 받고, 생략하면 기본 프로필이다. 사용자가 다른
계정·조직·Enterprise 호스트를 말하면 먼저 `profile_list`로 이름과 호스트를 확인해
`profile`에 넣는다. `pr_merge`처럼 되돌릴 수 없는 tool은 엉뚱한 계정으로 실행하지
않도록 프로필을 확인하고 부른다. 목록에 없는 계정·호스트면 설정을 대신 만들지 말고
운영자에게 프로필 추가를 안내한다.

## tool 선택

- PR 조회·리뷰: `pr_list`, `pr_view`, `pr_diff`, `file_get`,
  `pr_review_list`, `pr_review_create`
- PR 상태·댓글: `pr_create`, `pr_update`, `pr_close`, `pr_reopen`,
  `pr_merge`, `pr_comment_*`
- Actions 조사·복구: `workflow_list`, `run_list`, `run_view`,
  `run_jobs`, `run_job`, `run_job_log`, `run_rerun`, `run_job_rerun`
- Actions 중단: `run_cancel`
- 저장소·이슈·라벨: `repo_*`, `issue_*`, `issue_comment_*`, `label_*`
- 웹훅 적용: `webhook_apply`
- 프로필: `profile_list`

## 대표 워크플로우

### PR 코드리뷰

1. `pr_diff`로 변경 파일과 diff를 읽는다.
2. 문맥이 부족하면 `file_get`으로 해당 ref의 파일 전체를 읽는다.
3. 리뷰 내용을 정리한 뒤 `pr_review_create`로 리뷰와 인라인 댓글을 한
   번에 제출한다.
4. `pr_review_list`로 등록 결과를 확인한다.

### 실패한 Actions 실행 조사

1. `run_view`와 `run_jobs`로 실패 job을 식별한다.
2. `run_job_log`로 로그를 확인한다.
3. 일시적 실패이고 사용자가 복구를 요청했다면 `run_job_rerun` 또는
   `run_rerun`을 호출한다.

## 안전 경계

- `pr_merge`는 되돌릴 수 없고 확인 프롬프트도 서버 내부에서 생략되므로,
  사용자가 병합을 명시적으로 요청한 경우에만 호출한다.
- `repo_delete`와 `label_delete`는 항상 거부된다.
- `repo_create`, `repo_update`, `webhook_apply`는 실제 저장소 설정을
  변경하므로 대상과 변경 의도가 명확할 때만 호출한다.
- `run_cancel`은 실행 중 작업을 중단하므로 명시적인 중단 요청이 필요하다.
