# quality-mcp — 커버리지(바뀐 줄 중 테스트가 안 지나간 줄) 조회 MCP

## 배경

요구(사용자 2026-10-09, 그대로): "소나큐브나 버그픽스? 파이어버그? 와 같으 커버리지나 클린코드 작성할 수 있게 가이드해주는것을 연동하여 코드 퀄리티를 높였으면 한다" · "전부다 하는 건 과할수있자나."

결정(사용자 2026-10-09): 1차는 **커버리지만**, 형식별 파서를 가진 **하나의** SDK·CLI·MCP로 만든다(`pkg/coverage` → `go-quality-cli` → `quality-mcp`). 버그 검출기(SpotBugs·ESLint·golangci-lint의 SARIF)·PMD·Checkstyle·SonarQube는 필요해질 때 같은 도구에 더한다.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **읽기만 한다.** 보고서는 프로젝트 빌드가 만든다(`./gradlew test jacocoTestReport`, `go test -coverprofile=cover.out ./...`, `vitest --coverage` 등). 이 도구는 테스트를 실행하지 않는다 — AI가 셸에서 기존 방식대로 돌리고, 이 도구로 결과를 읽는다.
2. **형식 4개**: JaCoCo XML, Cobertura XML, lcov(`lcov.info`), Go coverprofile. 파일 내용으로 자동 판별(`--format`으로 강제 가능).
3. **공통 모델**: 파일(저장소 루트 기준 상대 경로) → 줄 번호 → 실행 여부(+ 분기 정보가 있으면 놓친 분기 수). 보고서마다 경로 기준이 달라(JaCoCo는 패키지/소스파일, Go는 모듈 경로, lcov는 절대 경로일 수 있음) 저장소 루트·`go.mod` 모듈 경로·소스 루트(`src/main/java` 등)로 맞춘다.
4. **바뀐 줄 계산**: `git diff --unified=0 $(git merge-base <기준> HEAD)` **한 번**으로 커밋된 변경과 미커밋 변경을 함께 얻는다(기준 기본 `origin/main`, `--base`로 변경). diff 두 개(`<기준>...HEAD` + 미커밋)를 합치면 줄 번호가 어긋난다(SDK 작업자 지적, #afc37570). 아직 추적되지 않은 새 파일(`git ls-files --others --exclude-standard`)은 diff에 안 나오므로 파일 전체를 바뀐 줄로 본다. 추가·변경된 줄 ∩ 실행 가능한 줄 중 실행 안 된 줄을 돌려준다. 실행 불가능한 줄(주석·선언)은 보고서에 없으므로 자연히 빠진다.
5. **토큰 절약**: 출력은 파일별 줄 범위로 묶는다(`Foo.java: 12-15, 40`). 기본 최대 50개 파일. 소스 본문은 싣지 않는다 — AI가 로컬 파일을 직접 연다.
6. **보고서 위치**: `--report <경로>`(여러 개 가능), 비면 흔한 위치를 찾는다(`build/reports/jacoco/test/jacocoTestReport.xml`, `**/target/site/jacoco/jacoco.xml`, `coverage/lcov.info`, `coverage/cobertura-coverage.xml`, `cover.out`·`coverage.out`). 못 찾으면 "보고서를 먼저 만들어라 — 예: …" 오류.
7. 회사에 의존하지 않는다(`CLAUDE.md` 「회사에 의존하지 않는다」).

## CLI 명령 · MCP 툴

| MCP 툴 | CLI 명령 | 돌려주는 것 |
|---|---|---|
| `coverage_summary` | `coverage summary [--path] [--report]… [--limit]` | 전체·파일별 줄 커버리지(%)·실행/전체 줄 수, 낮은 순 |
| `coverage_uncovered_changes` | `coverage uncovered [--path] [--report]… [--base origin/main] [--limit]` | 바뀐 줄 중 실행 안 된 줄(파일별 줄 범위)·바뀐 실행 가능 줄 대비 비율 |

`--path`는 저장소 루트(기본: 현재 디렉터리). MCP 툴은 `path`를 필수로 받는다(MCP 서버의 작업 디렉터리가 대상 저장소라는 보장이 없다).

## 할일별 작업

### 1. SDK — `/Volumes/Develop/workspace/devtools/go-integrations-sdk`
브랜치: `feat/sdk-sonar-cloudflare-aws`에 이어 커밋(같은 작업 폴더에서 브랜치를 바꾸지 않기 위해).
소유 파일: `pkg/coverage/`(신규 — 독립 `go.mod`, 표준 라이브러리만: 파서 4개·경로 정규화·diff 교차), 루트 `go.work`(`use` 한 줄), `docs/design.md`(pkg 표 한 줄), `.github/workflows/ci.yml`·`Makefile`(모듈 목록), `CHANGELOG.md`·`changelog/20261009.md`
- git diff는 SDK가 직접 실행하지 않고 **diff 텍스트를 입력으로 받아** 바뀐 줄을 계산한다(테스트 가능하게). 실행은 CLI 몫.
- 완료 기준: 형식마다 작은 실제 형식 예시 파일(`testdata/`)로 파싱·경로 정규화·diff 교차 검증, `go vet`·`go test` 통과, 커밋 `feat: pkg/coverage 커버리지 보고서 파서·바뀐 줄 교차 추가`.

### 2. CLI — `/Volumes/Develop/workspace/devtools/go-quality-cli`(신규, 로컬 저장소는 계획자가 만들어 둔다)
참고 구조: `/Volumes/Develop/workspace/devtools/go-ga4-cli`. 소유 파일: 저장소 전체. 설정 파일 없음.
- 명령 2개(`git diff` 실행 포함). 완료 기준: 이 저장소들 중 하나에 실제 보고서를 만들어 확인 — 예: `go-integrations-sdk/pkg/coverage`에서 `go test -coverprofile`을 만들고 `coverage summary`·`coverage uncovered --base origin/main`이 그럴듯한 값을 내는지. 빌드·vet·테스트 통과, README, 커밋 `feat: quality-cli — 커버리지 조회 CLI 신설`.

### 3. MCP — `/Volumes/Develop/workspace/devtools/go-mcp-server`
브랜치: `feat/sonar-cloudflare-aws-mcp`에 이어 커밋. 소유 파일: `services/quality-mcp/`(신규, `ga4-mcp` 구조), 루트 `go.work`·`Makefile`(`SVCS`), `services/README.md`·루트 `README.md`, `docs/mcp-design.md`(서비스 절), `skills/quality-mcp/`(다른 서비스에 있으면), `CHANGELOG.md`·`changelog/20261009.md`
- 툴 2개. 툴 설명에 흐름: "테스트·커버리지 보고서 생성(셸) → `coverage_uncovered_changes` → 그 줄을 지나는 테스트 작성 → 다시 생성·확인". 완료 기준: fake-CLI 테스트, `make build`·`make test` 통과, 커밋 `feat: quality-mcp 신설 — 커버리지 툴 2개`.

## 범위 밖

- 사람 — GitHub 저장소 생성·푸시·태그, 하이브 카탈로그 등록.
- 버그 검출기 SARIF·PMD·Checkstyle·SonarQube 연동, 커버리지 기준 강제(게이트).

## 진행 상태

- [x] 1. SDK — #afc37570, go-integrations-sdk `340bccb`(feat/sdk-sonar-cloudflare-aws). JaCoCo 소스 루트는 경로 끝 일치·`git ls-files` 기준 재배치로 해소
- [x] 2. CLI — #f00e7004, go-quality-cli `ddfc547`(main). 실측: go-integrations-sdk의 cover.out으로 summary 92.2%, `uncovered --base HEAD~1`이 미실행 25줄을 파일별 범위로 출력
- [x] 3. MCP — #4e037c99, `443293f`. CI 모듈 목록 추가 #36addc7e `99eb1ca`(ga4·cloudflare·aws·quality)
- [x] 배포(사용자 승인 2026-10-09) — SDK PR #6 병합 → `pkg/coverage/v0.1.0`, `hive-ao/go-quality-cli`(비공개) 생성·`main` 푸시·`v0.1.0` 태그, go-mcp-server PR #6 병합
