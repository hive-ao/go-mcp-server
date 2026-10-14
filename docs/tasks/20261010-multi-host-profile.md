# 한 서비스에 호스트 여럿 — CLI 프로필·MCP `profile` 입력·하이브 설정 (2026-10-10)

## 배경

요구(사용자 원문): "mcp 설정에서 호스트가 여러개 일수도 있는 데 왜 하나만 고려한거지? gitlab 이나 github 이나 어쩐다잉?"

조사 결과 — 막힌 곳이 세 층에 있다:

| 층 | GitLab | GitHub | 이미 되는 것 |
|---|---|---|---|
| SDK `go-integrations-sdk` | `pkg/gitlab.NewClient(host, token, …)` — 호스트를 받는다 | `pkg/github`는 github.com 전용(README: Enterprise baseURL 미지원) | — |
| CLI | `go-gitlab-cli` 설정이 `default.host`·`default.token` 하나뿐(`--host`·`--token` 플래그로 1회 덮기만 가능) | `go-github-cli`는 호스트 필드 자체가 없다 | `go-sonar-cli`는 프로필(`--profile` → `SONAR_CLI_PROFILE` → `default`) |
| MCP(이 저장소) | `gitlab-mcp` 툴에 `profile` 입력 없음 | `github-mcp`도 없음 | sonarqube·cloudflare·aws·youtube-mcp는 모든 툴이 `profile`을 받는다 |
| 하이브 카탈로그 | `data/mcp-catalog/gitlab.json`이 `default:` 하나짜리 템플릿으로 설정 파일 **전체를 덮어쓴다**(`.bak.<시각>` 백업은 남김) | 같음 | sonarqube처럼 CLI가 프로필을 지원해도 하이브는 `default`만 쓰고, 다시 설정하면 다른 프로필이 백업 파일로 밀려난다 |

왜 하나만 고려됐나:
- gitlab·github CLI는 처음에 사내 GitLab 하나와 github.com 하나만 쓰던 환경을 기준으로 만들었다.
- 하이브 MCP 설계(hive `docs/tasks/20261010-hive-mcp.md`)는 조사 문서(`20261010-hive-mcp-facts.md`)에 cloudflare·youtube·aws·sonar의 프로필 구조를 적어 두고도, 설정을 `default:` 하나짜리 템플릿으로 덮어쓰게 정했다.
- go-mcp-server 계획자가 하이브에 넘긴 계약(`20261009-mcp-release.md` 결정 2)은 설치 원천만 다뤘다. "CLI 프로필을 존중하고 설정 파일을 덮지 않는다"는 넣지 않았다.
- CLI 가족에 공통 프로필 형식이 없다. 그래서 하이브가 따를 하나의 규칙도 없었다.

## 결정 (계획자 판단)

1. **프로필 모델은 `go-cloudflare-cli`·`go-youtube-cli`의 형식으로 통일한다.** 이 CLI 가족의 프로필 형식은 지금 셋으로 갈려 있다: cloudflare·youtube는 `default.profile` + `profiles.<이름>.*`, sonar는 최상위 키가 프로필, gitlab·github은 프로필 없음. 하이브가 CLI마다 따로 코드를 짜지 않게 하려고 둘이 이미 쓰는 앞의 형식으로 맞춘다.
   - 형식: `default.profile`(선택된 프로필 이름) + `profiles.<이름>.host`·`profiles.<이름>.token`.
   - 고르는 순서: `--profile` → `<CLI>_PROFILE` 환경변수 → `default.profile` → `default`.
   - 하위 호환: `profiles`가 없고 `default.host`·`default.token`만 있는 지금의 파일은 프로필 `default`로 읽는다(이전 작업 없음).
   - sonar의 형식 정렬은 2차에서 한다.
