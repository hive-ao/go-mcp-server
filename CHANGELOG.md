# CHANGELOG

## 2027-01-01 (google-mcp 계정 이메일)
- `google-mcp config verify`가 연결한 구글 계정의 이메일을 `detail.email`로 알린다. 상세는 `changelog/20270101.md`.

## 2026-12-31 (google·youtube·ga4 로그인의 web_return)
- `google-cli`·`youtube-cli`·`ga4-cli`가 다른 기기 브라우저 로그인을 알면 `config schema`의 구글 로그인에 `web_return: true`가 붙는다. 상세는 `changelog/20261231.md`.

## 2026-12-23 (google-mcp 구글 광고 조회)
- `google-mcp`에 `ads_accounts`·`ads_campaigns`·`ads_report`·`ads_query`(모두 조회, 101개 → 105개)와 권한 칸 `scope_ads`(`readonly`만, 기본 고르지 않음). `ads` 명령이 든 `google-cli`가 필요하다. 상세는 `changelog/20261223.md`.

## 2026-12-23 (google·youtube·ga4 구글 로그인, 구글 서비스 도구)
- 세 MCP가 키·클라이언트 ID 없이 「구글 로그인」(하이브 클라우드)으로 연결되고 프로필마다 다른 계정을 쓴다. `config schema`의 `auth`에 `ready_services`·`not_ready_reason`. google-mcp에 문서·스프레드시트·프레젠테이션·할일·연락처·설문지·미트·서치콘솔 도구 31개. 상세는 `changelog/20261223.md`.

## 2026-12-22 (google-mcp 프로필·로그인)
- `google-mcp`의 계정이 프로필이 되고, 프로필마다 공용 앱 로그인(지메일·챗·캘린더)·내 클라이언트 로그인·키 직접 입력을 섞어 쓴다. 로그인 토큰은 `config export`가 싣는다. 상세는 `changelog/20261222.md`.

## 2026-12-22 (프로필 안 구획 칸·CLI 토큰 되가져오기 공용)
- `pkg/climcp`: 구획 칸을 프로필이 있는 배치에서도 읽고 쓰고 지운다. CLI가 가진 갱신 토큰을 `config export`에 싣는 `CLIToken`을 m365에서 옮겨 왔다. m365는 설정에 토큰이 없어도 CLI의 토큰을 싣는다. 서비스의 배치·칸·`auth`는 그대로다. 상세는 `changelog/20261222.md`.

## 2026-12-22 (config schema의 인증 방식)
- `config`가 있는 21개 MCP의 `config schema`가 계정을 잇는 방식 `auth`를 낸다(지금은 모두 `key` 또는 없음). 다른 칸은 그대로다. 상세는 `changelog/20261222.md`.

## 2026-12-11 (메신저 메시지 읽기·readOnlyHint)
- `dooray-mcp`에 `messenger_message_list` 추가(60개 → 61개 툴, `dooray-cli messenger message list` 감쌈 — `DOORAY_CLI_VERSION` v0.11.0 이상 필요). dooray-mcp·google-mcp의 읽기 도구(목록·조회·검색)에 MCP 표준 주석 `readOnlyHint:true`를 달았다 — 쓰기·보내기·지우기 도구에는 달지 않는다(하이브 앱이 읽기 도구는 묻지 않고 부르게). 상세는 `changelog/20261211.md`.

## 2026-12-11 (비서 앱 MCP 7개 릴리스 패키지)
- `release.yml`에 `PACKAGE_SERVICES`(google·m365·apple·notion·telegram·brave·weather)를 두고 그 서비스는 실행 파일 말고 tar.gz·deb·rpm(nfpm)·Homebrew formula(`<svc>.rb`)·`SHA256SUMS`도 같은 Release에 올린다(`scripts/release/package.sh`, 패키지는 Actions에서만). google·telegram을 빌드 목록에 더하고 apple-mcp는 맥 전용(darwin 2개). 탭 동기화는 로컬 `scripts/release/tap-sync.sh`(push 안 함), `make nfpm-install`. 상세는 `changelog/20261211.md`.

## 2026-12-10 (weather-mcp)
- 새 weather-mcp(weather-cli를 감싸는 읽기 전용 MCP, 툴 5개 — forecast·air·history·geocode·api)와 하이브 설정 표준 config 추가. 키 없이 동작하고 `apikey`는 선택 secret, `verify`는 기본 위치(없으면 서울)로 forecast 한 번이며 `detail`을 비운다. pkg/climcp에 `YAMLField.Float`(좌표 칸을 숫자로 쓰기) 추가

## 2026-12-10 (brave-mcp·notion-mcp)
- 새 notion-mcp(notion-cli를 감싸는 MCP, 툴 28개)와 하이브 설정 표준 config 추가. 보관(archive) 3종·`api` 쓰기는 CLI 허용 목록이 열어야 실행되고 `block_update`로 보관하는 길도 막았다. Makefile·ci.yml·.gitlab-ci.yml의 등록 줄이 `notion-mcpservices/…`로 붙어 있던 것을 바로잡음
- 새 brave-mcp(brave-cli를 감싸는 읽기 전용 MCP, 툴 11개)와 하이브 설정 표준 config, pkg/climcp에 LayoutRoot(키가 문서 최상위인 설정) 추가

