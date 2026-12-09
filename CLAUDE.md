# CLAUDE.md

## MCP 툴 노출 원칙

- **되돌릴 수 없는 작업(삭제·병합·초기화·강제 push 등)은 기본으로 막혀 있다. 여는 것은 사람이 `~/.config/hive-cli/allow.yaml`(go-platform-cli `pkg/guard`, 모든 CLI·MCP 공용)에 명령 경로를 넣는 것뿐이다**(사람 결정 2026-11-04: "기본은 삭제는 제공하지 않지만 설정으로 허가한다면 열어주는 거다 … 이미 개발된 것들도 포함", "MCP도 CLI 허용 목록을 따름").
- 그래서 CLI에 그 명령이 있으면 MCP 툴은 CLI를 그대로 부른다(`RegisterCLITool`) — 열지 말지는 CLI가 허용 목록으로 정하고, 막히면 CLI의 거부(code `not_allowed` 또는 거부 메시지)가 그대로 돌아간다. MCP가 따로 허용 목록을 읽거나 우회하지 않는다.
- CLI에 그 명령이 없거나 API가 지원하지 않으면 지금처럼 항상-거부 툴(`pkg/climcp.RegisterRefusedTool`, 서비스별 `internal/tools/delete.go`)로 둔다 — 툴이 없으면 AI가 왜 안 되는지 애매하게 설명하거나 우회를 시도할 수 있다. 메시지에 "왜 안 되는지"와 "사람이 어디서 직접 해야 하는지"를 적는다.
- 툴 설명에는 "기본으로 막힘 — 허용 목록에 있어야 실행"을 적는다. 에이전트는 허용 목록 파일을 고치지 않는다.

## 회사에 의존하지 않는다

- 🔴 **이 저장소의 MCP 코드는 회사에 의존하지 않는다.** 새 서비스·툴은 어느 환경이든 URL·토큰만 주면 쓰는 범용으로 설계한다. 사내 지침(`~/.claude/guidelines/frefins.md`)·사내 저장소·사내 인프라 값(사내 서버 주소·사내 품질 기준·사내 빌드 플러그인 등)을 설계 근거나 기본값으로 끌어오지 않는다. 예시 값은 로컬·공식 SaaS 기본값으로 든다.
- 기존 코드·스크립트·예시에 있는 회사 값(설치 스크립트의 사내 레지스트리 기본값, `.gitlab-ci.yml` 등)은 회사가 테스트베드라 들어간 것이다 — "회사 의존"이라며 지우지 않는다.
- 원칙을 말한 것을 여러 저장소를 고치는 정리 작업으로 넓혀 실행하지 않는다 — 그런 일은 먼저 묻는다.

## Git

- 🔴 **이 저장소의 커밋은 작성자·커미터 `syakuis <syaku@naver.com>`로 한다. 회사 메일(`@frefins.com`)로 커밋하지 않는다.** 이 기계의 git 전역 설정은 회사 계정이라, 저장소 로컬 설정이 비어 있으면 회사 메일로 찍힌다.
- 커밋 전에 `git config user.email`이 `syaku@naver.com`이 아니면 `git config --local user.name syakuis`·`git config --local user.email syaku@naver.com`으로 맞춘다(전역 설정은 건드리지 않는다).

## 새 저장소를 만들 때

- 🔴 비공개 저장소(`go-*-cli` 등)를 새로 만들면 **그 저장소에 Actions 시크릿 `SDK_GITHUB_TOKEN`을 직접 넣어야 한다.** `hive-ao`는 유료 요금제가 아니라 조직 시크릿을 비공개 저장소에 쓸 수 없다. 안 넣으면 CI·Release가 `Authentication failed for go-integrations-sdk`로 실패한다. 토큰을 넣는 것은 사람 몫이다 — 넣는 명령과 토큰 조건은 `docs/tasks/20261009-mcp-release.md` 「`SDK_GITHUB_TOKEN`」 절.
