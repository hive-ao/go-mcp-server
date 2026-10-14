# sonarqube-mcp — SonarQube 분석 결과 조회 MCP 서버 (Server·Cloud 둘 다)

## 배경

요구(사용자 2026-10-09, 그대로): "소나큐브나 버그픽스? 파이어버그? 와 같으 커버리지나 클린코드 작성할 수 있게 가이드해주는것을 연동하여 코드 퀄리티를 높였으면 한다" · "소나큐브토 설치형이있잖아 서버형도있고 둘다 지원되게해야지"

- SonarQube는 분석 결과(이슈·품질 게이트·커버리지)를 서버가 보관한다. AI는 그 결과를 볼 수 없어 품질 게이트 실패 이유, 새 코드 커버리지, 걸린 규칙의 설명을 사람이 웹에서 옮겨 와야 한다.
- 특정 조직·회사의 SonarQube에 묶지 않는다 — 어느 인스턴스든 URL·토큰만 주면 쓰는 범용 도구다.
- 로컬 도구(JaCoCo·Checkstyle·SpotBugs)는 AI가 `./gradlew`로 직접 실행하면 되므로 이 MCP의 범위가 아니다.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **두 배포형을 하나의 클라이언트로 지원한다** — **Server**(자체 설치: 직접 띄운 인스턴스, 로컬 Docker `http://localhost:9000` 등)와 **Cloud**(`https://sonarcloud.io`, 지역별 `https://sonarqube.us` 포함). Web API(`/api/...`)가 거의 같고 차이는 아래뿐이라 갈라 만들 이유가 없다.
   - Cloud는 조직 키(`organization`)가 필수 — 프로젝트 검색·규칙 조회 등 요청에 붙인다. Server는 붙이지 않는다.
   - 인증은 둘 다 `Authorization: Bearer <token>`(Server 10.x 이상, Cloud 공통).
   - 차이가 나는 응답 필드(예: 심각도 — 10.x의 `impacts[].severity`와 옛 `severity`)는 SDK가 한 타입으로 정규화한다. 둘 다 있으면 `impacts`를 우선한다.
2. **배포형은 설정의 `type`(`server`|`cloud`)으로 정한다.** 비면 URL 호스트가 `sonarcloud.io`·`sonarqube.us`이면 `cloud`, 아니면 `server`. `type: cloud`인데 `organization`이 비면 호출 전에 오류.
3. **프로필을 여럿 둔다** — CLI 설정 `~/.sonar-cli/config.yaml`에 `default` 외 이름 붙은 프로필(예: `local`·`cloud`), 각 `url`·`token`·`type`·`organization`. 모든 명령이 `--profile`을 받고, MCP 툴은 `profile` 입력을 받는다. 토큰은 설정 파일·환경변수(`SONAR_CLI_*`)에만 있고 문서·로그에 쓰지 않는다.
4. **세 층 — SDK `go-integrations-sdk/pkg/sonarqube`(표준 라이브러리만) → 새 저장소 `go-sonar-cli`(바이너리 `sonar-cli`) → `services/sonarqube-mcp`.** 공식 SonarSource MCP 서버(Docker/Java)는 쓰지 않는다 — 이 저장소의 Go CLI 래퍼 방식·하이브 카탈로그 등록 방식과 맞추기 위해서다(`docs/tasks/20261009-ga4-mcp.md`와 같은 판단).
5. **조회 전용.** 이슈 상태 변경(확인·오탐 처리)·프로젝트 생성은 만들지 않는다.
6. **토큰 절약이 기본값이다.** 이슈 목록 기본 50건·최대 500, 기본 필터 "새 코드 기간 + 심각도 HIGH 이상"(SonarQube 기본 품질 게이트 "Sonar way"가 새 코드를 기준으로 보기 때문). 커버리지가 낮은 파일 목록은 기본 20개. 미커버 줄은 파일 하나·줄 범위 단위로만 돌려주고 소스 본문은 싣지 않는다(줄 번호와 미커버 여부만 — 본문은 AI가 로컬 파일로 읽는다).
7. **브랜치·PR 지정**: 프로젝트를 다루는 모든 툴이 `branch` 또는 `pull_request`를 받는다(둘 다 비면 기본 브랜치).

## MCP 툴 (조회 전용 7개)

| MCP 툴 | CLI 명령 | Web API |
|---|---|---|
| `project_list` | `project list [--query]` | `api/components/search`(`qualifiers=TRK`, Cloud는 `organization`) |
| `quality_gate_status` | `qualitygate status <project>` | `api/qualitygates/project_status` — 실패한 조건(지표·기준값·실제값) |
| `issue_list` | `issue list <project> [--new-code] [--severity] [--type] [--file] [--limit]` | `api/issues/search` |
| `measures` | `measure get <project> [--metrics]` | `api/measures/component` — 기본 지표: `coverage`·`new_coverage`·`new_lines_to_cover`·`new_uncovered_lines`·`bugs`·`vulnerabilities`·`code_smells`·`duplicated_lines_density` |
| `coverage_files` | `coverage files <project> [--new-code] [--limit]` | `api/measures/component_tree`(`qualifiers=FIL`, 미커버 줄 많은 순) |
| `uncovered_lines` | `coverage lines <fileKey> [--from] [--to]` | `api/sources/lines` — `lineHits == 0`인 줄 번호와 `isNew` |
| `rule_view` | `rule view <ruleKey>` | `api/rules/show` — 이름·설명(HTML → 텍스트)·심각도·고치는 법 |

## 할일별 작업

### 1. SDK — `/Volumes/Develop/workspace/devtools/go-integrations-sdk`

