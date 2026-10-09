---
name: quality-mcp
description: Use when the user wants to raise test coverage of their changes through the quality MCP server — see overall/per-file line coverage, or find which changed lines no test executed so tests can be written for exactly those lines. Reads existing coverage reports only; it does not run tests.
---

# quality-mcp

테스트 커버리지 보고서를 읽어, 바뀐 줄 중 테스트가 지나가지 않은 곳을 찾는다.

## 흐름

1. 셸에서 프로젝트의 평소 명령으로 커버리지 보고서를 만든다(`go test -coverprofile=cover.out ./...`, `./gradlew test jacocoTestReport`, `vitest --coverage` 등). 이 서버는 테스트를 실행하지 않는다.
2. `coverage_uncovered_changes`(`path`는 저장소 루트의 절대 경로) — 바뀐 줄 중 실행 안 된 줄이 `Foo.java: 12-15, 40` 형태로 나온다. `base`는 기본 `origin/main`이고 커밋·미커밋·새 파일을 함께 본다.
3. 나온 줄을 로컬 파일에서 직접 열어, 그 줄을 지나는 테스트를 쓴다. 소스 본문은 응답에 없다.
4. 보고서를 다시 만들고 2번을 반복해 줄어든 것을 확인한다.

전체 상태가 궁금하면 `coverage_summary`(낮은 순)를 쓴다.

## 규칙

- 보고서를 못 찾는다는 오류는 보고서를 아직 안 만든 것이다 — 만든 뒤 다시 부르거나 `reports`로 경로를 준다.
- 실행 불가능한 줄(주석·선언)은 보고서에 없어 결과에서 빠진다. 커버리지 숫자를 맞추려고 테스트를 억지로 만들지 말고, 의미 있는 동작을 검증하는 테스트를 쓴다.