## 2026-12-10 (telegram-mcp)
- `services/telegram-mcp` 신설 — `telegram-cli`(봇 API + 계정 API/MTProto)를 `pkg/climcp`로 부르는 툴 29개(bot 18·user 7·`api`·`auth_status`·`auth_logout`·`profile_list`), `config schema|get|export|apply|verify`(비밀 칸 4개 `kind:secret`, `verify`는 `auth status`+`bot me`로 판정). `pkg/climcp` 러너가 `--` 앞에 `--agent --json`을 넣어 음수 chat id를 넘긴다. 상세는 `changelog/20261210.md`.

## 2026-12-10 (google-mcp)
- `services/google-mcp` 신설 — `google-cli`(지메일·챗·캘린더·드라이브·킵)를 `pkg/climcp`로 부르는 툴 70개(CLI 명령 전부 + `api_get`·`api_write`·`auth_status`), 모든 툴이 `profile`(계정)을 받는다. `config` 표준은 `client_id`·`client_secret`·`refresh_token`(secret)과 제품별 동의 범위 `scope_*`(choice)를 다루고, `verify`는 빈 칸을 `ok:false`+안내로 알린다. `pkg/climcp` YAML 어댑터의 `YAMLField.Section`이 점으로 중첩 매핑(`default.scopes`)을 가리킬 수 있게 했다. 상세는 `changelog/20261210.md`.

## 2026-12-10 (apple-mcp)
- `services/apple-mcp` 신설 — `apple-cli`(맥 Mail·Notes·Calendar·iCloud 드라이브)를 `pkg/climcp`로 부르는 툴 16개 + 항상-거부 삭제 스텁 4개, `config schema|get|export|apply|verify`(비밀 칸 없음, `verify`가 맥 권한 거절 시 `ok:false`와 허용 안내). 상세는 `changelog/20261210.md`.

## 2026-12-10 (m365-mcp)
- 새 `m365-mcp` — `m365-cli` 명령마다 툴(메일·캘린더·To Do·OneDrive·OneNote·`api_get`/`api_write`·`auth_status`, 48개)과 삭제 항상-거부 스텁 5개. 되돌릴 수 없는 명령은 CLI 허용 목록을 따른다. 하이브 설정 표준 `config`는 `client_id`·`client_secret`·`tenant`·`refresh_token`을 다루고, 리프레시 토큰 회전은 `verify`의 `detail.refresh_token_rotated`로 알리고 `export`가 현재 값을 돌려준다. `pkg/climcp` YAML 어댑터에 `default` 밖 섹션의 칸(`YAMLField.Section`)을 더했다. 상세는 `changelog/20261210.md`.

## 2026-12-09 (SDK 공개 — 토큰 제거)
- `ci.yml`·`release.yml`에서 `GOPRIVATE`·`SDK_GITHUB_TOKEN` git 인증 단계 제거. 토큰·GOPRIVATE 없이 SDK 의존 모듈(`dooray-webhook-mcp`) 빌드 확인. `.gitlab-ci.yml`은 그대로.

## 2026-12-09 (공개 전환 준비 — 자기 저장소 Release만)
- MIT `LICENSE` 추가. `release.yml`에서 garble 빌드·바이너리 문자열 점검·tools/list 대조·`hive-ao/hive-releases` 업로드(`PUBLIC_RELEASE_REPO`·`HIVE_RELEASES_TOKEN`)를 걷어 내고 일반 빌드만 이 저장소 Release에 올린다. 자산 이름 `<서비스>-<os>-<arch>` 그대로. 난독화용 `scripts/release/*`는 삭제. SDK 공개 전이라 `GOPRIVATE`·`SDK_GITHUB_TOKEN`은 남김. `build.sh`의 hive-releases는 MCP가 아니라 각 CLI(gitlab-cli 등) 바이너리를 받는 경로라 그대로 둔다. 이전 이력의 `mcp/…` 릴리스는 hive-releases에 남아 있다(삭제하지 않음).

## 2026-11-22 (런타임 설정 env HIVE_CLI_CONFIG)
- aws·cloudflare·dooray·github·gitlab·grafana·kafka·mariadb·slack·sonarqube `*-mcp`가 환경 변수 `HIVE_CLI_CONFIG`(config apply JSON)를 시작할 때 한 번 메모리에서 YAML로 바꿔 원본 CLI에 `<NAME>_CLI_CONFIG_DATA`로 넘긴다(디스크에 쓰지 않음). 이때 `config get|export|apply|verify`는 종료 코드 2, `config schema`는 `env_config:true`. `pkg/climcp`에 `Render`(파일 없이 YAML 바이트)·`ApplyRuntimeConfig`를 더했다. 상세는 `changelog/20261122.md`.


