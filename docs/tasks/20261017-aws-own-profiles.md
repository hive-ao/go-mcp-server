# aws-ro-cli·aws-mcp — `~/.aws`를 보지 않고 자기 설정의 프로필만 (2026-10-17)

## 배경

요구(사용자 원문, 하이브 계획자 fcbcda6c가 전달, 그대로): "aws mcp 는 ~/.aws 에 있는 키를 바라보게 되던데 이렇게 하지말고 설정에서 설정한 값만 사용하도록하자. 그리고 여러개 설정할수있어야한다. 즉 프로필마다 설정할수있어야한다." · "기본도 있어야 한다."

하이브 쪽 계약: `hive/docs/tasks/20261017-aws-mcp-own-profiles.md` 「CLI·MCP 쪽에 넘긴 계약」 1~6(hive 커밋 cf13e6ca). 하이브 할일 #9ad0b5df(백로그)가 이 릴리스를 기다린다.

지금(코드로 확인):
- SDK `go-integrations-sdk/pkg/aws/client.go` `New`가 `config.LoadDefaultConfig`(표준 체인 — 환경변수·`~/.aws`·SSO·인스턴스 역할)를 쓴다. `Options.Profile`은 `~/.aws`의 공유 설정 프로필 이름이다.
- `go-aws-cli`(`aws-ro-cli`)는 설정 파일이 없다. `--profile`·`--region` 전역 플래그를 SDK에 그대로 넘긴다. `Long` 설명이 표준 체인을 안내한다.
- `aws-mcp`의 모든 툴이 `profile`(= `~/.aws` 프로필)·`region` 입력을 받아 `--profile`·`--region`으로 넘긴다. `profile_list` 툴은 없다.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **표준 체인을 걷고 정적 자격증명만 쓴다 — 둘을 같이 두지 않는다.** SDK `New`는 `LoadDefaultConfig`를 부르지 않고 `aws.Config{Region, Credentials: StaticCredentialsProvider}`를 직접 만든다. 그러면 환경변수·`~/.aws`·SSO·IMDS를 읽을 길이 없다. `Options`는 `Profile`을 버리고 `AccessKeyID`·`SecretAccessKey`·`Region`(셋 다 필수)을 받는다. 키·리전이 비면 `New`가 오류로 끝난다(`IsAuth`가 참으로 읽는 오류 — 아래 3).
   - 호환을 깨는 변경이다(`Options.Profile` 삭제). `pkg/aws`는 소비자가 `go-aws-cli` 하나뿐이라 SDK 새 minor `pkg/aws/v0.2.0`으로 간다. 옛 체인 경로를 남기지 않는다 — 두 방식이 남으면 「어느 쪽이 쓰였나」가 매번 질문이 된다.
2. **설정 파일은 `~/.aws-ro-cli/config.yaml`(권한 600)**, `--config`로 경로를 바꿀 수 있다(go-cloudflare-cli와 같은 규칙). 형식은 CLI 가족 통일 형식(`20261010-multi-host-profile.md` 결정 1):
   ```yaml
   default:
     profile: default
   profiles:
     default:
       access_key_id: AKIA…
       secret_access_key: …
       region: ap-northeast-2
   ```
   하이브가 정한 설정 경로는 이 값이다(계약 1의 「CLI 릴리스가 정한 값」).
3. **고르는 순서** `--profile` → `AWS_RO_CLI_PROFILE` → `default.profile` → `default`. `AWS_PROFILE`·`AWS_*`는 보지 않는다.
   - 프로필이 파일에 없거나 `access_key_id`·`secret_access_key`가 비면 **종료 코드 2(인증 실패)** 로 끝나고, 메시지에 프로필 이름·설정 파일 경로·`aws-ro-cli config init --profile <이름>`을 적는다(`--agent`면 JSON 오류 봉투, 기존 `cliutil.classify`가 인증 오류를 2로 매긴다).
   - 실행 중에는 키를 환경변수에서 읽지 않는다. `AWS_RO_CLI_ACCESS_KEY_ID`·`AWS_RO_CLI_SECRET_ACCESS_KEY`는 **`config init`의 입력**일 뿐이다 — 「설정에서 설정한 값만」을 지킨다.
   - `--region`은 그 호출만 리전을 덮는다(사용자가 명시한 인자이지 주변 환경이 아니다). 프로필 리전도 `--region`도 비면 종료 코드 3(잘못된 인자).
