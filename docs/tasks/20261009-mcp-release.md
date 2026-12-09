# MCP·CLI 실행 파일을 GitHub Release로 배포 — 하이브가 받아 설치할 수 있게

## 배경

요구(사용자 2026-10-09, 그대로): "다되면 다른 pc 에서 사용할 수 있게 배포되어야한다." · "하이브에서 설치하게해야지 하이브 github 권한이 있어서 업데이트가 가능하다구"

하이브가 GitHub 권한으로 실행 파일을 받아 설치하려면, 받을 실행 파일이 GitHub Release에 있어야 한다. 조사(2026-10-09):

- **CLI 저장소**는 `v*` 태그에서 `<cli>-darwin-arm64`·`<cli>-darwin-amd64`를 Release로 올리는 워크플로(`.github/workflows/ci.yml`의 `release` job)가 이미 있다. 그런데 새 저장소 다섯 개(go-ga4-cli·go-cloudflare-cli·go-aws-cli·go-quality-cli·go-youtube-cli)는 저장소 시크릿 `SDK_GITHUB_TOKEN`이 없어 비공개 SDK를 못 받아 build가 실패했고 Release가 만들어지지 않았다(go-youtube-cli run 37918797068: `Authentication failed for go-integrations-sdk`).
- **go-mcp-server**에는 Release 워크플로가 없다. CI 모듈 목록에 `services/youtube-mcp`도 빠져 있다.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **go-mcp-server는 저장소 태그 하나(`vX.Y.Z`)로 stdio MCP 전부를 한 Release에 올린다.** 자산 이름은 `<서비스>-<darwin|linux>-<arm64|amd64>`(CLI 저장소와 같은 규칙, linux는 20261011-linux-release.md에서 추가). 대상: gitlab·dooray·git·github·grafana·kafka·slack·ga4·cloudflare·aws·quality·youtube-mcp. 상시 daemon형(webhook·poll)은 하이브 MCP 카탈로그 대상이 아니라 넣지 않는다.
2. **하이브가 받는 계약(하이브 계획자에게 넘기는 것)**: 카탈로그 항목마다 설치 원천 두 개 — MCP 실행 파일(`hive-ao/go-mcp-server`, 자산 `<서비스>-darwin-<arch>`)과 그 MCP가 감싸는 CLI(`hive-ao/go-<x>-cli`, 자산 `<cli>-darwin-<arch>`), 버전은 최신 Release. 설치 위치 `~/.local/bin`, 실행 권한. 하이브 쪽 설계는 하이브 계획자가 정한다(#할일 참조).
3. CLI 저장소 Release 실패는 시크릿 문제라 코드 수정이 아니다 — 사람이 시크릿을 넣은 뒤 각 저장소의 `v0.1.0` 태그 워크플로를 다시 돌리면 된다.

## 할일별 작업

### 1. go-mcp-server — Release 워크플로

브랜치: `feat/mcp-release`(계획 문서가 커밋돼 있다).
소유 파일: `.github/workflows/ci.yml`(태그 트리거·`release` job 추가, 모듈 목록에 `services/youtube-mcp`), `README.md`(설치 절에 "Release에서 받기" 추가), `docs/mcp-design.md`(배포 절 현행화), `CHANGELOG.md`·`changelog/20261009.md`
- `on.push.tags: ["v*"]` 추가, `release` job: build job 뒤, 결정 1의 서비스마다 `GOOS=darwin GOARCH=arm64|amd64 go build -ldflags="-s -w" -o <서비스>-darwin-<arch> ./cmd/`(서비스 디렉터리에서), `gh release create "${{ github.ref_name }}" <자산들> --generate-notes`. go-ga4-cli의 `release` job을 참고 구조로 쓴다(`permissions: contents: write`, `GH_TOKEN`).
- 완료 기준: 워크플로 YAML 문법 검증(`actionlint`가 있으면, 없으면 Python `yaml.safe_load`), 각 서비스의 darwin 크로스 빌드가 로컬에서 성공, 커밋 `ci: 태그에서 MCP 실행 파일을 GitHub Release로 올린다`.

## `SDK_GITHUB_TOKEN` — 무엇을 받아 어디에 넣나 (사람)

> 2026-12-09: SDK가 공개돼 go-mcp-server의 `ci.yml`·`release.yml`은 이 토큰과 `GOPRIVATE`를 쓰지 않는다. 아래는 SDK를 비공개로 받던 시절의 기록이다.

CLI 저장소·go-mcp-server의 GitHub Actions가 비공개 `hive-ao/go-integrations-sdk`를 `go` 명령으로 받을 때 쓴다(`.github/workflows/ci.yml`의 「private module 인증」 단계 — `https://x-access-token:${{ secrets.SDK_GITHUB_TOKEN }}@github.com/hive-ao/`).

- **받을 토큰**: GitHub **fine-grained personal access token**
  - Resource owner: `hive-ao`
  - Repository access: Only select repositories → `hive-ao/go-integrations-sdk` 하나
  - Permissions: Repository › **Contents: Read-only**(Metadata: Read-only는 자동으로 붙는다). 그 밖은 주지 않는다
  - 만료일을 정하고(예: 1년) 그 날짜를 이 문서에 적는다 — 값은 어디에도 적지 않는다
  - 조직이 fine-grained 토큰 승인을 요구하면 조직 소유자가 승인해야 쓸 수 있다
- **넣을 곳 — 저장소마다(Repository secret)**: `hive-ao`는 유료 요금제가 아니라 조직 시크릿을 비공개 저장소에 쓸 수 없다(조직 시크릿의 Repository access에서 비공개 저장소가 선택되지 않는다 — 2026-10-10 확인). 그래서 **비공개 저장소를 새로 만들 때마다 그 저장소에 `SDK_GITHUB_TOKEN`을 직접 넣어야 한다.** 안 넣으면 CI가 `Authentication failed for go-integrations-sdk`로 실패하고 태그를 찍어도 Release가 만들어지지 않는다.
  - 한 번에 넣기(사람이 실행 — 토큰은 화면·셸 기록에 남지 않는다, `gh`에 저장소 관리자 권한 필요):
    ```bash
    read -rs -p "SDK_GITHUB_TOKEN: " T; echo; for r in <저장소들>; do printf '%s' "$T" | gh secret set SDK_GITHUB_TOKEN --repo hive-ao/$r && echo "ok $r"; done; unset T
    ```
  - 넣은 뒤 실패한 태그 워크플로를 다시 돌린다(Actions › 실패한 run › Re-run failed jobs).
  - 넣어야 하는 저장소: 비공개 SDK를 `go` 명령으로 받는 모든 저장소 — go-mcp-server, go-*-cli 전부(dooray·gitlab·git·github·grafana·kafka·slack·ga4·cloudflare·aws·quality·youtube·sonar).
- **하이브 설정이나 `~/.github-cli`가 아닌 이유**: CI는 GitHub 서버에서 돌아 이 맥의 파일·하이브 DB를 읽지 못한다. Actions 기본 `GITHUB_TOKEN`은 자기 저장소만 읽어 다른 비공개 저장소(SDK)를 못 받는다. 하이브 설정 › 할일의 GitHub 이슈 연동은 `github` MCP 서버(`~/.github-cli/config.yaml`의 토큰)를 쓰는 별개 경로다.
- 로컬 개발은 `gh auth login` 자격증명으로 충분하다(이 토큰이 필요 없다).

## 범위 밖

- 사람 — 새 CLI 저장소마다 저장소 시크릿 `SDK_GITHUB_TOKEN` 넣기(위 「SDK_GITHUB_TOKEN」 절 — 조직 시크릿은 비공개 저장소에 안 된다), 그 뒤 태그 워크플로 재실행.
- 하이브의 설치 기능 — 하이브 계획자.

## 진행 상태

- [x] 1. go-mcp-server Release 워크플로 — #2d9a02b4, `8210a25`. 12서비스×2 darwin 크로스 빌드 24개 성공. CI 모듈 목록엔 youtube-mcp가 이미 있었다(계획 문서의 "빠져 있다"는 병합 전 상태를 본 것)
- [x] 하이브 기본 카탈로그 youtube·cloudflare·aws·quality 추가 — hive #b0b2cd10 `e1f8ae13`(하이브 배포 뒤 `hivectl seed sync`)
- [x] go-mcp-server PR #9 병합·`v0.1.0` 태그 → Release job 성공(run 37924040336) — MCP 12개 darwin 자산
- [ ] 사람 — CLI 저장소 다섯 개 시크릿(사용자 결정 2026-10-09: 1번) → 계획자가 각 `v0.1.0` 태그 워크플로 재실행
- 하이브 설치는 할일 설정의 GitHub 토큰을 「GitHub 연동」 설정으로 옮겨 같이 쓴다(사용자 2026-10-09, #134a364d 메모)
- [ ] 하이브 — 설치 기능(하이브 계획자)