## 2026-11-07 (slack-mcp config 도움말)
- `slack-mcp config schema`의 봇 토큰 도움말에서 `xoxb-…`를 없애(「xoxb로 시작하는 봇 토큰」) 릴리스 금지 문자열 검사(`xox[abprs]-`)에 걸리지 않게 했다. 시험이 스키마에 그 패턴이 없음을 지킨다. 상세는 `changelog/20261107.md`.

## 2026-11-06 (config 표준 — diskman)
- `diskman-mcp config schema|get|export|apply|verify` — diskman의 `rules.yaml`(사용자 규칙, `lists.rules`)·`config.yaml`(stale·제외 칸)을 하이브가 제어·보관. `agent` 절은 스키마 밖이라 보존. `apply`는 쓰기 전에 `diskman --agent clean --rules`로 검사해 경고가 있으면 쓰지 않는다. 백업은 `backup-<시각>/` 디렉터리. MCP 도구로는 노출하지 않는다. 상세는 `changelog/20261106.md`.

## 2026-11-05 (config 표준 G4)
- `mariadb-mcp config schema|get|export|apply|verify` — `mariadb-cli` 설정 파일(`~/.mariadb-cli/config.yaml`)을 하이브가 제어·보관한다. `default` 섹션이 프로필 `default`, 나머지는 `profiles.<이름>`. `pkg/climcp` YAML 어댑터에 정수 칸(`Int`)을 더했다(port·timeout을 숫자로 쓴다). MCP 도구로는 노출하지 않는다. 상세는 `changelog/20261105.md`.

## 2026-11-05 (config 표준 G3)
- `sshman-mcp config schema|get|export|apply|verify` — 터널·호스트를 목록 항목(`lists`, `ai_writable:false`)으로 하이브가 제어·보관. `config.json`을 직접 읽고 쓴다(모르는 키 보존·멱등·백업). 비밀번호는 키체인 소유라 스키마에 없다. MCP 도구로는 노출하지 않는다. 상세는 `changelog/20261105.md`.

## 2026-11-05 (config 표준 G2)
- 설정이 있는 `*-mcp` 10개(aws·cloudflare·ga4·kafka·youtube·github·gitlab·grafana·slack·sonarqube)에 `config schema|get|export|apply|verify`. 공통 어댑터는 `pkg/climcp/yamlconfig.go`, 시험 도우미는 `pkg/climcp/configtest`. 상세는 `changelog/20261105.md`.

## 2026-11-05 (config 표준)
- `pkg/climcp`에 하이브 설정 표준 접점 틀(`config.go`)과 `dooray-mcp config schema|get|export|apply|verify`. `dooray-cli` 설정 파일을 읽고 써서 하이브가 프로필·비밀을 제어·보관한다. 스키마 밖 키·주석 보존, 같은 입력이면 쓰지 않음, 바꿀 때 백업. MCP 도구로는 노출하지 않는다. 상세는 `changelog/20261105.md`.

## 2026-11-05 (보안)
- 허용 목록 우회 막음: CLI가 `HIVE_CLI_ALLOW_FILE`을 더는 읽지 않는다(경로는 계정 홈의 `~/.config/hive-cli/allow.yaml` 고정). sqlite·client·docker·terraform-mcp 통합 테스트는 환경변수로 막힌 상태를 만들 수 없어, 실제 허용 파일이 있으면 건너뛴다. README의 환경변수 안내를 지웠다.

## 2026-11-05 (sshman)
- 새 `sshman-mcp`(`tunnel_list`·`tunnel_start`·`tunnel_stop`·`tunnel_open`·`host_list`·`host_connect`·`tunnel_add|edit|rm`·`host_add|edit|rm`·`config_export_ssh`). go-sshman의 `--agent` 모드를 부른다. 터널 항목이 실행 명령을 담아 항목 쓰기가 임의 실행이 되므로 add·edit·rm과 export-ssh는 허용 목록(`sshman:`)으로 기본 막고, `host_connect`는 터미널이 필요해 늘 거부한다. `--agent --json`을 `--` 앞에 두는 자체 실행기. `sshman`은 공개 Release가 없어 build.sh가 받지 않는다. 상세는 `changelog/20261105.md`.

