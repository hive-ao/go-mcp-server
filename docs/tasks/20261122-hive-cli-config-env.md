# 런타임 설정 env — `HIVE_CLI_CONFIG` → `<NAME>_CLI_CONFIG_DATA` (2026-11-22)

상태: 할일 등록(원문 `#6cbff3bd`, go-platform-cli 계획자가 넘김). 계약 정본은 hive 저장소 `docs/design-mcp-cli-standard.md` 「런타임 설정 — `HIVE_CLI_CONFIG`」, 원본 CLI 쪽은 go-platform-cli `docs/tasks/20261122-config-data-env.md`.

## 요구 (사람 원문 그대로)

- 결정 답(11-22): "1 채택 — 메모리만: 실행기 하이브가 `hivectl mcp call`용 MCP 프로세스를 띄울 때 메인에서 받은 키를 env로만 넣고 디스크에 쓰지 않는다 — 재기동·재연결 때 다시 받는다"

## 지금 (feat/config-standard 96f05e0 실측)

- `*-mcp`는 `config <schema|get|export|apply|verify>`(`pkg/climcp/config.go` `RunConfig`)와 MCP stdio 서버 두 길이 있다.
- 원본 CLI 호출은 모두 `pkg/climcp/runner.go` `Run`의 `exec.CommandContext`다. `cmd.Env`를 비워 두므로 래퍼 프로세스 env를 그대로 물려준다.
- 표준 JSON → YAML 변환은 `pkg/climcp/yamlconfig.go` `YAMLConfig.Apply`(load → snapshot → desired → write → 직렬화 → 백업·파일 쓰기)에 있고, dooray만 자기 어댑터(`services/dooray-mcp/internal/config/config.go` `Apply`)를 쓴다.
- `ConfigSchema`에 `env_config` 칸이 없다.
- 원본 CLI의 `<NAME>_CLI_CONFIG_DATA`는 go-platform-cli `#e57d643a`(gitlab·github, 진행 중)·`#a722ccf2`(나머지 10개)가 만든다.

## 결정 (계획자 판단)

1. **변환은 apply와 같은 코드를 쓴다.** `YAMLConfig`·dooray 어댑터의 Apply를 「노드 트리에서 YAML 바이트를 만드는 부분」과 「백업·파일 쓰기」로 가르고, 빈 문서에서 출발해 바이트만 내는 `Render(state ConfigState) ([]byte, error)`를 더한다. 파일을 읽지도 쓰지도 않는다. `pkg/climcp`에는 선택 인터페이스(예: `ConfigRenderer`)로 둔다.
2. **주입은 프로세스 시작 때 한 번.** `pkg/climcp`에 도우미(예: `ApplyRuntimeConfig(adapter, dataEnv string) error`)를 두고 각 서비스 `cmd/main.go`가 MCP 서버·`config` 분기보다 먼저 부른다. `HIVE_CLI_CONFIG`가 비어 있지 않으면: JSON을 `config apply`와 같은 규칙으로 읽고 검증 → `Render` → `os.Setenv(dataEnv, yaml)` → `os.Unsetenv("HIVE_CLI_CONFIG")`. 자식 CLI는 env를 물려받으므로 `Run`은 고치지 않는다. 실패하면 MCP 서버를 띄우지 않고 종료 코드 ≠ 0, 메시지에 env 이름만 적고 값은 적지 않는다.
3. **env가 있을 때 `config` 명령**: `schema`만 돈다. `get`·`export`·`apply`·`verify`는 종료 코드 2와 `{"error":{"code":"env_config",...}}`로 거절한다. 이유: `config`는 설정 화면용이고(계약), apply가 파일을 쓰면 「디스크에 쓰지 않는다」가 깨진다.
4. **`config schema`에 `env_config:true`** — `ConfigSchema`에 `EnvConfig bool \`json:"env_config,omitempty"\``를 더하고 아래 10개 서비스만 켠다.
5. **대상 10개와 env 이름**: aws-mcp `AWS_CLI_CONFIG_DATA` · cloudflare-mcp `CLOUDFLARE_CLI_` · dooray-mcp `DOORAY_CLI_` · github-mcp `GITHUB_CLI_` · gitlab-mcp `GITLAB_CLI_` · grafana-mcp `GRAFANA_CLI_` · kafka-mcp `KAFKA_CLI_` · mariadb-mcp `MARIADB_CLI_` · slack-mcp `SLACK_CLI_` · sonarqube-mcp `SONAR_CLI_` (뒤는 모두 `CONFIG_DATA`).
6. **빼는 것**
   - ga4-mcp·youtube-mcp: 파일 칸(자격증명·토큰 파일)이 있어 실행기에 그 파일이 없으면 돌지 않는다. 원본 쪽도 파일 칸은 범위 밖(go-platform-cli 결정 5). `env_config`를 내지 않는다 — 하이브는 그런 CLI를 실행기에서 띄우지 않으므로 안전하다.
   - diskman-mcp·sshman-mcp: 원본이 다른 저장소다. 지금 요구에 없어 넘기지 않는다 — 필요해지면 go-diskman·go-sshman 계획자에게 넘긴다.
   - `*-poll-mcp`·webhook daemon: `hivectl mcp call` 대상(stdio CLI 래퍼)이 아니다.
