---
name: gitlab-mcp
description: Use when the user needs to manage self-hosted GitLab projects, groups, merge requests, issues, labels, pipelines, milestones, releases, commits, files, or code review discussions through the gitlab MCP server. Use for reviewing an MR with reviewers assigned, searching issues/MRs/commits, tracking time on an issue, reporting a commit status from CI, browsing a repo's file tree, creating a release, investigating a failed pipeline, creating or updating issues, and posting comments. Merge is not exposed and deletion tools always refuse execution; release_create auto-creates the tag as a side effect if it doesn't already exist.
---

# gitlab-mcp

Self-hosted GitLab의 프로젝트·그룹·MR·이슈·라벨·파이프라인·댓글을 MCP
tools로 다룬다.

## 사전 확인

`gitlab` MCP 서버가 연결되어 있는지 확인한다. 연결이나 인증 오류가 나면
tool 호출을 반복하지 말고 서버 운영자에게 `gitlab-cli` 설치와 설정을
확인하도록 안내한다. 인증 오류(토큰 미설정/만료)라면 직접 토큰을
발급하려 하지 말고 `go-platform-cli/cli/gitlab` README의 "Personal Access Token
발급" 절차(웹 UI에서 사람이 직접 발급)를 안내한다 — 이 스택 어디에도
토큰 발급 기능은 없다. 내부 CLI를 직접 호출하거나 자격증명을 tool
인자로 우회 전달하지 않는다.

## 호스트(프로필) 고르기

GitLab 호스트가 여럿일 수 있다. 모든 tool은 선택 입력 `profile`을 받는다
(생략하면 기본 프로필). 호스트가 여럿으로 보이거나 사용자가 GitLab URL을
주면 먼저 `profile_list`로 이름·호스트를 확인해 그 호스트의 프로필을
`profile`에 넣는다. 프로필 목록에 없는 호스트면 토큰을 대신 만들지 말고
운영자에게 프로필 추가를 안내한다.

## tool 선택

- MR 조회·리뷰: `mr_list`, `mr_view`, `mr_diff`, `file_get`,
  `discussion_list`, `discussion_create`, `discussion_resolve`
- MR 상태·댓글: `mr_create`(담당자·리뷰어 다중 지정 가능), `mr_update`,
  `mr_close`, `mr_reopen`, `mr_approve`, `comment_*`
- MR 병합: `mr_merge` — 사용자가 요청했을 때만. 아래 "안전 경계" 참고
- 파이프라인 조사·복구: `pipeline_list`, `pipeline_view`,
  `pipeline_jobs`, `pipeline_job`, `pipeline_job_trace`, `pipeline_retry`,
  `pipeline_job_retry`, `pipeline_job_play`(manual job 실행)
- 파이프라인 중단: `pipeline_cancel`, `pipeline_job_cancel`
- 이슈·라벨: `issue_*`, `issue_comment_*`, `label_*`
- 프로젝트·그룹 조회: `project_list`, `project_view`, `group_list`
- 시간 추적: `mr_time_*`, `issue_time_*` (get/estimate/reset-estimate/
  spend/reset-spend)
- 변경 이력(read-only): `mr_events`, `issue_events` (`type`: label/
  state/milestone)
- 마일스톤: `milestone_list`, `milestone_view`, `milestone_create`,
  `milestone_update` (닫기는 `state=close`, delete 없음)
- 검색: `search_issues`, `search_mrs`, `search_commits`(프로젝트/그룹
  범위 필수), `search_projects`
- 커밋: `commit_list`, `commit_view`, `commit_compare`,
  `commit_comment_*`, `commit_status_*`(외부 CI 연동용)
- 릴리스: `release_list`, `release_view`, `release_create`(tag 없으면
  자동 생성 주의), `release_update`
- 저장소 탐색: `file_get`, `file_tree`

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

- `mr_merge`는 **사용자가 요청했을 때만 호출한다.** 위험해서가 아니라 병합할
  준비가 됐는지가 리뷰어의 판단이기 때문이다 — 리뷰·승인 흐름의 다음 단계로
  추론해서 자동으로 부르지 않는다. 확인 프롬프트를 타지 않으므로 호출하면 그
  즉시 병합된다. 병합 자체는 커밋을 추가할 뿐이라 revert로 되돌릴 수 있다.
  타이밍이 불확실하면 `merge_when_pipeline_succeeds`로 파이프라인 성공까지
  예약하거나, `sha`로 대상 커밋을 고정해 헤드가 바뀌었으면 실패하게 만든다.
- `project_delete`, `group_delete`, `mr_delete`, `comment_delete`,
  `discussion_delete`, `label_delete`는 항상 거부된다.
- cancel은 실행 중 작업을 중단하므로 사용자의 요청이나 명확한 복구
  절차가 있을 때만 호출한다.
- `pipeline_job_play`는 job이 실제로 manual(`when: manual`) 상태일 때만
  성공한다 — 이미 실행됐거나 다른 상태인 job에 호출하면 에러가 난다.
- `release_create`는 지정한 tag가 저장소에 없으면 `ref` 기준으로 **태그를
  자동 생성**하는 부작용이 있다. 의도한 태그인지 불확실하면 먼저
  `commit_view`/`commit_list` 등으로 확인하거나 사용자에게 물어본다.