## 2026-11-05
- `slack-mcp` 채널 이름·스레드 찾기·읽기 범위 제한 — `message_list`에 `oldest`·`latest`·`query`·`threads_only`·`max_chars`(기본 500), `thread_view`에 `limit`(기본 20, 부모 + 최근 답글)·`latest`·`max_chars`, `channel_list`에 `query`·`limit`, 모든 `channel` 입력은 ID 또는 이름. 옛 `feat/slack-thread-reading`(미머지)을 현재 구조(`climcp.ProfileInput`)에 다시 옮김. 동작에는 해당 플래그가 든 `slack-cli`(go-platform-cli `cli/slack`) 릴리스가 필요하다. 상세는 `changelog/20261105.md`.
- 새 `diskman-mcp`(`disk_usage`·`clean_list`·`clean_delete`·`mem_usage`·`mem_kill`)·`sysman-mcp`(`service_status`·`service_logs`·`service_start`·`service_stop`·`service_restart`). diskman `mem_kill`은 허용 목록(`diskman: [mem kill]`), `clean_delete`는 diskman이 늘 거부하고 `human_command`를 돌려준다. sysman 제어는 열림(`sudo -n`, 암호가 필요하면 `permission`). 두 CLI는 공개 Release가 없어 build.sh가 받지 않는다. 상세는 `changelog/20261105.md`.

## 2026-11-04
- 새 `sqlite-mcp`(`query`·`tables`·`schema`, sqlite-cli v0.1.0)·`client-mcp`(`http_request`·`tcp_send`·`udp_send`·`tls_inspect`·`dns_lookup`·`websocket`, client-cli v0.1.0). sqlite `DELETE`·`DROP`·`REPLACE`·`VACUUM`와 HTTP `DELETE`는 CLI 허용 목록(기본 막힘), `--show-secrets`는 노출하지 않음. 상세는 `changelog/20261104.md`.
- 새 `docker-mcp`(docker-cli 하위 명령마다 툴 41개)·`terraform-mcp`(terraform-cli 하위 명령마다 툴 26개). 되돌릴 수 없는 명령(`rm`·prune류·`push`·`compose down --volumes`, `apply`·`destroy`·`state rm` 등)은 CLI 허용 목록을 따라 기본으로 막힘. CLI 고정 버전 docker-cli v0.1.0·terraform-cli v0.1.0. 상세는 `changelog/20261104.md`.
- 되돌릴 수 없는 툴이 CLI 허용 목록(`~/.config/hive-cli/allow.yaml`, go-platform-cli `pkg/guard`)을 따른다 — CLI에 명령이 있는 github `repo_delete`·`label_delete`·`variable_delete`, gitlab `project_delete`·`group_delete`·`label_delete`·`mr_delete`, git `repo_reset_hard`·`repo_clean_force`·`repo_push_force`·`repo_push_delete`가 항상 거부에서 CLI 호출로(기본은 CLI가 막음). github-mcp에 `release_list`·`release_view`·`release_create`·`release_upload`·`secret_list`·`api_get`. 새 `mariadb-mcp`(`query`). git-mcp가 git-cli에 옛 `--baseDir`를 넘겨 모든 툴이 실패하던 결함을 `--path`로. CLI 고정 버전 github-cli v0.5.3·gitlab-cli v0.10.0·git-cli v0.2.0·mariadb-cli v0.2.0·dooray-cli v0.5.2. 상세는 `changelog/20261104.md`.
- CLI 13개가 `go-platform-cli` 모노레포(`cli/<이름>`)로 옮겨져, 옛 `go-<x>-cli` 저장소를 가리키던 안내(`services/*/build.sh`·README, `skills/*/SKILL.md`, `docs/design.md`, `docs/features/*.md`, 코드 주석)를 새 위치로 바꿈. 동작 변경 없음 — 공개 Release 태그·자산 이름은 그대로. 상세는 `changelog/20261104.md`.
- `services/{gitlab,dooray,github,git}-mcp/build.sh`가 CLI를 공개 `hive-ao/hive-releases` Release에서 인증 없이 받는다(`GITLAB_PACKAGE_TOKEN` 제거, 고정 버전 gitlab-cli v0.9.1·dooray-cli v0.4.1·github-cli v0.5.1·git-cli v0.1.3). 상세는 `changelog/20261104.md`.
- `scripts/release/check-strings.sh`가 없는 파일을 통과시키던 문제(fail-open) 수정 — 파일이 없으면 오류로 실패한다. 상세는 `changelog/20261104.md`.
- 릴리스 자동화: main push 때 `release.yml`이 다음 버전 태그(feat→minor, 그 밖 patch)를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`PUBLIC_RELEASE_REPO`의 `mcp/vX.Y.Z`)를 올린다. 올리기 전 문자열 점검(`scripts/release/check-strings.sh`)·tools/list 대조(`scripts/release/tools-list-diff.sh`). `ci.yml`의 `release` 잡·태그 트리거 삭제. 상세는 `changelog/20261104.md`.

## 2026-11-03
- `gitlab-mcp` 새 파이프라인 실행 툴 `pipeline_create` 추가(97개 → 98개) — `inputs`(JSON 객체, 형 유지)·`variables`. 상세는 `changelog/20261103.md`.
- `gitlab-mcp`가 받는 gitlab-cli를 v0.9.0으로 올림(프로젝트 트리거·CI 변수·`pipeline create --input-json` 지원). MCP v0.10.0. 상세는 `changelog/20261103.md`.

