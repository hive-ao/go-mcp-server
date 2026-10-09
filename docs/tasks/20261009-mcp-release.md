# MCP·CLI 실행 파일을 GitHub Release로 배포 — 하이브가 받아 설치할 수 있게

## 배경

요구(사용자 2026-10-09, 그대로): "다되면 다른 pc 에서 사용할 수 있게 배포되어야한다." · "하이브에서 설치하게해야지 하이브 github 권한이 있어서 업데이트가 가능하다구"

하이브가 GitHub 권한으로 실행 파일을 받아 설치하려면, 받을 실행 파일이 GitHub Release에 있어야 한다. 조사(2026-10-09):

- **CLI 저장소**는 `v*` 태그에서 `<cli>-darwin-arm64`·`<cli>-darwin-amd64`를 Release로 올리는 워크플로(`.github/workflows/ci.yml`의 `release` job)가 이미 있다. 그런데 새 저장소 다섯 개(go-ga4-cli·go-cloudflare-cli·go-aws-cli·go-quality-cli·go-youtube-cli)는 저장소 시크릿 `SDK_GITHUB_TOKEN`이 없어 비공개 SDK를 못 받아 build가 실패했고 Release가 만들어지지 않았다(go-youtube-cli run 37918797068: `Authentication failed for go-integrations-sdk`).
- **go-mcp-server**에는 Release 워크플로가 없다. CI 모듈 목록에 `services/youtube-mcp`도 빠져 있다.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **go-mcp-server는 저장소 태그 하나(`vX.Y.Z`)로 stdio MCP 전부를 한 Release에 올린다.** 자산 이름은 `<서비스>-darwin-arm64`·`<서비스>-darwin-amd64`(CLI 저장소와 같은 규칙). 대상: gitlab·dooray·git·github·grafana·kafka·slack·ga4·cloudflare·aws·quality·youtube-mcp. 상시 daemon형(webhook·poll)은 하이브 MCP 카탈로그 대상이 아니라 넣지 않는다.
2. **하이브가 받는 계약(하이브 계획자에게 넘기는 것)**: 카탈로그 항목마다 설치 원천 두 개 — MCP 실행 파일(`hive-ao/go-mcp-server`, 자산 `<서비스>-darwin-<arch>`)과 그 MCP가 감싸는 CLI(`hive-ao/go-<x>-cli`, 자산 `<cli>-darwin-<arch>`), 버전은 최신 Release. 설치 위치 `~/.local/bin`, 실행 권한. 하이브 쪽 설계는 하이브 계획자가 정한다(#할일 참조).
3. CLI 저장소 Release 실패는 시크릿 문제라 코드 수정이 아니다 — 사람이 시크릿을 넣은 뒤 각 저장소의 `v0.1.0` 태그 워크플로를 다시 돌리면 된다.

## 할일별 작업

### 1. go-mcp-server — Release 워크플로

브랜치: `feat/mcp-release`(계획 문서가 커밋돼 있다).
소유 파일: `.github/workflows/ci.yml`(태그 트리거·`release` job 추가, 모듈 목록에 `services/youtube-mcp`), `README.md`(설치 절에 "Release에서 받기" 추가), `docs/mcp-design.md`(배포 절 현행화), `CHANGELOG.md`·`changelog/20261009.md`
- `on.push.tags: ["v*"]` 추가, `release` job: build job 뒤, 결정 1의 서비스마다 `GOOS=darwin GOARCH=arm64|amd64 go build -ldflags="-s -w" -o <서비스>-darwin-<arch> ./cmd/`(서비스 디렉터리에서), `gh release create "${{ github.ref_name }}" <자산들> --generate-notes`. go-ga4-cli의 `release` job을 참고 구조로 쓴다(`permissions: contents: write`, `GH_TOKEN`).
- 완료 기준: 워크플로 YAML 문법 검증(`actionlint`가 있으면, 없으면 Python `yaml.safe_load`), 각 서비스의 darwin 크로스 빌드가 로컬에서 성공, 커밋 `ci: 태그에서 MCP 실행 파일을 GitHub Release로 올린다`.

## 범위 밖

- 사람 — 시크릿 `SDK_GITHUB_TOKEN`을 새 CLI 저장소 다섯 개에 넣기(또는 조직 시크릿으로), 그 뒤 각 `v0.1.0` 태그 워크플로 재실행. go-mcp-server 태그(`v0.1.0`) 푸시.
- 하이브의 설치 기능 — 하이브 계획자.

## 진행 상태

- [x] 1. go-mcp-server Release 워크플로 — #2d9a02b4, `8210a25`. 12서비스×2 darwin 크로스 빌드 24개 성공. CI 모듈 목록엔 youtube-mcp가 이미 있었다(계획 문서의 "빠져 있다"는 병합 전 상태를 본 것)
- [x] 하이브 기본 카탈로그 youtube·cloudflare·aws·quality 추가 — hive #b0b2cd10 `e1f8ae13`(하이브 배포 뒤 `hivectl seed sync`)
- [x] go-mcp-server PR #9 병합·`v0.1.0` 태그 → Release job 성공(run 37924040336) — MCP 12개 darwin 자산
- [ ] 사람 — CLI 저장소 다섯 개 시크릿(사용자 결정 2026-10-09: 1번) → 계획자가 각 `v0.1.0` 태그 워크플로 재실행
- 하이브 설치는 할일 설정의 GitHub 토큰을 「GitHub 연동」 설정으로 옮겨 같이 쓴다(사용자 2026-10-09, #134a364d 메모)
- [ ] 하이브 — 설치 기능(하이브 계획자)
