# 연결 프로필 확장 — grafana·slack·kafka·ga4·github (2026-10-17)

사람 지시(하이브 결정 답, 그대로): "다른 것들도 다중 설정이 필요한지 확인하고 확장해라." — aws 프로필 요구(`20261017-aws-own-profiles.md`)에 이어서.

모델·선택 순서·하위 호환은 [`20261010-multi-host-profile.md`](./20261010-multi-host-profile.md) 결정 1~4, 구현 형태는 [`20261014-dooray-profile.md`](./20261014-dooray-profile.md)와 같다. 이 문서는 **차이만** 적는다.

## 조사 (설정 구조를 코드에서 확인)

| 서비스 | CLI 설정이 쥔 계정 값 | 프로필 | 다중 설정이 필요한가 |
|---|---|---|---|
| gitlab·dooray·sonarqube·cloudflare·youtube | — | CLI·MCP 모두 있음 | 끝 |
| aws | 키·리전 | 진행 중(`20261017-aws-own-profiles.md`) | 끝 |
| **grafana** | `default.host`·`default.token` | 없음 | **필요** — Grafana 인스턴스·조직마다 호스트와 토큰이 다르다 |
| **slack** | `default.bot_token` | 없음 | **필요** — 워크스페이스마다 봇 토큰이 다르다 |
| **kafka** | `default.bootstrap_servers`·`client_id` | 없음 | **필요** — 클러스터(환경)마다 다르다 |
| **ga4** | `default.credentials_file`·`default_property` | 없음 | **필요** — 서비스 계정·속성마다 다르다 |
| **github** | `default.token` (호스트 필드 없음) | 없음 | **필요** — 계정(토큰)이 여럿이고 Enterprise 호스트가 있다. 기존 계획(`20261010-multi-host-profile.md` 작업 3·5)이 SDK baseURL 선행으로 미뤄 둔 몫 |
| git | 없음(로컬 저장소, 계정 값 없음) | — | **불필요** |
| quality | 없음(로컬 커버리지 보고서 읽기) | — | **불필요** |
| *-poll·*-webhook MCP | 자체 설정(`token_env` 등) | — | 범위 밖(CLI 설정을 읽지 않는다) |

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **grafana·slack·kafka·ga4·github 다섯을 dooray와 같은 방식으로 확장한다.** 형식은 gitlab-cli 1차와 같다: `default.profile`(기본 프로필 이름) + 최상위 `profiles.<이름>.*`. 선택 순서 `--profile` → `<CLI>_PROFILE` → `default.profile` → `default`. 🔴 **하위 호환이 절대 조건이다** — `profiles`가 없는 지금 파일(`default.*`만)은 프로필 `default`로 그대로 동작한다.
2. **프로필이 담는 필드**(프로필에 없는 필드는 `default.*`로 채우지 않는다 — 다른 계정 값과 섞이지 않게):
   - grafana: `host`·`token`
   - slack: `bot_token`
   - kafka: `bootstrap_servers`·`client_id`
   - ga4: `credentials_file`·`default_property`
   - github: `token`·`host`(선택, 비면 github.com)
   - `output`·`agent`·`timeout`·`repo` 등 계정과 무관한 값은 프로필로 옮기지 않는다.