## 2026-10-26
- `gitlab-mcp` 프로젝트 트리거·CI 변수 툴(`project_trigger_list`·`project_trigger_create`·`project_variable_list`·`project_variable_set`)과 삭제 거부 툴(`project_variable_delete`·`project_trigger_delete`) 추가(91개 → 97개). 상세는 `changelog/20261026.md`.

## 2026-10-24
- `gitlab-mcp` 파이프라인 스케줄 툴(`pipeline_schedule_list`·`_view`·`_create`·`_update`·`_run`), 프로젝트 CI/CD 설정 툴(`project_ci_view`·`project_ci_update`), 스케줄 삭제 거부 툴(`pipeline_schedule_delete`) 추가(83개 → 91개). 상세는 `changelog/20261024.md`.
- `gitlab-mcp` `pipeline_schedule_update`에 입력 `unset_variables`(→ `--unset-var`, 스케줄 변수 떼기) 추가. 감싸는 `gitlab-cli`에 `--unset-var`가 필요하다.
- `github-mcp` Actions 설정 툴 추가 — `variable_list`·`variable_get`·`variable_set`, `workflow_enable`·`workflow_disable`·`workflow_run`, `actions_permission_view`·`actions_permission_update`, 삭제 거부 스텁 `variable_delete`(45개 → 54개). 상세는 `changelog/20261024.md`.
- `gitlab-mcp`가 받는 gitlab-cli를 v0.7.0, `github-mcp`가 받는 github-cli를 v0.5.0으로 올림(스케줄·CI 설정·`--unset-var`, Actions 변수·워크플로·권한 명령 지원). MCP v0.9.0. 상세는 `changelog/20261024.md`.

## 2026-10-20
- `gitlab-mcp` `project_archive`·`project_unarchive` 툴 추가(81개 → 83개). 상세는 `changelog/20261020.md`.
- `github-mcp` `repo_archive` 툴 추가(아카이브만, 해제는 GitHub 웹에서 사람이 한다, 44개 → 45개). 상세는 `changelog/20261020.md`.
- `gitlab-mcp`가 받는 gitlab-cli를 v0.6.0, `github-mcp`가 받는 github-cli를 v0.4.0으로 올림(아카이브 명령 지원). 상세는 `changelog/20261020.md`.
- `gitlab-mcp`가 받는 gitlab-cli를 v0.6.1, `github-mcp`가 받는 github-cli를 v0.4.1로 올림(`project_view`·`repo_view` 결과에 `archived`). 상세는 `changelog/20261020.md`.

## 2026-10-18
- `aws-mcp` `profile` 설명을 aws-ro-cli 설정 프로필 기준으로 정정(`~/.aws`·표준 체인 안내 제거), `profile_list` 툴 추가(거부 스텁 포함 9개 → 10개). 상세는 `changelog/20261018.md`.
- `gitlab-mcp`·`github-mcp`의 CLI 고정 버전을 프로필 지원 릴리스(gitlab-cli v0.4.0, github-cli v0.3.0)로 갱신. 상세는 `changelog/20261018.md`.
- `github-mcp` 모든 툴에 선택 입력 `profile`(→ `github-cli --profile`, 프로필별 GitHub Enterprise 호스트), `profile_list` 툴 추가(삭제 거부 스텁 포함 43개 → 44개). 상세는 `changelog/20261018.md`.
- `slack-mcp` 모든 툴에 선택 입력 `profile`(→ `slack-cli --profile`), `profile_list` 툴 추가(삭제 거부 스텁 포함 12개 → 13개). 상세는 `changelog/20261018.md`.
- `ga4-mcp` 모든 툴에 선택 입력 `profile`(→ `ga4-cli --profile`), `profile_list` 툴 추가(6개 → 7개). 상세는 `changelog/20261018.md`.
- `grafana-mcp` 모든 툴에 선택 입력 `profile`(→ `grafana-cli --profile`), `profile_list` 툴 추가(28개 → 29개). 상세는 `changelog/20261018.md`.

## 2026-10-17
- `kafka-mcp` 모든 툴에 선택 입력 `profile`(→ `kafka-cli --profile`), `profile_list` 툴 추가(삭제 거부 스텁 포함 9개 → 10개). 상세는 `changelog/20261017.md`.

## 2026-10-14
- `dooray-mcp` 모든 툴에 선택 입력 `profile`(→ `dooray-cli --profile`), `profile_list` 툴 추가(삭제 거부 스텁 포함 59개 → 60개). 상세는 `changelog/20261014.md`.

## 2026-10-10
- `gitlab-mcp` 모든 툴에 선택 입력 `profile`(→ `gitlab-cli --profile`), `profile_list` 툴 추가(80개 → 81개). 상세는 `changelog/20261010.md`.
- `pkg/climcp`가 숫자 오류 코드(`"code": 401`)도 받아 문자열로 정규화한다. 상세는 `changelog/20261010.md`.

