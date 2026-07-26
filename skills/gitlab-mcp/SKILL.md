---
name: gitlab-mcp
description: Use when the user needs to manage self-hosted GitLab projects, groups, merge requests, issues, labels, pipelines, files, or code review discussions through the gitlab MCP server. Use for reviewing an MR, investigating a failed pipeline, creating or updating issues, and posting comments. Merge is not exposed and deletion tools always refuse execution.
---

# gitlab-mcp

Self-hosted GitLab의 프로젝트·그룹·MR·이슈·라벨·파이프라인·댓글을 MCP
tools로 다룬다.

## 사전 확인

`gitlab` MCP 서버가 연결되어 있는지 확인한다. 연결이나 인증 오류가 나면
tool 호출을 반복하지 말고 서버 운영자에게 `gitlab-cli` 설치와 설정을
확인하도록 안내한다. 내부 CLI를 직접 호출하거나 자격증명을 tool 인자로
우회 전달하지 않는다.

## tool 선택

- MR 조회·리뷰: `mr_list`, `mr_view`, `mr_diff`, `file_get`,
  `discussion_list`, `discussion_create`, `discussion_resolve`
- MR 상태·댓글: `mr_create`, `mr_update`, `mr_close`, `mr_reopen`,
  `mr_approve`, `comment_*`
- 파이프라인 조사·복구: `pipeline_list`, `pipeline_view`,
  `pipeline_jobs`, `pipeline_job`, `pipeline_job_trace`, `pipeline_retry`,
  `pipeline_job_retry`
- 파이프라인 중단: `pipeline_cancel`, `pipeline_job_cancel`
- 이슈·라벨: `issue_*`, `issue_comment_*`, `label_*`
- 프로젝트·그룹 조회: `project_list`, `project_view`, `group_list`

## 대표 워크플로우

### MR 코드리뷰

1. `mr_diff`로 변경 파일과 diff ref를 확인한다.
2. 문맥이 부족하면 `file_get`에 head ref를 지정해 파일 전체를 읽는다.
3. 문제를 찾으면 `discussion_create`로 변경된 줄에 인라인 댓글을 작성한다.
4. `discussion_list`로 등록 결과와 기존 스레드를 확인한다.
5. 사용자가 요청한 경우에만 `discussion_resolve`로 해결 상태를 변경한다.

### 실패한 파이프라인 조사

1. `pipeline_view`와 `pipeline_jobs`로 실패한 job을 찾는다.
2. `pipeline_job_trace`로 실패 로그를 확인한다.
3. 원인이 일시적이고 사용자가 복구를 요청한 경우에만
   `pipeline_job_retry` 또는 `pipeline_retry`를 호출한다.

## 안전 경계

- MR 병합은 노출되지 않는다. 내부 CLI나 직접 API 호출로 우회하지 않는다.
- `project_delete`, `group_delete`, `mr_delete`, `comment_delete`,
  `discussion_delete`, `label_delete`는 항상 거부된다.
- cancel은 실행 중 작업을 중단하므로 사용자의 요청이나 명확한 복구
  절차가 있을 때만 호출한다.