2. **CLI에 `config profile list` 명령을 둔다.** `--agent --json`이면 프로필 이름·호스트·기본 여부만 준다. 토큰은 주지 않는다.
3. **GitHub Enterprise**: SDK `pkg/github`가 baseURL을 선택 인자로 받는다(비우면 github.com). CLI 프로필의 `host`는 선택값이다(비우면 github.com).
4. **MCP**: gitlab·github-mcp의 모든 툴이 선택 입력 `profile`을 받아 CLI에 `--profile`로 넘긴다(생략하면 기본 프로필). 새 툴 `profile_list`가 CLI `config profile list`를 감싼다. 툴 설명에 "호스트가 여럿이면 `profile_list`로 고르고, 사용자가 URL을 주면 그 호스트의 프로필을 쓴다"를 적는다. 참고 구현: `services/sonarqube-mcp`.
5. **하이브 카탈로그**(하이브 계획자에게 넘김): 프로필을 지원하는 CLI는 설정 폼이 프로필 목록(추가·수정·삭제·기본 지정)이 되고, 쓰기는 **그 프로필 키만 바꾸고 나머지 프로필은 보존**한다. 확인(verify)은 프로필마다 한다. sonarqube·cloudflare·aws·youtube에도 같이 적용한다.
6. **1차는 GitLab·GitHub만.** dooray·grafana·slack·kafka도 같은 패턴이 필요하지만, 1차가 끝난 뒤 같은 방식으로 2차로 한다.

## 의존 순서

```mermaid
flowchart LR
  A["SDK pkg/github baseURL"] --> C["go-github-cli 프로필"]
  B["go-gitlab-cli 프로필"] --> D1["gitlab-mcp profile"]
  C --> D2["github-mcp profile"]
  B --> E["하이브 카탈로그 프로필 폼"]
```

- 🔴 SDK 모듈 태그·CLI 릴리스 태그·이 저장소 릴리스 태그는 버전 올리기라 사람이 결정한다. 각 단계 커밋이 끝나면 다음 단계를 풀기 위해 그 태그를 결정으로 올린다.
- 로컬 개발에서는 `go.work`나 `replace`로 미리 붙여 검증해도 된다. 단, 커밋에는 넣지 않는다.

## 작업

### 1. go-integrations-sdk — `pkg/github` baseURL
- 소유 파일: `pkg/github/client.go`·그 테스트·`pkg/github/README.md`
- 완료 기준: baseURL을 주면 그 주소로, 비우면 github.com으로 요청한다(httptest로 확인). 기존 호출부는 컴파일이 깨지지 않는다(새 생성자나 옵션 추가).

### 2. go-gitlab-cli — 프로필
- 소유 파일: `internal/config/*`·`internal/cli`의 전역 플래그와 `config` 명령·README·docs
- 완료 기준: `--profile`/`GITLAB_CLI_PROFILE`로 프로필을 고르고, 없는 프로필은 명확한 오류로 끝난다. `default:`만 있는 기존 파일이 그대로 동작한다. `config profile list --agent --json`에 토큰이 없다.

### 3. go-github-cli — 프로필 + 호스트 (선행: 1과 SDK 태그)
- 2와 같은 기준이다. 프로필 `host`가 있으면 SDK baseURL로 넘긴다.

### 4. go-mcp-server — gitlab-mcp `profile` (선행: 2와 CLI 릴리스)
- 소유 파일: `services/gitlab-mcp/**`, 필요하면 `pkg/climcp`, `skills/gitlab-mcp`, `docs/mcp-design.md`의 gitlab 절
- 완료 기준: 모든 툴이 `profile`을 받아 `--profile`로 넘긴다(가짜 CLI로 인자 확인). `profile_list` 툴이 있다. 실제 CLI 통합 테스트(PATH에 없으면 skip)도 통과한다.

### 5. go-mcp-server — github-mcp `profile` (선행: 3과 CLI 릴리스)
- 4와 같은 기준이다.

### 6. 하이브 — 카탈로그 프로필 폼 (하이브 계획자)
- 결정 5. 하이브 경로 할일로 넘긴다.

## 진행

- [x] 1 — #6960923b go-integrations-sdk d619be2(브랜치 feat/youtube-sdk, 푸시·태그 전) · [x] 2 — #dbc2273b go-gitlab-cli 842904b(브랜치 feat/config-profile, 푸시·릴리스 전) · [x] 4 — #e83a4176 5b507d3(pkg/climcp ProfileInput 임베드 방식 — 넣은 툴만 --profile) · [ ] 3 — SDK 태그 뒤 · [ ] 5 — 3 뒤 · [x] 6 — hive #03317bde 183f8ab9 완료(cloudflare·youtube 바로 사용; 하이브 계획자 선점, hive docs/tasks/20261010-mcp-cli-profiles.md, 화면 용어 「연결」). 🔴 gitlab·github CLI가 통일 형식으로 릴리스되면 #03317bde 스레드로 알린다 — 하이브는 카탈로그 JSON에 profiles: true만 켠다
- 2차(dooray·grafana·slack·kafka): 1차가 끝난 뒤 등록한다.