3. **CLI에 `config profile list`** — `--agent --json`이면 이름·(호스트가 있으면 host)·기본 여부만, 토큰·키·자격 파일 내용은 없다. 계정에 묶인 로컬 상태(캐시·등록부)가 있으면 default는 기존 경로 그대로, 다른 프로필은 `-<이름>`으로 나눈다.
4. **MCP**: 각 서비스의 모든 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `--profile`로 넘기고(`pkg/climcp.ProfileInput` 임베드), 새 툴 `profile_list`를 둔다. 생략하면 인자에 `--profile`이 없다. 참고 구현: `services/dooray-mcp`(0e84f2a), `services/gitlab-mcp`(5b507d3).
5. **github은 SDK가 선행이다**: `go-integrations-sdk` PR #8(`feat/youtube-sdk`, GitHub Enterprise baseURL, d619be2)이 열려 있다 — 병합과 `pkg/github/v0.8.0` 태그는 사람 몫(이미 승인된 사항, 기록은 계획자 메모리). 그 뒤 github-cli(프로필·host)와 github-mcp를 푼다.
6. **하이브 카탈로그 폼**(`profiles: true`)은 범위 밖 — 각 CLI 릴리스가 서면 하이브 계획자에게 스레드(#03317bde)로 알린다.
7. **순서**: CLI 넷(grafana·slack·kafka·ga4)은 저장소가 달라 독립이라 한꺼번에 낸다. MCP는 한 저장소의 `docs/mcp-design.md`·README·CHANGELOG를 같이 고쳐 겹치므로 `묶음: 프로필 확장 MCP`로 직렬이다. 각 MCP는 해당 CLI 릴리스 태그(사람) 뒤에 푼다. 🔴 CLI·이 저장소 릴리스 태그와 각 `*_CLI_VERSION` 올리기는 사람이 결정한다. 작업자는 커밋까지만 한다.

## 작업

### A. CLI 프로필 — `go-grafana-cli`·`go-slack-cli`·`go-kafka-cli`·`go-ga4-cli` (각 독립 1건)
- 각 저장소의 소유 파일: `internal/config/*`, `internal/cli/root.go`(전역 `--profile`), `internal/cli/config`(새 `config profile list`), README·`docs/`·`config.yaml.example`·CHANGELOG·changelog.
- 참고 구현: `../go-gitlab-cli` 커밋 842904b, `../go-dooray-cli` 03f7cf4. 브랜치는 `origin/main`에서 딴다.
- 완료 기준: 결정 1~3이 성립한다. ① `default:`만 있는 기존 파일이 프로필 없이 그대로 동작한다 ② 없는 프로필은 명확한 오류(`--agent`에서도) ③ `config profile list --agent --json`에 비밀이 없다 ④ 프로필 간 로컬 상태가 섞이지 않는다(해당될 때) ⑤ 전체 테스트·빌드 통과.

### B. go-github-cli 프로필·host (선행: SDK PR #8 병합과 `pkg/github/v0.8.0` 태그 — 사람)
- A와 같은 기준 + 프로필 `host`가 있으면 SDK baseURL로 넘긴다(비면 github.com). `go.mod`를 `pkg/github v0.8.0`으로.

### C. MCP `profile` 입력 — grafana → slack → kafka → ga4 → github (직렬, 선행: 각 CLI 태그)
- 저장소 `go-mcp-server`. 소유 파일: `services/<서비스>-mcp/**`, `skills/<서비스>-mcp`, `docs/mcp-design.md`의 해당 절, README(루트·서비스), CHANGELOG·changelog, 서비스의 `*_CLI_VERSION`(있으면 — 올리는 값은 사람이 CLI를 릴리스한 뒤).
- 완료 기준: 모든 툴이 `profile`을 받아 `--profile`로 넘긴다(가짜 CLI 인자 확인), `profile_list`가 있다, 생략 시 인자에 `--profile`이 없다, 삭제 거부 스텁 그대로, `go vet`·`go test` 통과.

## 범위 밖

- 하이브 카탈로그 폼, `*-poll`·`*-webhook` MCP, git·quality.
- 사람 — SDK PR #8 병합과 `pkg/github/v0.8.0` 태그, 각 CLI·이 저장소 릴리스 태그.

## 진행

- [ ] A CLI(todo, 독립): grafana #231cb08f · slack #9b3a85fd · kafka #00c76b87 · ga4 #a1390f65
- [ ] B github-cli #6d06bac4 (백로그 — SDK PR #8 병합·`pkg/github/v0.8.0` 태그 뒤 todo)
- [ ] C MCP(백로그, 직렬 — 해당 CLI 태그가 서면 todo): grafana #ed2999d0 → slack #5f80d1ea → kafka #64ddae80 → ga4 #d2047504 → github #96fbfbc4