## 2026-10-09
- `sonarqube-mcp` 신설(툴 7개, 전부 읽기 전용, Server·Cloud 공용) — `sonar-cli` 래퍼. CI 모듈 목록·release job 서비스 목록에 추가(release 대상 13개). 상세는 `changelog/20261009.md`.
- CI에 태그(`v*`) 트리거와 `release` job 추가 — stdio MCP 12개를 darwin arm64/amd64 실행 파일로 GitHub Release에 올린다. 상세는 `changelog/20261009.md`.
- `youtube-mcp` 신설(조회 9개·쓰기 8개·삭제 거부 스텁 5개, 업로드 기본 private). 상세는 `changelog/20261009.md`.
- `quality-mcp` 신설(커버리지 툴 2개, 읽기 전용). 상세는 `changelog/20261009.md`.
- `aws-mcp` 신설(조회 8개 + 삭제 거부 스텁). 상세는 `changelog/20261009.md`.
- `cloudflare-mcp` 신설(조회 6개 + DNS 레코드 추가 1개 + 삭제 거부 스텁). 상세는 `changelog/20261009.md`.

- `ga4-mcp` 신설(툴 6개, 전부 읽기 전용) — `go-integrations-sdk/pkg/ga4` → `go-ga4-cli` → `services/ga4-mcp` 3계층으로 Google Analytics(GA4) 계정·속성·메타데이터·보고서·실시간 보고서·조합 호환성 조회를 노출했다. 상세는 `changelog/20261009.md`.

## 2026-10-08

- `dooray-mcp`에 `member_search` 추가(58개 → 59개 툴), `messenger_channel_list`에 `with_names` 입력, `messenger_dm`·`messenger_channel_members` 설명 보강 — 이름만 알 때 `member_search`로 organizationMemberId를 찾아 DM을 보낼 수 있게 한다. 동작에는 `go-dooray-cli`에 `member search`가 든 릴리스와 `DOORAY_CLI_VERSION` 갱신이 필요하다. 상세는 `changelog/20261008.md`.

## 2026-09-10

- `gitlab-mcp`에 `pipeline_job_play` 추가(79개 → 80개 툴, 이전에 미반영이던 `mr_merge` 포함 개수로 정정) — SDK(`pkg/gitlab.PlayJob`, 2026-08-09 추가)에는 있었는데 `gitlab-cli`가 옮기지 않아 방치돼 있던 걸 발견해 `gitlab-cli`(`pipeline job play`)와 이 서비스에 함께 배선했다. `pipeline_job_retry`/`pipeline_job_cancel`과 같은 등급(되돌릴 수 있는 쓰기)이라 별도 논의 없이 포함.

## 2026-09-08

- `dooray-mcp`에 드라이브(Drive) 툴 18개 추가(40개 → 58개) — `go-integrations-sdk`(`pkg/dooray/drive.go`) → `go-dooray-cli`(`drive`/`drive file`/`drive folder`/`drive shared-link`) → 이 저장소 순서로 구현. `drive_file_delete`(영구삭제)/`drive_shared_link_delete`는 대응 CLI 명령 자체가 없어도 `kafka-mcp`의 `topic_delete`와 같은 이유로 항상-거부 스텁을 등록했다.
- `pkg/climcp`에 바이너리 파일 전송용 헬퍼 2종 신설 — `RunWithNamedFile`(+`RegisterCLIToolWithNamedFile`, 파일명이 의미 있는 업로드용)과 `RunWithOutputFile`(+`RegisterCLIToolWithOutputFile`, CLI가 로컬 경로에 저장한 결과를 다시 읽어오는 다운로드용). 기존 `RunWithTempFile`(마크다운 전용, 고정 파일명)로는 두 방향 다 표현할 수 없어 새로 추가했다. 상세 내용은 `changelog/20260908.md` 참고.
- SDK가 아직 실 토큰으로 검증되지 않아(`go-integrations-sdk/docs/tasks/20260908-dooray-drive-sdk.md`의 "오픈 이슈") 이 저장소도 동일하게 미검증 상태.

## 2026-08-23

