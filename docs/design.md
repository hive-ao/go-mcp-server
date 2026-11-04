# 설계 문서

## 목적

여러 MCP 서버를 하나의 저장소에서 개발·관리한다. 서비스마다 저장소를 따로 두면 설정 로딩, 로깅, MCP 프로토콜 처리 같은 공통 로직이 서비스 수만큼 중복된다. 모노레포로 묶어 `pkg/`의 공유 라이브러리를 통해 이 중복을 없앤다.

## 구조

- `pkg/<lib>`: 서비스 간 공유 라이브러리. 각자 독립 `go.mod`.
- `services/<service>`: MCP 서버 하나 = 배포 단위 하나. 각자 독립 `go.mod`, `cmd/`(진입점) + `internal/`(도메인 패키지) 구조.
- `go.work`: 로컬 개발 중 모듈 간 참조(IDE 타입 탐색, 워크스페이스 단위 빌드)를 중간 버전 태깅·퍼블리시 없이 가능하게 한다.
- `deployments/docker-compose.yml`: 여러 서비스를 스테이징·운영과 동일한 환경으로 통합 검증할 때 사용 (첫 서비스 추가 시 작성).
- `Procfile` + `goreman`: 로컬에서 여러 서비스를 동시에 띄워 즉시 확인할 때 사용.

상세 구성 규칙(모듈 명명, replace 지시자, Docker 빌드 패턴 등)은 `~/.claude/guidelines/go-monorepo.md`에 있다. 이 문서는 반복하지 않고 이 저장소에 적용된 현재 상태만 기록한다.

## 모듈 경로

- 조직/네임스페이스: `github.com/syakuis`
- 공유 라이브러리: `github.com/hive-ao/go-mcp-server/pkg/<name>`
- 서비스: `github.com/hive-ao/go-mcp-server/services/<service-name>`

## 서비스

- `gitlab-mcp`, `dooray-mcp`, `git-mcp`, `github-mcp`, `grafana-mcp`: 기존 `gitlab-cli`/`dooray-cli`/`git-cli`/`github-cli`/`grafana-cli` 바이너리를 서브프로세스로 감싸는 MCP 서버. 다섯 다 구현 완료 (`pkg/climcp` 공유 어댑터 사용). `git-mcp`는 여러 저장소를 한 번에 다루는 `git-cli`의 특성상 결과가 저장소별 배열로 온다는 점이 다른 넷과 다르다. `grafana-mcp`는 `grafana-cli`의 내부 SDK가 조회 전용이라 노출 툴이 전부 읽기 전용이고 항상-거부 삭제 스텁이 없다는 점이 다르다(2026-07-19 추가). 상세 설계는 [`docs/mcp-design.md`](./mcp-design.md) 참고.
- `gitlab-webhook-mcp`, `dooray-webhook-mcp`, `github-poll-mcp`, `gitlab-poll-mcp`, `dooray-poll-mcp`: 외부 시스템 이벤트를 폴링/웹훅으로 수집해 범용 MCP client에 `list_events`/`get_status`/`wait_for_event` 툴로 노출하는 상시 daemon형 서비스(`pkg/eventmcp` 공유, bbolt 영속화). 위 다섯 stdio 서비스와 달리 Streamable HTTP로 상시 구동된다. 세 폴링 서비스는 웹훅을 받을 수 없는 환경을 위한 대안이다. 구현 완료 (`make build`/`make test` 통과). 상세 설계는 [`docs/event-mcp-design.md`](./event-mcp-design.md) 참고.

## 연관 저장소

이 저장소는 CLI 모노레포 `go-platform-cli`(CLI마다 `cli/<이름>`)와 1개 사설 SDK 저장소의 **최종 소비자(엔드포인트)**다 — `CLAUDE.local.md`의 "SDK → CLI → MCP" 순서에서 마지막 단계에 해당한다. 각 저장소의 버전을 이 문서에 직접 적지 않는다 — 소스 파일(고정 파일/`go.mod`)이 항상 정답이고, 숫자를 여기 복제하면 버전이 바뀔 때마다 stale해진다. 대신 역할과 "이 저장소에서 그 버전이 고정되는 위치"만 가리킨다.