4. **`config init --profile <이름> [--region <r>] [--config <경로>]`**: 키는 환경변수 `AWS_RO_CLI_ACCESS_KEY_ID`·`AWS_RO_CLI_SECRET_ACCESS_KEY`(없으면 TTY에서 숨김 프롬프트, TTY도 아니면 오류)로 받는다. `--region` 생략 시 `ap-northeast-2`. **그 프로필만 쓰고 다른 프로필·`default.profile`은 보존**한다(`default.profile`이 없을 때만 `default`로 채운다). 참고 구현: `go-cloudflare-cli/internal/config/save.go`·`internal/cli/config/init.go`.
5. **`config profile list`**: `--agent --json`이면 `[{name, region, default}]`만 준다(`default`는 기본 프로필 여부). 키는 어떤 출력에도 없다. 사람용은 표.
6. **`aws-mcp`**: 모든 툴(삭제 거부 스텁 제외)의 `profile` 입력 설명을 「aws-ro-cli 프로필 이름 — 생략하면 `default`」로 바꾸고, `region` 설명은 「생략하면 프로필의 리전」. 새 툴 `profile_list`가 `config profile list --agent --json`을 감싼다(참고 `services/sonarqube-mcp`의 `profile_list`). 툴 설명에서 `~/.aws`·「기본 자격증명 체인」 표현을 걷는다. 생략하면 인자에 `--profile`이 없다(기존과 같다).
7. **이전은 하지 않는다.** `~/.aws`를 읽어 설정 파일로 옮기는 명령은 만들지 않는다(요구에 어긋난다). 이미 `~/.aws`로 쓰던 사람은 하이브 설정 화면이나 `config init`으로 다시 넣는다.

## 사전 결정

- 각 단계 커밋이 끝나면 PR·병합·태그(SDK `pkg/aws/v0.2.0` → `go-aws-cli` 새 minor → `go-mcp-server` 새 minor)를 올려야 다음 단계가 풀린다 — 버전 올리기라 사람이 정한다(2026-10-17 결정 블록으로 올림). 작업자는 커밋까지만 한다.

## 의존 순서

```mermaid
flowchart LR
  A["1 SDK pkg/aws<br>정적 자격증명"] --> B["2 go-aws-cli<br>설정 파일·프로필"]
  B --> C["3 aws-mcp<br>profile 설명·profile_list"]
  C --> D["하이브 #9ad0b5df<br>카탈로그 aws.json"]
```

로컬 개발은 `go.work`로 미리 붙여 검증해도 된다. 커밋에는 넣지 않는다. 태그 전 CLI 커밋은 SDK 버전을 못 올리므로, 2는 SDK 태그가 선 뒤 `go.mod`를 `pkg/aws v0.2.0`으로 올려 커밋한다(3의 CLI 버전 파일도 같다).

## 작업

### 1. go-integrations-sdk — `pkg/aws` 정적 자격증명
- 저장소 `/Volumes/Develop/workspace/devtools/go-integrations-sdk`. 🔴 이 체크아웃은 `feat/youtube-sdk` 브랜치에 남의 미커밋(`go.work.sum`)이 있다 — 건드리지 않는다. `origin/main`에서 새 브랜치(`feat/aws-static-credentials`)를 따서 작업한다(워크트리가 필요하면 `git worktree`).
- 소유 파일: `pkg/aws/client.go`·`pkg/aws/aws_test.go`·`pkg/aws/README.md`·`pkg/aws/go.mod`·`go.sum`(필요 시)·저장소 CHANGELOG/changelog.
- 작업: 결정 1대로 `Options`·`New` 변경. 키·리전이 비면 `IsAuth`가 참으로 읽는 오류(`ErrNoCredentials` 같은 공개 오류 값)를 돌려준다. README의 「표준 체인」 문구 정정.
- 완료 기준: ① `New`가 환경변수 `AWS_ACCESS_KEY_ID`·`AWS_PROFILE`·`~/.aws`가 있어도 그것을 쓰지 않는다(환경을 심은 테스트로 확인) ② 키·리전이 비면 오류이고 `IsAuth(err)`가 참 ③ 기존 조회 테스트 통과, 커밋 `feat: pkg/aws가 정적 자격증명만 받는다 (표준 체인 제거)`.