7. **버전 맞물림**: 래퍼의 `env_config:true`는 원본 CLI가 `<NAME>_CLI_CONFIG_DATA`를 읽는 버전이어야 참이다. 이 저장소 릴리스(사람)는 go-platform-cli 릴리스 뒤에 하고, 릴리스 노트에 「필요한 CLI 최소 버전」을 적는다.

## 작업 — 할일 하나

- 브랜치: `feat/config-standard`에 이어 커밋.
- 소유 파일: `pkg/climcp/config.go`·`yamlconfig.go`·새 도우미 파일과 시험, `services/dooray-mcp/internal/config/config.go`, 대상 10개 서비스의 `cmd/main.go`(필요하면 `internal/config/config.go`)와 README 「하이브 설정 표준」 절, `CHANGELOG.md`·`changelog/20261122.md`.

## 완료 기준

- `HIVE_CLI_CONFIG`가 있으면 대상 서비스가 파일을 읽거나 쓰지 않고 자식 CLI에 `<NAME>_CLI_CONFIG_DATA`를 넘긴다. `Render` 결과는 같은 입력의 `Apply`가 빈 파일에 쓰는 내용과 같다(시험).
- env가 있을 때 `config get|export|apply|verify`는 2, `schema`는 돈다. 대상 10개 `schema`에 `env_config:true`, ga4·youtube 등엔 없다(시험).
- 실측: 아래 「진행 상태」의 릴리스 버전 원본 CLI를 공개 `hive-ao/hive-releases`에서 이 기계 아키텍처(`uname -sm` — macOS arm64면 `darwin-arm64`) 자산으로 임시 디렉터리에 받아 각 `*_MCP_CLI_BIN`(또는 PATH)으로 가리킨다. 자산 이름은 `<name>-cli-<os>-<arch>`, aws만 `aws-ro-cli-<os>-<arch>`(`github-cli release view --repo hive-ao/hive-releases <tag> --json`으로 확인). 래퍼는 `feat/config-standard`(래퍼 커밋 `a7a75cf` 포함)를 자기 체크아웃에 꺼내 저장소 안에서 `go build -o <임시>/bin/<svc> ./cmd/`로 빌드한다 — 저장소 밖 사본(`git archive`)에서 빌드하지 않는다. 설정 파일 없는 빈 `HOME` + `HIVE_CLI_CONFIG`만으로 gitlab-mcp·github-mcp의 조회 도구를 MCP stdio로 한 번 불러 결과가 온다. 끝난 뒤 그 `HOME` 아래 새 파일이 없다. 나머지 8개는 같은 방법, 자격증명이 없으면 「Render·주입까지, 실서버 미확인 — 이유」를 메모에.
- `make build test` 통과.

## 진행 상태

- [x] 래퍼 구현(할일 `#3469c4af`, 커밋 `d7359f0`) — 진짜 CLI 실측은 못 함(원본 소스 경로를 몰랐다, 선행 `#e57d643a`·`#a722ccf2`는 done)
- [x] go-platform-cli 릴리스(11-22, 공개 hive-ao/hive-releases): aws v0.5.0 · cloudflare v0.3.0 · dooray v0.8.0 · ga4 v0.4.0 · github v0.8.0 · gitlab v0.13.0 · grafana v0.4.0 · kafka v0.3.0 · mariadb v0.4.0 · slack v0.5.0 · sonar v0.3.0 · youtube v0.3.0 — 래퍼 10개의 「필요한 CLI 최소 버전」은 이 버전들이다
- [x] 실측(`#36b0c11d`, 11-22 이 맥 계획자) — 사람이 빌드한 `dist/` 래퍼 10개 + 릴리스 CLI, 빈 `HOME` + `HIVE_CLI_CONFIG`만으로 MCP stdio 도구 1회. gitlab·github·aws·grafana·sonarqube·dooray(`syaku` 프로필)는 실서버 결과가 오고, gitlab·github은 env를 뺀 대조군이 실패한다. cloudflare·kafka·mariadb·slack은 로컬 자격증명이 없어 「Render·주입까지, 실서버 미확인」(더미 값이 CLI에 닿음). 10개 모두 끝난 뒤 `HOME` 아래 새 파일 0. 래퍼 결함 없음. Dooray `default` 프로필 토큰은 실제 설정으로도 401 — 래퍼와 무관. 서비스별 표는 할일 메모
- [x] 병합 — 사람 결정 `#7b0488c6`: `feat/config-standard`에 받고(커밋 `a7a75cf`) 묶음이 끝나면 PR로 `main` — 11-22 PR #41을 열었다(PR CI 없음). ff 병합은 사람이 한다
- [ ] 릴리스(사람 — go-platform-cli 릴리스 뒤) → 계획자가 하이브 `#977a75d0` 스레드에 버전을 남긴다