| 저장소 | 역할 | remote | 이 저장소의 버전 고정 위치 |
|---|---|---|---|
| `go-platform-cli` `cli/gitlab` | `gitlab-mcp`가 서브프로세스로 감싸는 CLI | `github.com/hive-ao/go-platform-cli` (`cli/gitlab`, 옛 `go-gitlab-cli`) | `services/gitlab-mcp/GITLAB_CLI_VERSION` |
| `go-platform-cli` `cli/dooray` | `dooray-mcp`가 서브프로세스로 감싸는 CLI | `github.com/hive-ao/go-platform-cli` (`cli/dooray`, 옛 `go-dooray-cli`) | `services/dooray-mcp/DOORAY_CLI_VERSION` |
| `go-platform-cli` `cli/git` | `git-mcp`가 서브프로세스로 감싸는 CLI | `github.com/hive-ao/go-platform-cli` (`cli/git`, 옛 `go-git-cli`) | `services/git-mcp/GIT_CLI_VERSION` |
| `go-platform-cli` `cli/github` | `github-mcp`가 서브프로세스로 감싸는 CLI | `github.com/hive-ao/go-platform-cli` (`cli/github`, 옛 `go-github-cli`) | `services/github-mcp/GITHUB_CLI_VERSION` |
| `go-platform-cli` `cli/grafana` | `grafana-mcp`가 서브프로세스로 감싸는 CLI | `github.com/hive-ao/go-platform-cli` (`cli/grafana`, 옛 `go-grafana-cli`) | 없음 — 아직 git tag가 없어 릴리스 다운로드 옵션이 없다(README 참고). 저장소를 직접 체크아웃해 `./build.sh`로 빌드해야 하므로 고정 파일 대신 항상 로컬 HEAD를 쓴다. |
| `go-integrations-sdk` | `gitlab-webhook-mcp`/`gitlab-poll-mcp`/`dooray-webhook-mcp`/`dooray-poll-mcp`/`github-poll-mcp`/`slack-poll-mcp`가 의존하는 사설 SDK(`pkg/gitlab`/`pkg/dooray`/`pkg/github`/`pkg/slack`) | `github.com/hive-ao/go-integrations-sdk` | 각 서비스 `go.mod`의 `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/*` require 버전 |

CLI 4종은 소스를 체크아웃하지 않고도 `build.sh`가 공개 저장소 `hive-ao/hive-releases`의 GitHub Release(`<cli>/<버전>/<cli>-<os>-<arch>`)에서 고정 버전 바이너리를 인증 없이 받아 설치할 수 있다(`grafana-cli` 제외) — 이 방식 때문에 "고정 파일"이 `go.mod`가 아니라 별도 텍스트 파일로 분리되어 있다. 새 CLI/SDK 릴리스가 나왔다고 자동으로 반영되지 않으므로, CLI/SDK 쪽에서 기능이 추가되면 이 저장소 쪽 고정값도 사람이 직접 올려야 한다(예: `docs/work-20260809-mcp-dependency-version-check.md`).

> **현황(2026-11-04, CLI 모노레포)**: CLI 13개는 `hive-ao/go-platform-cli`(비공개)의 `cli/<이름>`으로 옮겼다. 공개 Release 태그(`<cli>/vX.Y.Z`)·자산 이름(`<cli>-<os>-<arch>`)은 그대로라 `build.sh`가 받는 경로는 바뀌지 않는다.
>
> **현황(2026-11-04)**: CLI 저장소는 GitHub `hive-ao` 조직으로 이관됐고, 태그 push 시 garble 빌드본을 공개 저장소 `hive-ao/hive-releases` Release(태그 `<cli>/<버전>`)에 올린다. `services/*/build.sh` 4종은 이 Release에서 인증 없이 `curl -fL`로 받는다(`<CLI>_CLI_RELEASE_REPO`로 저장소 변경 가능). GitLab Package Registry와 그 읽기 토큰은 쓰지 않는다.