### 2. go-aws-cli — 설정 파일·프로필·`config` 명령 (선행: 1, SDK 태그)
- 저장소 `/Volumes/Develop/workspace/devtools/go-aws-cli`. 🔴 체크아웃이 `ci/linux-release`(origin/main보다 1커밋 앞, 병합 전)에 있다 — `origin/main`에서 새 브랜치(`feat/own-profiles`)를 따고, linux 릴리스 커밋과 섞지 않는다.
- 소유 파일: `internal/config/*`(새), `internal/cli/config/*`(새), `internal/cli/root.go`, `internal/cli/cliutil/run.go`(설정에서 키를 읽어 SDK로), `internal/cli/whoami`(필요 시), `README.md`, 설정 예시 파일, `go.mod`·`go.sum`, CHANGELOG·changelog.
- 작업: 결정 2~5. `AddGlobalFlags`의 `--profile` 설명을 「aws-ro-cli 설정의 프로필」로, `--config` 추가. 루트 `Long`의 「표준 자격증명 체인」 설명을 정정. 설정 로딩은 go-cloudflare-cli를 참고(viper + `AWS_RO_CLI_PROFILE`). `go.mod`를 `pkg/aws v0.2.0`으로.
- 완료 기준: ① 환경에 `AWS_*`·`~/.aws`를 심어도 쓰지 않는다 ② 프로필 없음·키 비움 → 종료 코드 2와 안내 메시지(`--agent`에서도 JSON 봉투) ③ 고르는 순서 4단계가 각각 동작 ④ `config init`이 다른 프로필·`default.profile`을 지우지 않고 파일 권한이 600 ⑤ `config profile list --agent --json` 출력에 키가 없다 ⑥ 전체 테스트·빌드 통과. 커밋 `feat: 설정 파일의 프로필만 쓰는 자격증명 (표준 체인 제거)`.

### 3. go-mcp-server — `aws-mcp` (선행: 2, CLI 태그)
- 소유 파일: `services/aws-mcp/**`, `skills/aws-mcp`, `docs/mcp-design.md`의 aws 절, `README.md`(루트·서비스), `CHANGELOG.md`·`changelog/`.
- 작업: 결정 6. `profile_list` 추가, `identity.go`의 `Profile`·`Region` 설명 정정, 툴 설명·README·스킬에서 `~/.aws` 안내를 걷고 「`aws-ro-cli config init`으로 프로필을 넣는다」로. `build.sh` 말미 안내도 맞춘다.
- 완료 기준: 모든 툴이 `profile`을 받아 `--profile`로 넘기고(가짜 CLI 인자 확인) 생략하면 `--profile`이 없다, `profile_list`가 있다, 삭제 거부 스텁 그대로, `go vet`·`go test` 통과. 커밋 `feat: aws-mcp profile 설명 정정과 profile_list`.

## 범위 밖

- 하이브 카탈로그·설정 화면(`aws.json`, method `"aws"` 제거) — 하이브 #9ad0b5df.
- `~/.aws` → 설정 파일 이전 도구(결정 7).
- 사람 — SDK·CLI·MCP 태그와 PR 병합.

## 진행

- [ ] 1 SDK — #9fca2ab9 (todo)
- [ ] 2 go-aws-cli — #3bda02d1 (백로그, 선행 1 · SDK 태그가 서면 todo로 올린다)
- [ ] 3 aws-mcp — #a55b1ef4 (백로그, 선행 2 · CLI 태그가 서면 todo로 올린다)
- 설정 파일 경로(하이브 `aws.json`의 `config`): `~/.aws-ro-cli/config.yaml`