소유 파일: `pkg/sonarqube/`(신규 — 독립 `go.mod`·`client.go`·`project.go`·`qualitygate.go`·`issue.go`·`measure.go`·`source.go`·`rule.go`·`*_test.go`·`README.md`), 루트 `go.work`(`use` 한 줄), `docs/design.md`(pkg 표 한 줄), `.github/workflows/ci.yml`(모듈 목록), `CHANGELOG.md`·`changelog/20261009.md`

- `New(Options{URL, Token, Type, Organization, Timeout})` — 결정 1·2. 위 표의 API 7개를 감싼다. 페이지 순회는 요청한 개수까지만.
- 완료 기준: httptest로 Server·Cloud 각각의 요청(경로·쿼리·`organization` 유무·Bearer)과 응답 정규화(심각도 두 형식) 검증, `go vet`·`go test` 통과, 커밋 `feat: pkg/sonarqube SonarQube Server·Cloud 조회 클라이언트 추가`.

### 2. CLI — `/Volumes/Develop/workspace/devtools/go-sonar-cli`(신규, 로컬 git 저장소는 계획자가 만들어 둔다)

참고 구조: `/Volumes/Develop/workspace/devtools/go-ga4-cli`(가장 최근, 같은 관례) — cobra, `--agent --json`, `build.sh` → `~/.local/bin`, `config init`, `config.yaml.example`, `go.work` 오버레이 커밋 금지.

소유 파일: 저장소 전체

- 위 표의 명령 7개 + `config init [--profile]`. 결정 3의 프로필.
- 실측(사람이 토큰을 준비한 뒤 — 「범위 밖」): 이 할일에서는 하지 않는다. 가짜 토큰으로 401이 오류 코드 `auth`로 나오는지, `type: cloud`에 `organization`이 없을 때의 오류까지만.
- 완료 기준: 빌드·vet·테스트 통과, `README.md`(설치·Server/Cloud 설정 예·토큰 발급 위치), 커밋 `feat: sonar-cli — SonarQube 조회 CLI 신설`.

### 3. MCP — `/Volumes/Develop/workspace/devtools/go-mcp-server`

소유 파일: `services/sonarqube-mcp/`(신규 — `ga4-mcp`와 같은 구조), 루트 `go.work`·`Makefile`(`SVCS`), `services/README.md`·루트 `README.md`(서비스 표·빌드·등록), `docs/mcp-design.md`(서비스 절), `skills/sonarqube-mcp/`(다른 서비스에 스킬이 있으면 같은 형식), `CHANGELOG.md`·`changelog/20261009.md`

- 툴 7개(`climcp`), 모든 툴에 `profile` 입력. `cmd/main.go`는 `climcp.ResolveBinary("sonar-cli", "SONARQUBE_MCP_CLI_BIN")`.
- 툴 설명에 사용 흐름: "품질 게이트 실패 → `quality_gate_status` → `issue_list`(new_code) / `coverage_files` → `uncovered_lines` → 로컬에서 테스트 보강 → `rule_view`로 고치는 법".
- 완료 기준: fake-CLI 테스트(툴 개수·인자 조립·`profile` 전달), `make build`·`make test` 통과, 커밋 `feat: sonarqube-mcp 신설 — SonarQube 조회 툴 7개`.

## 범위 밖

- 사람 — 실측에 쓸 SonarQube 인스턴스와 사용자 토큰(My Account › Security). 로컬 Docker(`sonarqube:community`)로 띄워도 된다. Cloud를 쓸 경우 그 토큰과 조직 키. 받은 뒤 실측 할일을 따로 올린다.
- 사람 — GitHub `hive-ao/go-sonar-cli` 생성, 푸시·PR·머지, SDK `pkg/sonarqube/v0.1.0` 태그, 하이브 기본 MCP 카탈로그 등록(GA4 #9175e71b와 같은 방식).
- 이슈 상태 변경, 보안 핫스팟 검토, 로컬 분석(SonarQube for IDE).

## 진행 상태

- [x] 1. SDK — #e1ed3b00, go-integrations-sdk `493738e`(feat/sdk-sonar-cloudflare-aws)
- 재개(사용자 2026-10-10): CLI #ed2e5018·MCP #75821bc6를 할일로 올림. 실측용 서버는 테스트베드(회사 SonarQube 서버)가 있다 — 코드·기본값에는 넣지 않고 실측에만 쓴다(사람이 토큰 준비 뒤 별도 할일)
- [x] 2. CLI — #ed2e5018, go-sonar-cli `67daaf9`(main). 필터는 명시한 것만(새 코드·HIGH 기본값은 MCP 층), 토큰 플래그 없음(설정·환경변수만), 프로필 `default`+`profiles`. 가짜 토큰 401 → `auth`, cloud에 organization 없음 → `invalid_argument`(요청 전)
- [x] 3. MCP — #75821bc6, `af482f3`(feat/sonarqube-mcp). 툴 7개, 모든 툴 `profile`, `issue_list` 기본 새 코드+HIGH·BLOCKER·CRITICAL+50(`ALL`·`new_code=false`로 해제). CI 모듈 목록·release job에 추가(release 13개)
- [ ] 실측 — 사람이 인스턴스·토큰을 준비한 뒤
- [x] 배포(사용자 승인 2026-10-10) — `pkg/sonarqube/v0.1.0`, `hive-ao/go-sonar-cli`(비공개) `main`(`29bca78`)·`v0.1.0`, go-mcp-server PR #10 병합·`v0.2.0`(Release job 성공), 하이브 기본 카탈로그 sonarqube(hive `7171c11b`, 하이브 배포 뒤 `hivectl seed sync`)