## 현재 구현 한계

- `deployments/docker-compose.yml`은 아직 없다. `gitlab-mcp`/`dooray-mcp`는 mcp.json이 로컬 서브프로세스(stdio)로 구동하는 성격이라 Docker 배포와는 맞지 않는다 — 추후 HTTP 기반 서비스가 추가되면 그때 작성한다.
- `Procfile`은 각 MCP 서버를 개별적으로 `go run`하는 참고용이다. stdio 기반 서버라 `goreman`으로 여러 개를 한 번에 띄워도 상호작용(표준입력)은 별도로 붙여야 한다.
- CI는 GitHub Actions(`.github/workflows/ci.yml`)이며 `push`/`pull_request`마다 모듈 15개(`pkg/climcp`, `pkg/eventmcp`, `services/*`)를 순회하며 `go vet`/`go test`/`go build`를 검증한다. publish(S3)/deploy(CodeDeploy·systemd) 단계는 아직 없다 — 이 리포의 서비스들은 아직 상주 배포 인프라(`appspec.yml`, 배포 스크립트, systemd 유닛)가 없어 배포할 대상이 없다. 상주 배포가 실제로 구성되면 그때 `~/.claude/guidelines/go.md`의 CI/CD 섹션을 따라 확장한다. 기존 `.gitlab-ci.yml`은 GitLab 시절 설정이라 남아 있을 뿐 현재 CI는 아니다.
- `dooray-webhook-mcp`/`dooray-poll-mcp`는 `github.com/hive-ao/go-integrations-sdk/pkg/dooray`, `gitlab-webhook-mcp`/`gitlab-poll-mcp`는 `.../pkg/gitlab`, `github-poll-mcp`는 `.../pkg/github`, `slack-poll-mcp`는 `.../pkg/slack`(모두 hive-ao 비공개 GitHub 모듈)에 의존한다. CI 러너에는 이 비공개 저장소 인증 정보가 기본으로 없어 fetch가 실패하므로, `build` job이 `GOPRIVATE=github.com/hive-ao/*`와 `git config url.insteadOf`로 `SDK_GITHUB_TOKEN`(hive-ao 저장소 read 권한 토큰, Actions 시크릿)을 주입해 인증한다. GitHub Actions 기본 `GITHUB_TOKEN`은 다른 private 저장소를 읽지 못해 별도 토큰이 필요하다. 이 설정은 job 전체에 한 번 적용되므로 모든 서비스 모듈을 커버한다. 로컬은 `gh auth login` 자격증명으로 충분하다.
- MCP 서버 바이너리 자체의 자동 설치(`go install` 기반)는 미구현 — `docs/mcp-design.md`의 "현재 구현 한계" 참고.
- `gitlab-webhook-mcp`/`dooray-webhook-mcp`/`github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp`는 구현 완료했으나 상주 배포(systemd/Docker)는 아직 없다 — 로컬 `go run ./cmd`/`goreman`까지가 범위. 웹훅 등록/폴링 대상 등록 자체도 수동이다. 상세는 `docs/event-mcp-design.md`의 "현재 구현 한계" 참고.

## 참고한 기존 프로젝트

- `go-claude-cli`: 폴더 구조·`build.sh`·`.gitmessage.txt`·`.gitignore` 관례를 참고했다. 단일 모듈 구조 프로젝트이며, MCP 서버 관련 내용은 `docs/worker.md`·`docs/design.md`에 개념 설계(GitLab MCP Server, Dooray MCP Server 역할 분리)만 존재하고 실제 구현 코드는 없어 개념 참고로만 사용했다.
