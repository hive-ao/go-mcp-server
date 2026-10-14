# 두레이 연결 프로필 — 토큰(사용자) 여럿을 한 서비스에서 (2026-10-14)

2차 작업: [`20261010-multi-host-profile.md`](./20261010-multi-host-profile.md) 결정 6이 미뤄 둔 dooray 몫이다. 모델·선택 순서는 그 문서 결정 1·2·4와 같다. 이 문서는 **차이만** 적는다.

## 배경

요구(사용자 2026-10-13, 그대로): "dooray 에 인증키 즉 사용자한명만 넣을수있는 데 여러명을 사용할수있게하자. 기본은 현재 설정을 기본으로 해야한다. 아니면 이미 사용중인 서비스에 문제가 생길수있다."

지금: `dooray-cli`는 `~/.config/dooray-cli/config.yaml`의 `dooray.host`·`dooray.token` 하나만 읽는다(`--host`·`--token`·`DOORAY_CLI_HOST`·`DOORAY_CLI_TOKEN`으로 1회 덮기만 된다). `dooray-mcp` 툴에는 `profile` 입력이 없다. 그래서 메신저·업무 댓글이 항상 그 토큰 주인 이름으로 나간다.

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **프로필 하나 = 두레이 토큰(사람) 하나.** 같은 호스트(`https://api.dooray.com`)에 사용자만 다른 프로필도, 호스트가 다른 프로필(사내 두레이 등)도 같은 모양이다.
2. **형식은 gitlab-cli 1차와 같다**: `dooray.profile`(기본 프로필 이름) + 최상위 `profiles.<이름>.*`. 선택 순서 `--profile` → `DOORAY_CLI_PROFILE` → `dooray.profile` → `default`. 🔴 **하위 호환이 절대 조건이다** — `profiles`가 없는 지금 파일은 프로필 `default`로 읽고 동작이 바이트 단위로 같아야 한다(요구). `--host`·`--token`·`DOORAY_CLI_HOST`·`DOORAY_CLI_TOKEN`은 선택된 프로필 값을 덮는다.
3. **프로필이 담는 필드**: `host`·`token`·`web`·`adminHost`·`adminToken`·`fileHost` — 전부 계정에 묶인 값이다. 프로필에 없는 필드는 `dooray.*`(= default 프로필) 값으로 **채우지 않는다**(다른 사람 토큰과 섞이지 않게). `output`·`agent`·`cache.ttl_minutes`는 전역 그대로.
4. **캐시·등록부는 프로필별로 나눈다.** `cache.json`(프로젝트·위키 ID 조회 캐시)과 `registry.json`(등록 장부)은 호스트·계정마다 ID가 다르다. default 프로필은 기존 경로 그대로(`cache.json`·`registry.json`), 다른 프로필은 `cache-<이름>.json`·`registry-<이름>.json`. `dooray.registry`·`cache.path`를 명시했으면 그 값을 그대로 쓴다(프로필 분리 없음 — README에 적는다).
5. **CLI에 `config profile list`.** `--agent --json`이면 이름·host·기본 여부만, 토큰·adminToken 없음(gitlab-cli와 같은 출력 모양).
6. **MCP**: `dooray-mcp`의 모든 툴(삭제 거부 스텁 제외)이 선택 입력 `profile`을 받아 `--profile`로 넘긴다 — `pkg/climcp.ProfileInput` 임베드. 새 툴 `profile_list`. 생략하면 기본 프로필이라 지금 쓰는 사용자는 아무것도 안 바뀐다. 툴 설명에 "누구 이름으로 나가는 호출인지 헷갈리면 `member_me`로 확인"을 적는다 — 메신저·댓글처럼 쓰기 툴이 토큰 주인 이름으로 나가기 때문이다. 참고 구현: `services/gitlab-mcp`.
7. **범위 밖(이번엔 안 한다)**: 하이브 카탈로그 폼(`hive/data/mcp-catalog/dooray.json`의 `profiles: true`) — CLI 릴리스 뒤 하이브 스레드 #03317bde로 알린다. `dooray-poll-mcp`·`dooray-webhook-mcp`는 CLI 설정을 안 읽고 자체 설정(`token_env`)을 쓰므로 해당 없다.

## 의존 순서

`go-dooray-cli`(프로필) → `go-mcp-server` `dooray-mcp`(`profile` 입력). SDK 변경은 없다(호스트·토큰은 이미 생성자 인자).

- 🔴 CLI 릴리스 태그와 `services/dooray-mcp/DOORAY_CLI_VERSION` 올리기, 이 저장소 릴리스는 버전 올리기라 사람이 결정한다. 작업자는 커밋까지만 한다.

## 작업

### 1. go-dooray-cli — 프로필
- 소유 파일: `internal/config/*`, `internal/cli/config`(새 `config profile list`), `internal/cli/root.go`(전역 `--profile`), `internal/cli/cliutil/registry.go`·`resolve.go`(프로필별 경로), `internal/cache`(필요하면), README·`docs/design.md`·`config.yaml.example`·CHANGELOG·changelog
- 참고 구현: `../go-gitlab-cli`의 커밋 842904b(`internal/config/resolve.go`, `internal/cli/config/config.go`).
- 완료 기준: 결정 2~5가 성립한다. 특히 ① `dooray:`만 있는 기존 파일이 프로필 없이 그대로 동작한다 ② 없는 프로필은 명확한 오류(`--agent`에서도) ③ 프로필 간 캐시·등록부가 섞이지 않는다 ④ `config profile list` 출력에 토큰이 없다.

### 2. go-mcp-server — dooray-mcp `profile` (선행: 1)
- 소유 파일: `services/dooray-mcp/**`, `skills/dooray-mcp`, `docs/mcp-design.md`의 dooray 절, README(루트·서비스)
- 완료 기준: 모든 툴이 `profile`을 받아 `--profile`로 넘긴다(가짜 CLI로 인자 확인). `profile_list` 툴이 있다. 생략 시 인자에 `--profile`이 없다(기존과 동일). 삭제 거부 스텁은 그대로. 실제 CLI 통합 테스트(PATH에 없으면 skip)도 통과한다.

## 진행

- [x] 1 — #233c1876 go-dooray-cli 03f7cf4(브랜치 feat/dooray-profile, 푸시·릴리스 전) · [x] 2 — #fc083695 dooray-mcp 0e84f2a(실제 CLI 통합은 구빌드라 skip — CLI 릴리스 뒤 확인)