- gitlab-mcp에 `mr_merge` 추가(78개 → 79개 툴) — 2026-07-13에 "되돌릴 수 없다"는 이유로 의도적으로 제외했던 결정을 사용자 승인으로 재검토해 포함으로 전환. 병합은 커밋을 추가할 뿐이라 revert로 되돌릴 수 있어 `mr_close`와 같은 보통의 쓰기 등급으로 뒀고, Description에는 "병합 준비 판단은 리뷰어 몫"이라는 근거로 명시적 요청 시에만 호출하도록 남겼다. `go-gitlab-cli`는 `mr merge`가 v0.1.0부터 완성돼 있어 변경 없음
- `kafka-mcp` 신설(툴 9개) — `go-integrations-sdk/pkg/kafka`(franz-go/kadm 기반 조회 전용 클라이언트, 신규 저장소) → `go-kafka-cli`(신규 저장소) → `services/kafka-mcp` 3계층으로 Kafka 클러스터·토픽·컨슈머 그룹 조회와 그룹 미가입 메시지 조회(`message_peek`)를 노출했다. `topic_delete`는 CLI에 대응 명령이 없어도 항상-거부 스텁으로 등록했다. 상세 내용은 `changelog/20260823.md` 참고
- `slack-mcp` 신설(툴 12개) — `go-integrations-sdk/pkg/slack`(slack-go 기반, 신규 저장소) → `go-slack-cli`(신규 저장소) → `services/slack-mcp` 3계층으로 Slack 채널·스레드·사용자 조회와 메시지 송신(전송·답글·수정·DM)을 노출했다. 다른 다섯과 달리 쓰기가 존재 이유인 서비스다. `message_delete`만 항상-거부 스텁. 상세 내용은 `changelog/20260823.md` 참고
- `grafana-mcp` 확장(10개 → 28개 툴) — `pkg/grafana` → `go-grafana-cli` → `services/grafana-mcp` 3계층에 Prometheus 메트릭, Alerting 규칙/컨택트 포인트/라우팅/발화 알림, Annotations, Tempo 트레이스 조회 18개를 추가했다. `/api/ds/query` 범용 실행기는 쓰지 않는다(MySQL 데이터소스가 붙어 있어 임의 SQL 실행 경로가 생긴다). Incidents/OnCall/Sift/Pyroscope는 플러그인·데이터소스 미설치로 제외. 상세 내용은 `changelog/20260823.md` 참고
- kafka/slack/grafana SDK 태그 발행(`pkg/kafka/v0.1.0`, `pkg/slack/v0.1.0`, `pkg/grafana/v0.3.0`) + 각 CLI `go.mod`를 실제 태그로 전환해 로컬 `go.work` 오버레이 의존을 없앴다. 이어서 slack-mcp(쓰기 포함)·grafana-mcp를 실 자격증명으로 실제 인스턴스 대상 검증 완료. 상세 내용은 `changelog/20260823.md` 참고
- `slack-poll-mcp` 신설 — Slack 채널 메시지를 폴링으로 수집해 `list_events`/`wait_for_event`로 노출하는 daemon형 서비스. `github-poll-mcp` 등과 동일한 폴링 패턴을 재사용했고, 실 봇 토큰으로 실제 채널 대상 검증까지 완료했다. 상세 내용은 `changelog/20260823.md` 참고

## 2026-08-09

- `github-mcp`의 `GITHUB_CLI_VERSION` 고정값을 v0.1.0 → v0.2.0으로 갱신 — 이미 구현된 `run_rerun`/`run_cancel`/`run_job_rerun`/`run_job_log` 툴이 요구하는 CLI 버전과 어긋나 있던 것을 수정(신규 환경에서 `build.sh`로 받는 바이너리엔 해당 서브커맨드가 없어 호출이 깨지는 상태였음)
- poll/webhook 5개 서비스의 `go-integrations-sdk` 의존 버전을 최신으로 갱신 — `gitlab-poll-mcp`/`gitlab-webhook-mcp`(`pkg/gitlab` v0.9.0→v0.11.1), `github-poll-mcp`(`pkg/github` v0.6.0→v0.7.0), `dooray-poll-mcp`/`dooray-webhook-mcp`(`pkg/dooray` v0.3.0→v0.6.0)

## 2026-07-26

- gitlab-mcp에 32개 tool 추가(46개 → 78개) — 마일스톤/전역 검색/시간 추적/커밋(목록·비교·댓글·상태)/변경 이력/저장소 트리/Releases를 SDK(`pkg/gitlab v0.11.0`) → CLI(`gitlab-cli v0.3.0`) → MCP 순서로 노출. `mr_create`/`mr_update`가 담당자·리뷰어 다중 지정을 지원하도록 변경
- dooray-mcp 업무 도구 확장 — 담당자·참조자·만기일·우선순위·태그·단계 지정, 전체 목록 필터, 프로젝트 멤버/단계 탐색, 하위 업무 조회를 SDK → CLI 이후 MCP에 노출. 첨부파일·템플릿·프로젝트 이동·상하위 관계 변경은 제외
- CLI 어댑터형 MCP 서버 5종에 Agent Skill 추가 — tool 선택, 대표 워크플로우, 안전 경계를 MCP 호출 관점으로 문서화
- `mariadb-poll-mcp` 서비스 제거 — 워크스페이스·빌드·로컬 실행·CI와 현행 설계에서 함께 제외

## 2026-07-22

- gitlab-mcp/github-mcp에 파이프라인/워크플로우 job 재시도·취소·로그 툴 신설(`pipeline_retry`/`pipeline_cancel`/`pipeline_job_retry`/`pipeline_job_cancel`/`pipeline_job_trace`, `run_rerun`/`run_cancel`/`run_job_rerun`/`run_job_log`) — SDK(`pkg/gitlab v0.10.0`, `pkg/github v0.7.0`) → CLI(`gitlab-cli v0.2.0`, `github-cli v0.2.0`) 순서로 채워진 기능을 마지막 단계로 노출
- CLI의 파괴적 재구성(`pipeline job`/`run job` 서브그룹화)으로 깨졌던 기존 `pipeline_jobs`/`pipeline_job`/`run_jobs`/`run_job` 4개 툴의 CLI 호출 인자를 새 서브커맨드로 수정 (리그레션 수정)

