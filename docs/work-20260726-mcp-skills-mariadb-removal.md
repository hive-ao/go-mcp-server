# MCP Skill 추가와 MariaDB 폴링 서버 제거

## 목적

- tool 수가 많고 다단계 워크플로우가 필요한 CLI 어댑터형 MCP 서버에 Agent Skill을 제공한다.
- 더 이상 유지하지 않는 `mariadb-poll-mcp`를 코드와 활성 구성에서 제거한다.

## 범위

### MCP Skill

- [x] `skills/gitlab-mcp/SKILL.md`
- [x] `skills/dooray-mcp/SKILL.md`
- [x] `skills/git-mcp/SKILL.md`
- [x] `skills/github-mcp/SKILL.md`
- [x] `skills/grafana-mcp/SKILL.md`
- [x] 루트 README에 Skill 설치·연결 안내 추가

poll/webhook MCP 서버는 공통 tool 3개(`list_events`, `get_status`,
`wait_for_event`)만 제공하며 tool schema만으로 선택과 호출이 충분하다.
전역 MCP Skill 지침에 따라 형식적인 Skill은 만들지 않는다.

### MariaDB 폴링 서버 제거

- [x] `services/mariadb-poll-mcp` 삭제
- [x] `go.work`, `Makefile`, `Procfile`, GitLab CI에서 모듈 제거
- [x] README와 현행 설계 문서에서 서비스·실행 안내 제거
- [x] 다른 현행 코드·문서의 MariaDB 전용 설명을 현재 폴링 서비스 기준으로 정리

완료된 과거 작업 계획과 변경 이력은 당시 사실을 보존하므로 삭제하거나
소급 수정하지 않는다.

## 검증

- [x] 삭제된 서비스가 활성 빌드·실행 구성에 남아 있지 않음
- [x] Skill frontmatter와 MCP tool 이름이 현재 구현과 일치
- [x] `make build`
- [x] `make test`
- [x] `go vet` 모듈 순회
