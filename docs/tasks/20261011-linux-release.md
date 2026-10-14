# 릴리스에 linux 바이너리를 더한다 (2026-10-11)

## 배경

요구(사용자 원문): "다른 pc 에서 설치했는 데 아래와 같이 나온다. 해결해라. git MCP 설치 실패: v0.2.1 릴리스에 git-mcp-linux-amd64가 없다"

- 원인: 이 저장소 `ci.yml`의 release 잡과 CLI 13개 저장소의 release 잡이 모두 `GOOS=darwin`(arm64·amd64)만 빌드한다. 리눅스 PC에서는 MCP도 CLI도 받을 파일이 없다.
- 하이브는 이미 플랫폼을 가린다. 카탈로그 `asset`의 `{os}`·`{arch}`를 `runtime.GOOS`·`GOARCH`로 바꿔 받는다(hive `internal/hivemcp/catalog.go`). 그래서 하이브는 고칠 것이 없다.
- 13개 CLI는 모두 순수 Go다(cgo 의존 없음). 크로스 컴파일만 더하면 된다.

## 결정 (계획자 판단)

1. 대상은 `linux`의 `amd64`·`arm64`다. darwin과 같은 이름 규칙(`<이름>-linux-<arch>`)을 쓴다. windows는 요구가 없어 넣지 않는다.
2. 빌드는 `CGO_ENABLED=0`으로 한다. 리눅스 배포판의 glibc 차이를 타지 않는다.
3. 저장소마다 할일 하나씩 둔다. 저장소의 통합 브랜치(`main`)에서 브랜치를 따서 커밋하고, 푸시·PR·태그는 사람이 정한다.
4. 새 태그는 각 저장소의 다음 패치 버전으로 한다. 이미 승인됐지만 아직 안 찍은 태그(gitlab-cli `v0.4.0`·go-mcp-server `v0.3.0`·grafana-cli `v0.1.1`)는 그 태그에 함께 실린다.

## 작업

| 저장소 | 소유 파일 |
|---|---|
| go-mcp-server | `.github/workflows/ci.yml` release 잡, `docs/tasks/20261009-mcp-release.md`의 플랫폼 서술 |
| go-{gitlab,dooray,git,github,grafana,kafka,slack,ga4,cloudflare,aws,quality,sonar,youtube}-cli | `.github/workflows/ci.yml` release 잡, README 설치 절에 플랫폼 표가 있으면 그 줄 |

완료 기준: release 잡이 darwin·linux × arm64·amd64 네 개를 만든다. 로컬에서 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build`가 통과한다(go-mcp-server는 서비스 13개 모두).

## 진행

- [x] 할일 등록 — 저장소마다 하나씩 14개(2026-10-11). go-mcp-server·gitlab-cli·grafana-cli는 열린 PR 브랜치에 얹는다. 나머지 11개는 `ci/linux-release` 브랜치에 커밋한다.
- 하이브는 최신 릴리스를 받으므로 카탈로그를 고칠 필요가 없다.
- [ ] 푸시·PR·태그 — 2026-10-11 사람 승인(추천대로). 커밋이 끝나면 다음 순서로 진행한다.
  - PR #13·gitlab-cli #3·grafana-cli #3 브랜치에 추가로 푸시한다.
  - CLI 11개는 `ci/linux-release` 브랜치를 푸시하고 main으로 PR을 연다.
  - 병합되면 패치 태그를 찍는다: dooray v0.3.1, git v0.1.2, github v0.2.2, quality v0.1.2, 나머지 v0.1.1.