## 2026-07-19

- dooray-mcp의 tool 개수 테스트(`wantCount=28`)가 실제 등록 개수(34)와 어긋나 있던 것을 수정 — `make test` 실패 원인
- `github-poll-mcp`/`gitlab-poll-mcp`/`dooray-poll-mcp` 신설 — 웹훅을 받을 수 없는 환경을 위한 폴링 대안, `pkg/eventmcp` 재사용. 선행 작업으로 `go-integrations-sdk`에 폴링용 since 필터(`pkg/gitlab v0.9.0`, `pkg/github v0.6.0`) 추가
- `grafana-mcp` 신설 — `grafana-cli`를 다른 4개 서비스와 동일 패턴(`pkg/climcp` 서브프로세스 어댑터)으로 감쌈. 내부 SDK가 조회 전용이라 노출 툴 10개가 전부 읽기이고 삭제 스텁이 없음
- 위 3개 서비스에 단위 테스트 추가 — `internal/config`/`internal/poll`을 `httptest.Server` 기반으로 검증(조회·페이지네이션·커서 tie-break)

## 2026-07-16

- dooray-mcp에 태그 조회/생성/관리 툴 5개 추가 (`tag_list`/`tag_get`/`tag_create`/`tag_group_update`, `post_tag_set`) — 최초 화이트리스트에서 빠져 있던 공백을 사용자 지적으로 메움
- dooray-mcp에 `workflow_list` 툴 추가 — SDK(`pkg/dooray v0.3.0`)/CLI(`go-dooray-cli v0.2.0`)/MCP 3개 저장소를 순서대로 구현·발행까지 완료, 총 34개 툴. `post_workflow`가 필요로 하는 workflow_id 조회 경로가 없던 공백을 메움
- 발견: `dooray-mcp`가 PATH 우선순위상 여전히 구버전 `/usr/local/bin/dooray-cli`를 찾을 수 있음 — 삭제엔 `sudo` 필요해 사용자 확인 대기 중

## 2026-07-13

- gitlab-mcp에 파이프라인/MR 승인·재오픈 툴 6개 추가 (`mr_reopen`, `mr_approve`, `pipeline_list/view/jobs/job`) — go-gitlab-cli의 신규 SDK v0.7.0 반영 명령 미러링, 총 41개 툴
- `mr_merge`는 사용자와 논의 후 제외 — GitLab에 병합 취소 API가 없어 `--agent` 모드가 확인 없이 실행하는 유일한 되돌리기 어려운 쓰기 명령이라는 이유(`docs/mcp-design.md` 참고)
- git-mcp 신규 서비스 추가 (13개 툴: 읽기 5개, 안전한 쓰기 4개, 항상-거부 4개) — go-git-cli를 gitlab-mcp/dooray-mcp와 동일 패턴으로 감쌈. 선행 작업으로 go-git-cli에 `--agent --json` 모드 추가
- github-mcp가 GitLab Package Registry에서 github-cli 바이너리를 다운로드 설치하는 옵션 추가 — go-github-cli 소스 체크아웃 없이 `GITLAB_PACKAGE_TOKEN`만으로 설치 가능
- go-github-cli에 `repo.secrets`(Actions Secrets 선언적 적용) 추가되며 `github-mcp`의 `repo_create`/`repo_update`도 코드 변경 없이 자동 반영(서브프로세스 위임 구조) — `docs/mcp-design.md`에 근거 기록. `gitlab-mcp`는 `project_create`/`update` 자체를 노출하지 않아 go-gitlab-cli의 대응 기능(`project.variables`)은 아직 MCP 경로가 없음
- `git-mcp`/`gitlab-mcp`/`dooray-mcp`도 github-mcp와 동일하게 GitLab Package Registry에서 CLI 바이너리(`git-cli`/`gitlab-cli`/`dooray-cli`)를 다운로드 설치하는 옵션 추가 — 대응 CLI 저장소(`go-git-cli`/`go-gitlab-cli`/`go-dooray-cli`)에도 태그 push 시 발행하는 `publish` CI 스테이지를 먼저 추가

## 2026-07-12

- gitlab-mcp에 issue/label 툴 14개 추가 (`issue_*` 9개, `label_*` 4개 + `label_delete` 항상-거부) — go-gitlab-cli의 신규 label/issue 명령 반영, 총 35개 툴
- gitlab-webhook-mcp가 웹훅 페이로드 파싱을 `xanzy/go-gitlab` 직접 호출에서 `go-integrations-sdk/pkg/gitlab.ParseHook`(신규 `v0.5.0`) 경유로 전환 — 보안 경계 목적, 검증은 여전히 이 서비스가 직접 함


