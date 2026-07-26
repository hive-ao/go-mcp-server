---
name: git-mcp
description: Use when the user needs to inspect or update many local Git repositories at once through the git MCP server, such as checking status, pulling or fetching multiple repositories, comparing changes, switching existing branches, or cloning a configured group. Destructive reset, clean, force-push, and remote-branch deletion tools always refuse execution.
---

# git-mcp

여러 로컬 Git 저장소에 같은 작업을 수행하는 MCP 서버다.

## 사전 확인

`git` MCP 서버가 연결되어 있는지 확인하고 대상 `base_dir` 범위를
구체적으로 정한다. 넓거나 모호한 경로를 임의로 사용하지 않는다.

## tool 선택

- 상태·이력·변경: `repo_status`, `repo_log`, `repo_diff`
- 브랜치·리모트: `repo_branch_list`, `repo_remote_list`
- 원격 동기화: `repo_fetch`, `repo_pull`
- 기존 브랜치 전환: `repo_checkout`
- 설정 기반 일괄 복제: `repo_clone`

## 결과 판정

호출 자체가 성공해도 일부 저장소는 실패하거나 차단될 수 있다. 반드시
저장소별 결과 배열의 `success`, `blocked`, 오류 내용을 확인해 성공과
실패를 나누어 보고한다.

## 대표 워크플로우

### 여러 저장소 안전하게 갱신

1. `repo_status`로 수정 파일과 현재 브랜치를 확인한다.
2. 변경이 있는 저장소와 실패한 저장소를 분리한다.
3. 안전하게 갱신 가능한 범위에만 `repo_fetch` 또는 `repo_pull`을
   수행한다.
4. 결과 배열을 다시 확인하고 저장소별 결과를 보고한다.

## 안전 경계

- `repo_reset_hard`, `repo_clean_force`, `repo_push_force`,
  `repo_push_delete`는 항상 거부된다.
- 새 브랜치 생성은 지원하지 않으며 `repo_checkout`은 기존 브랜치
  전환에만 사용한다.
- 한 저장소에만 필요한 특수 작업을 여러 저장소 범위로 확대하지 않는다.
