---
name: sonarqube-mcp
description: Use when the user wants SonarQube (self-hosted Server or SonarQube Cloud) results through the sonarqube MCP server — why a quality gate failed, new-code issues, coverage of new code, which lines are uncovered, or how to fix a rule. The server is read-only; it cannot change issue status or create projects.
---

# sonarqube-mcp

SonarQube 분석 결과(품질 게이트·이슈·커버리지)를 조회 전용 MCP tools로 본다.

## 사전 확인

`sonarqube` MCP 서버가 연결되어 있는지 확인한다. 인스턴스(Server/Cloud)는 `sonar-cli` 프로필이
정하고 툴의 `profile`로 고른다. `auth` 오류면 토큰이 없거나 만료·권한 부족이다 — CLI 설정을
직접 바꾸려 하지 말고 사용자에게 `go-platform-cli/cli/sonar`의 「토큰 준비」 절차를 안내한다.

## tool 선택

- 프로젝트 키 찾기: `project_list`
- 실패 이유: `quality_gate_status` — 실패한 조건부터 본다.
- 이슈: `issue_list` — 기본이 "새 코드 + HIGH 이상 + 50건"이다. 전체가 필요할 때만 `new_code=false`·`severity=ALL`·`limit`으로 넓힌다.
- 수치: `measures`
- 커버리지: `coverage_files`로 파일을 고르고 `uncovered_lines`로 줄 번호를 얻는다. 소스 본문은 오지 않으니 로컬 파일을 읽는다.
- 고치는 법: `rule_view` — 이슈의 규칙 키로.
- PR 검증은 `pull_request`, 다른 브랜치는 `branch`(둘 중 하나).

## 대표 워크플로우

### PR의 품질 게이트가 실패했을 때

1. `quality_gate_status`(`pull_request`)로 실패한 조건을 확인한다.
2. 커버리지 조건이면 `coverage_files` → `uncovered_lines`, 이슈 조건이면 `issue_list`.
3. 로컬에서 테스트를 보강하거나 코드를 고친다. 이슈마다 `rule_view`로 고치는 법을 확인한다.
4. 사람이 분석을 다시 돌린 뒤 `quality_gate_status`로 확인한다.
