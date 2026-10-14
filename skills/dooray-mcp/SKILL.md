---
name: dooray-mcp
description: Use when the user needs to work with Dooray projects, posts, workflows, tags, wiki pages, comments, drive files, members, or messenger through the dooray MCP server. Use for creating and updating tasks or wiki pages, changing workflow state, managing tags, uploading/downloading drive files, and sending requested messages. Delete-shaped tools always refuse execution.
---

# dooray-mcp

Dooray 프로젝트·업무·워크플로·태그·위키·댓글·드라이브·메신저를 MCP
tools로 다룬다.

## 사전 확인

`dooray` MCP 서버가 연결되어 있는지 확인한다. 인증이나 연결 오류가 나면
내부 CLI를 직접 호출하지 말고 서버 운영자에게 `dooray-cli` 설정을
확인하도록 안내한다.

## 사용자(프로필) 고르기

토큰(사용자)이 여럿일 수 있다. 모든 tool(삭제 거부 스텁 제외)은 선택 입력
`profile`을 받고, 생략하면 기본 프로필이다. 사용자가 다른 사람·계정으로
하라고 하면 먼저 `profile_list`로 이름·호스트를 확인해 `profile`에 넣는다.
메신저·댓글·업무 생성은 그 프로필 토큰 주인의 이름으로 나가므로, 누구 이름인지
헷갈리면 같은 `profile`로 `member_me`를 먼저 호출해 확인한다. 목록에 없는
프로필이면 토큰을 대신 만들지 말고 운영자에게 프로필 추가를 안내한다.

## tool 선택

- 프로젝트·업무 조회: `project_list`, `project_get`, `post_list`,
  `post_get`, `post_children`
- 업무 작성·상태 변경: `post_create`, `post_update`, `post_done`,
  `post_workflow`, `post_comment_*`
- 담당자·단계 탐색: `member_project_list`, `milestone_list`,
  `milestone_get`
- 단계 관리: `milestone_create`, `milestone_update`
- 태그·워크플로: `tag_list`, `tag_get`, `tag_create`,
  `tag_group_update`, `post_tag_set`, `workflow_list`
- 위키: `wiki_list`, `wiki_get`, `wiki_create`, `wiki_update`,
  `wiki_comment_*`
- 드라이브 조회: `drive_list`, `drive_get`, `drive_changes`,
  `drive_file_list`, `drive_file_get`
- 드라이브 파일 조작: `drive_file_upload`, `drive_file_download`,
  `drive_file_update`, `drive_file_rename`, `drive_file_copy`,
  `drive_file_move`, `drive_folder_create`
- 드라이브 공유링크: `drive_shared_link_create`, `drive_shared_link_list`,
  `drive_shared_link_get`, `drive_shared_link_update`
- 메신저·사용자: `messenger_send`, `messenger_dm`,
  `messenger_channel_list`, `messenger_channel_members`, `member_me`, `member_search`

## 대표 워크플로우

### 업무 등록과 상태 변경

1. `project_get`으로 대상 프로젝트를 확인한다.
2. 담당자가 필요하면 `member_project_list`, 단계가 필요하면
   `milestone_list`로 ID를 조회한다.
3. `post_create`로 제목·본문과 담당자·참조자·단계·만기일 등을 등록한다.
4. 상태 변경이 필요하면 `workflow_list`로 workflow ID를 조회한다.
5. `post_workflow`에 조회한 ID를 전달한다.
6. 필요한 후속 설명은 `post_comment_create`로 남긴다.

### 상위·하위 업무 조회

1. `post_get`으로 현재 업무와 상위 업무 정보를 확인한다.
2. `post_children`으로 직접 하위 업무를 조회한다.
3. 이 서버는 상위·하위 관계 설정이나 프로젝트 간 이동을 노출하지 않는다.

### 업무 태그 변경

1. `post_get`으로 현재 업무와 태그를 확인한다.
2. `tag_list`로 사용할 태그 ID를 찾는다.
3. `post_tag_set`은 기존 태그 전체를 교체하므로 유지할 기존 태그와 새
   태그를 모두 전달한다.

### 드라이브 파일 업로드·다운로드

1. 프로젝트 드라이브에 올리려면 `project`(프로젝트 코드)를 전달한다.
   개인 드라이브 등 다른 드라이브면 `drive_list`/`drive_get`으로
   `drive_id`를 먼저 확인한다.
2. 업로드할 폴더가 루트가 아니면 `drive_file_list`로 대상 폴더 ID를
   찾는다.
3. `drive_file_upload`에 `file_name`과 `content_base64`(파일 내용을
   base64로 인코딩한 값)를 전달한다.
4. 파일을 받아야 하면 `drive_file_download`를 호출한다 — 결과의
   `content_base64`를 디코드하면 실제 파일 내용이다.
5. 기존 파일에 새 버전을 올리려면 `drive_file_update`(file_id
   필요, drive_id는 자동 조회되므로 몰라도 됨)를 쓴다.

## 안전 경계

- 삭제형 tool은 항상 거부된다. 다른 경로로 우회하지 않는다.
- `messenger_send`와 `messenger_dm`은 실제 메시지를 발송하므로 사용자가
  대상과 내용을 요청한 경우에만 호출한다.
- `post_tag_set`과 workflow 변경 전에는 현재 상태를 먼저 조회한다.
- `post_update`의 assignees, cc_members, tags는 전달하면 전체 목록을
  교체한다. 기존 값을 유지하려면 `post_get` 결과와 합쳐 전달한다.
- 첨부파일 목록·다운로드, 업무 템플릿, 프로젝트 간 업무 이동,
  상위·하위 관계 변경은 지원 범위가 아니다.
- `drive_file_move`에 `dest_folder_id: "trash"`를 전달하면 휴지통으로
  이동할 뿐 영구삭제가 아니다 — 되돌리려면 원래 폴더 ID로 다시
  호출한다. 영구삭제·공유링크 삭제는 `drive_file_delete`/
  `drive_shared_link_delete`로 시도해도 항상 거부되며, 사람이 Dooray
  웹에서 직접 해야 한다.
