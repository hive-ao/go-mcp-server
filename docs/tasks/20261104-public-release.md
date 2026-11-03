# MCP·CLI 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에

요구(사람 11-04, 논의 세션 a73bf1a3 → 원문 #ff610c25 그대로):
- "mcp cli 는 비공개 저장소에서 관리되지만 이것을 랩핑한 하이브 mcp 공개로 저장소를 오픈해서 토큰없이 설치될수있게하기위함이다."
- "그러면 릴리즈 처럼 mcp cli 도 빌드한것만 올리고 그것을 공개로 열면되지 않을까?"
- "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다."
- "장난하냐? 자동화하거나 너가해야지 내가 어째매번하냐"
- "그냥 비공개 저장소 전체 일괄 명령으로 키를 넣어주면 되잖아."

사전 결정(사람 11-04, 원문 #ff610c25): 승인 — "gofk"(해라) · "해라" · "아니다"(사람이 누르게 넘기지 말고 승인으로 올려라).
사전 결정(사람 11-04 02:01, 결정 답 「추천대로」): ① #1dbb54b3이 끝나면 go-mcp-server ci/public-release PR을 만들어 main에 머지해 첫 자동 릴리스를 돌린다 — 한다. ② CLI 13개도 할일이 끝날 때마다 각 ci/public-release PR을 main에 머지해 첫 자동 릴리스를 돌린다 — 한다.
논의 세션이 정한 것(원문 그대로 옮김): 원본마다 garble 빌드본을 hive-releases Release로 · 태그 접두어 `mcp/vX.Y.Z`·`<x>-cli/vX.Y.Z`(하이브는 접두어 없음) · 자산 이름 그대로 · main push 때 커밋 종류로 자동 태그(feat→minor, 그 밖→patch, 릴리스 대상 변경 없으면 안 함) · 사람이 태그 치는 단계 없음 · 공개 빌드본만 garble, Go·garble 버전 고정 · 업로드 전 바이너리 문자열 점검 · 빌드는 릴리스 대상 변경이 있을 때만.

연결: 하이브 #cf80cef5(설치가 접두어로 Release를 고른다) · hive-node-packages #1920e992(명세가 hive-releases를 가리킨다, 이 묶음 완료가 선행) · 묶음 5a18883d「MCP 공개 릴리스」.

## 조사 (2026-11-04)

- 14개 원본 로컬 경로는 `git remote get-url origin`으로 확인: `/Volumes/Develop/workspace/devtools/<repo>` = `hive-ao/<repo>`. 전부 작업 트리 깨끗.
- 지금 릴리스: 각 저장소 `.github/workflows/ci.yml` 하나에 `build`(모든 push) + `release`(태그 `v*` push 때, `go build -ldflags="-s -w"`, darwin·linux × arm64·amd64, `gh release create --generate-notes`, `GITHUB_TOKEN`). 비공개 모듈은 `SDK_GITHUB_TOKEN`으로 받는다.
  - go-mcp-server: stdio MCP 13개 × 4 = 자산 52개(`<svc>-<os>-<arch>`), 최신 태그 v0.10.0. go 버전은 `pkg/climcp/go.mod`.
  - CLI 13개: 자산 4개(`<x>-cli-<os>-<arch>`), 최신 태그 aws v0.3.0 · cloudflare v0.1.1 · dooray v0.4.0 · ga4 v0.2.0 · git v0.1.2 · github v0.5.0 · gitlab v0.9.0 · grafana v0.2.0 · kafka v0.2.0 · quality v0.1.2 · slack v0.2.0 · sonar v0.1.1 · youtube v0.1.1. ci.yml은 저장소마다 조금씩 다르다(dooray만 원형과 같다).
- 본뜰 것: hive `.github/workflows/release.yml` 「공개 릴리스 올리기」(변수 `PUBLIC_RELEASE_REPO` 없으면 notice 후 건너뜀, 있는데 시크릿 `HIVE_RELEASES_TOKEN`이 없으면 실패) · hive `scripts/release/build-artifacts.sh`(`GARBLE_VERSION="v0.16.0"`, `garble -literals build -trimpath -ldflags "-s -w"`, garble v0.16.0은 Go 1.26 이상 → setup-go `1.26.x`).
- 14개 원본에 변수 `PUBLIC_RELEASE_REPO=hive-ao/hive-releases`는 논의 세션이 넣었다. 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 일괄 명령으로 넣었다(들어갔는지는 첫 실행으로 확인). hive-releases 첫 커밋 8c15399.
- 🔴 `GITHUB_TOKEN`으로 push한 태그는 다른 워크플로를 깨우지 않는다 — 지금의 「태그 push → ci.yml release」 사슬은 자동 태그로는 안 돈다.
- 🔴 hive-releases에는 하이브 자체 Release(`vX.Y.Z`)도 올라가고 하이브 업데이트는 그 저장소의 **Latest**를 읽는다 — 접두어 Release가 Latest가 되면 하이브 업데이트가 깨진다.

## 결정 (계획자 판단)

1. **워크플로를 새 파일 `.github/workflows/release.yml` 하나로 잇는다** — `on: push: branches: [main]` + `workflow_dispatch`, 한 잡 안에서 「버전 계산 → 태그 push → 일반 빌드·비공개 Release → garble 빌드 → 점검 → 공개 Release」. 태그를 다른 워크플로가 받지 않으므로 토큰 문제가 없다(`permissions: contents: write`, 태그 push는 `GITHUB_TOKEN`).
2. **ci.yml의 `release` 잡과 `tags: ["v*"]` 트리거는 지운다** — 태그는 이제 release.yml만 만들고, 남겨 두면 같은 일을 하는 길이 둘이 된다. ci.yml `build`는 그대로.
3. **버전 계산**: 마지막 `v*` 태그(`git describe --tags --abbrev=0 --match 'v[0-9]*'`)부터 HEAD까지.
   - 릴리스 대상 변경이 없으면(바뀐 파일이 전부 `docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/release/**`) notice 후 종료 — garble 빌드를 돌리지 않는다. 경로 필터는 `on.push.paths-ignore`가 아니라 스텝에서 계산한다(태그 이후 누적 변경을 봐야 해서).
   - `--no-merges` 커밋 제목 중 `feat`(`feat:`·`feat(…):`·`feat!:`)가 있으면 minor, 아니면 patch. 1.0 미만도 같은 규칙.
   - 첫 줄에 `concurrency: { group: release, cancel-in-progress: false }`.
   - `workflow_dispatch`: HEAD에 `v*` 태그가 이미 있으면 그 태그로 빌드·업로드만 다시 한다(실패 재시도). 없으면 경로 필터를 건너뛰고 위 규칙대로 태그를 단다(워크플로만 머지된 직후 첫 실행용). 이미 있는 Release는 `gh release upload --clobber`로 채운다.
4. **비공개 Release는 지금처럼 유지**한다(일반 빌드, 자산 이름 그대로) — 기존 설치처가 하이브 #cf80cef5 전까지 그것을 읽는다. 노트는 `--generate-notes`.
5. **공개 Release**: 태그 `<접두어>/vX.Y.Z`, 자산 이름은 비공개와 같다, `gh release create … --repo "$PUBLIC_RELEASE_REPO" --target main --latest=false --notes "<원본 저장소> vX.Y.Z"`(커밋 링크 없이 — 원본이 비공개). 접두어: go-mcp-server `mcp`, CLI는 `<x>-cli`(저장소 이름에서 `go-`를 뗀 것). `-`가 든 버전이면 `--prerelease`. 변수 없음/시크릿 없음 처리는 hive와 같다.
6. **garble**: `go install mvdan.cc/garble@v0.16.0`, setup-go `go-version: '1.26.x'`(공개 빌드만 이 Go — 일반 빌드도 같은 잡이라 같은 Go를 쓴다, go.mod 최소 버전보다 높으므로 문제없다). `CGO_ENABLED=0 garble -literals build -trimpath -ldflags "-s -w"`. 버전은 워크플로 상단 `env: GARBLE_VERSION`에 한 곳.
7. **바이너리 문자열 점검**(업로드 전, 걸리면 그 잡 실패 — 공개·비공개 모두 올리지 않는다): garble 빌드본 전부에 `strings`로
   - 내장 패턴: AWS 키 `AKIA[0-9A-Z]{16}` · `-----BEGIN [A-Z ]*PRIVATE KEY-----` · `gh[pousr]_[A-Za-z0-9]{36}` · `github_pat_` · `glpat-` · `xox[abprs]-`.
   - 추가 패턴: 저장소 변수 `RELEASE_DENY_PATTERNS`(ERE, 선택). 🔴 사내 주소는 코드에 적지 않는다(CLAUDE.md 「회사에 의존하지 않는다」) — 값은 계획자가 변수로 넣는다(아래 「계획자 몫」).
   - 검사는 저장소마다 같은 스크립트 `scripts/release/check-strings.sh <파일…>`로 둔다(워크플로에 인라인하지 않는다 — 로컬에서도 돌린다).
8. **계약 대조(난독화 위험)** — 둘 다 워크플로 단계로 넣어 매 릴리스 확인한다:
   - MCP: linux-amd64 일반 빌드본과 garble 빌드본 각각에 stdio로 `initialize` → `tools/list`를 보내 응답(도구 이름·입력 스키마)을 정렬해 `diff` — 다르면 실패. 13개 전부.
   - CLI: 네트워크 없이 JSON을 내는 명령(작업자가 코드에서 고른다 — 예: `--agent --json`으로 도는 도움말·설정·버전 류)을 두 빌드본으로 돌려 `diff`. 함께 `json` 태그 없는 출력 구조체 필드가 없는지 코드로 확인한다(있으면 태그를 단다).
9. **순서**: go-mcp-server를 먼저 끝내 형태를 검증한다(MCP가 가장 크고 계약 대조가 까다롭다). CLI 13개는 그 할일 완료를 선행으로 기다린다 — 완료 메모에 남는 실제 워크플로를 본떠 저장소마다 고친다.
10. **비용**: 무료 플랜 비공개 Actions 월 2,000분. 위 3번의 「릴리스 대상 변경 없으면 종료」로 문서 머지는 1분 안에 끝난다. 각 할일 완료 메모에 첫 실행의 잡 시간을 적는다.

## 저장소별 몫

### go-mcp-server (이 저장소) — 먼저

소유 파일: `.github/workflows/release.yml`(새), `.github/workflows/ci.yml`(release 잡·태그 트리거 삭제), `scripts/release/check-strings.sh`(새), `scripts/release/tools-list-diff.sh`(새, 이름은 작업자 판단), `CHANGELOG.md`·`changelog/20261104.md`.
- 빌드 대상은 ci.yml release 잡의 stdio MCP 13개 목록 그대로(webhook·poll daemon은 지금도 Release에 없다 — 넣지 않는다).
- 릴리스 대상 경로: `services/**`·`pkg/**`·`go.work*`.

### CLI 13개 — go-mcp-server 완료 뒤

`go-aws-cli` · `go-cloudflare-cli` · `go-dooray-cli` · `go-ga4-cli` · `go-git-cli` · `go-github-cli` · `go-gitlab-cli` · `go-grafana-cli` · `go-kafka-cli` · `go-quality-cli` · `go-slack-cli` · `go-sonar-cli` · `go-youtube-cli` — 저장소마다 위 결정 1~8, 소유 파일은 같은 이름(`release.yml`·`ci.yml`·`scripts/release/check-strings.sh`·변경 로그). go-dooray-cli는 하이브 프로젝트로 등록돼 있지 않아 이 계획자가 할일을 직접 쓰고, 나머지 12개는 그 경로 계획자에게 백로그로 넘긴다.

## 완료 기준 (저장소마다)

- main에 릴리스 대상 변경이 머지되면 사람 손 없이 다음 버전 `vX.Y.Z` 태그·비공개 Release(자산 이름 그대로)·hive-releases `<접두어>/vX.Y.Z` Release(garble 빌드본, Latest 아님)가 생긴다 — 첫 실제 실행의 run id로 확인.
- 문서만 바뀐 머지에서는 태그·빌드가 생기지 않는다(notice로 끝남).
- 문자열 점검이 내장 패턴 하나를 심은 가짜 바이너리에서 실패한다(로컬 실행으로 확인).
- 계약 대조가 그 실행에서 통과한다(MCP 13개 tools/list 동일 · CLI JSON 출력 동일).
- 완료 메모에 잡 시간.

## 계획자 몫 (작업자 할일 아님)

- 첫 실행이 통과하면 14개 저장소에 `RELEASE_DENY_PATTERNS`를 넣는다(사내 도메인 등, `~/.claude/guidelines/frefins.md` 기준).
- 묶음 완료 때 `docs/tasks/README.md`·hive-releases README 현행화, #1920e992에 실제 접두어·자산 이름을 스레드로 알린다.

## 진행 상태

- [x] go-mcp-server — #1dbb54b3 완료 d591e02(검증 결과는 할일 메모: tools/list 13개 일반·garble 동일, garble 1플랫폼 38s). 태그 push는 점검 뒤로 옮겼다(점검 실패 때 태그가 남지 않게). PR #24 머지 ed588cd(11-04).
  - 머지 push run 41681070934는 설계대로 건너뜀(v0.10.0 이후 코드 변경 없음). 첫 실제 실행은 workflow_dispatch(→ v0.10.1) — 보호 환경(prod)이라 `run-request`가 거절돼 사람이 친다. 미확인: 시크릿 HIVE_RELEASES_TOKEN·SDK_GITHUB_TOKEN 동작·잡 시간·hive-releases `mcp/v0.10.1`이 Latest가 아님.
- [ ] go-dooray-cli — #dadaa6a8 (선행 #1dbb54b3)
- [ ] CLI 12개 — 그 경로 계획자에게 백로그로 넘김(전부 선행 #1dbb54b3): aws 0c549696→#6353fabf(그 경로 계획 docs/tasks/20261104-public-release.md, 첫 실행 v0.4.0 예상) · cloudflare 7c708183 · ga4 2f358e72 · git 61164a44 · github 866c4e8f · gitlab 49ea6c83(todo로 승격, 그 경로 계획 docs/work-20261104-public-release.md 3dd55cad) · grafana a9537981 · kafka c3e8f880 · quality 6aada2cc · slack 053605f1 · sonar 747403aa · youtube 749c0ed0
- [ ] 머지 → 첫 실제 실행 확인(run id·잡 시간) — 계획자, 저장소마다
- [ ] `RELEASE_DENY_PATTERNS` 14개 저장소 — 계획자
