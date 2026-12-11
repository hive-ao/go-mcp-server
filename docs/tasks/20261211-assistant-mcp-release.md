# 비서 앱 MCP 7개 배포 — 공개 Release + brew·deb·rpm·tar.gz

원문 할일 #6a238e83 · 주제 #ffdc6ed0 「하이브 비서 앱용 MCP·CLI 개발과 배포」 · 짝 CLI 배포는 go-platform-cli #f3ea4988.

## 요구 원문 (사람, 12-10)

- 스레드: 「한꺼번에 만들어라 무엇을 만들지 먼저 허락을 받아라.」 → 결정 bb52f444 「한다」(6개 서비스를 SDK·CLI·MCP·카탈로그·배포까지 한꺼번에).
- 「brew 와 같은 저장소 패키지도 제공한다. 하이브 베타 … 다양한 저장소 패키지 공간 … 참고해서」 — 하이브 본체와 같은 길(brew 탭 `hive-ao/homebrew-tap`·deb·rpm·tar.gz).
- 12-10 16:40 결정: 날씨 CLI·MCP를 Open-Meteo로 키 없이 → 대상 7개(google·m365·apple·notion·telegram·brave·weather).

## 사전 결정

- bb52f444 「한다」 — 배포(버전 올리기·태그·릴리스)까지. 이 허락으로 **계획자가** 아래 「릴리스」를 실행한다(작업자 할일의 작업 항목이 아니다).
- 599191cf·fce7cf97 — 이 저장소의 지난 길: 브랜치 push → PR → main ff → `release.yml`이 v* 태그.

## 지금 (12-11 실측)

- 배포 자리: 하이브 카탈로그(`hive-node-packages/mcp/<이름>.json`)는 MCP를 `hive-ao/go-mcp-server` 공개 Release에서 `tag_prefix: v`·자산 `<svc>-{os}-{arch}`로, CLI를 `hive-ao/go-platform-cli`의 `cli/<이름>/` Release로 받는다. MCP 코드에 CLI 고정 버전은 없다(`climcp.ResolveBinary`가 PATH·`<SVC>_MCP_CLI_BIN`에서 찾는다). `hive-releases`는 더 쓰지 않는다(5d2aad4).
- `release.yml`은 main push 때 저장소 하나의 v* 태그(마지막 v0.15.2, feat가 있어 다음은 v0.16.0)로 `SERVICES` 전부를 4개 대상 빌드해 올린다. 패키징 단계는 없다.
- 7개 MCP 코드는 주제 브랜치 `hive/topic/ffdc6ed0`(origin/main 8ca1eb3 위 16커밋, 작성자 전부 syakuis)에 있다. 그 위 `8604926`(ref `refs/hive/b1c82bb4-b484-47ee-b656-2af374fbe5e1/todo-6a238e83`, 아직 주제 브랜치에 없음)이 `SERVICES`에 google·telegram을 더하고 apple-mcp를 `DARWIN_ONLY_SERVICES`(darwin만)로 뺐다. brave·notion·weather·m365는 이미 `SERVICES`에 있다.
- 메인 체크아웃은 공개 전 옛 이력 `feat/config-standard`에 있다 — 릴리스는 메인 체크아웃이 아니라 주제 브랜치에서 낸다. 하이브 #9b40d440(주제 브랜치 올리기)을 기다리지 않는다.
- 하이브는 이 저장소의 통합 브랜치를 `main`으로 본다 — `pickIntegrationBranch`가 체크아웃 브랜치가 게시된 `develop`일 때만 그것을, 아니면 origin/HEAD(`main`)를 고른다(hive `internal/daemon/todo_branch.go:72`). 메인 체크아웃이 `feat/config-standard`라 main으로 가는 병합은 off-branch 대기에 걸린다(논의 세션 50534683, 추정).
- 주제 브랜치 첫 커밋이 12-10 12:30:45(a21862e)라 **12-11 12:30쯤** 올리기 틱의 24시간 폴백(`topicLiftAfter`, hive `topic_branch_lift.go:25`)이 이 저장소의 주제 병합 후보(대상 `main`)를 연다. 열린 자식이 있어도 연다. 그 대기 알림은 받는 세션이 없다(go-platform-cli 후보 #e94cf0b8 실측, 하이브 결함 초안 #bbb373fd).
- 패키징 장치는 go-platform-cli `develop`(f76c258·d01b9b0)에만 있다(이 저장소 옆 클론 `../go-platform-cli`): `scripts/release/package.sh`·`tap-sync.sh`·`lib.sh`·`packaging/homebrew/formula.rb.tmpl`·`packaging/nfpm/nfpm.yaml.tmpl`, 결정은 그 저장소 `docs/tasks/20261210-release-packaging.md` 「결정」.
- MCP 실행 파일에는 `--help`가 없다. 인자 없이 띄우면 stdio로 기다린다. `<svc> config schema`는 설정 없이 스키마를 찍고 끝난다(`pkg/climcp/config.go`).

## P1 MCP 패키징 (할일 #5d83d49d — 작업자)

### 결정 (계획자 판단, 사람이 뒤집으면 바꾼다)

1. **패키지는 7개 MCP만 만든다** — `release.yml`에 목록 `PACKAGE_SERVICES`(google-mcp m365-mcp apple-mcp notion-mcp telegram-mcp brave-mcp weather-mcp)를 두고 그 서비스에만 패키징을 돌린다. 나머지 21개는 지금처럼 실행 파일만 올린다. 이유: 요구 범위가 이 7개이고, 28개 전부 패키징하면 한 Release가 수백 자산·수 GB가 된다. 더하려면 목록에 한 줄을 넣는다.
2. **자산 이름은 go-platform-cli 결정 2를 따른다.** `<ver>`는 저장소 태그에서 `v`를 뗀 것(7개가 같은 버전).
   - 실행 파일 `<svc>-<os>-<arch>`는 그대로 둔다(하이브 카탈로그가 이 이름으로 받는다).
   - `<svc>-v<ver>-<os>-<arch>.tar.gz`(안에 `<svc>`와 `LICENSE`), linux 대상만 `<svc>_<ver>_<amd64|arm64>.deb`·`<svc>-<ver>-1.<x86_64|aarch64>.rpm`(nfpm, `/usr/bin/<svc>`, 의존성 없음), `<svc>.rb`, `SHA256SUMS`(이 Release의 패키지 서비스 줄 — 파일 하나에 모은다).
3. **대상은 `DARWIN_ONLY_SERVICES`를 따른다** — apple-mcp는 darwin 2개만: deb·rpm 없음, formula에 `on_linux` 없이 `depends_on :macos`.
4. **formula 이름 = 바이너리 이름**(`brew install hive-ao/tap/weather-mcp`). formula는 짝 CLI formula를 `depends_on "hive-ao/tap/<이름>-cli"`로 건다(`weather-mcp` → `weather-cli`, `m365-mcp` → `m365-cli`). MCP는 CLI 없이는 툴을 못 부르기 때문이다. `test do`는 `<svc> config schema`를 돌린다(`--help`가 없다).
5. **탭 push는 Actions가 하지 않는다**(go-platform-cli 결정 4와 같다) — 로컬 `scripts/release/tap-sync.sh [--tap <클론>] <svc…>`가 최신 정식 v* Release의 `<svc>.rb`를 받아 탭 클론(기본 `../homebrew-tap`)의 `Formula/<svc>.rb`에 쓰고 서비스마다 커밋한다. push는 하지 않는다.
6. **nfpm은 go-platform-cli와 같은 `v2.46.3`으로 고정**하고, 변수 하나에 둔다. 로컬은 `make nfpm-install`.
7. **순서: 빌드 → `check-strings.sh`(실행 파일) → 패키징 → Release 업로드.** 패키지 안 실행 파일은 점검한 것과 같은 바이트다. 패키지는 Actions에서만 만든다(`-trimpath` 빌드).
8. go-platform-cli 스크립트는 **본떠 이 저장소에 맞게 새로 쓴다** — 저장소 사이 공용화는 이번 범위가 아니다. formula·nfpm 설명 한 줄은 `services/<svc>/README.md` 첫 문단 등 작업자가 정한다(go-platform-cli 「formula 설명 출처」 참고).

### 작업

1. `8604926`의 release.yml 변경(+7 −3)을 `git show 8604926`으로 보고 옮겨 싣는다(부모가 주제 브랜치 끝 5c485e2라 그대로 맞는다).
2. `scripts/release/package.sh <svc> <버전> <dist>`(새 파일), 필요하면 `scripts/release/lib.sh`(새 파일) — 결정 2·3·4. `RELEASE_BASE_URL`로 formula 주소 바탕을 바꿀 수 있게 한다(로컬 `file://` 시험용).
3. `packaging/homebrew/formula.rb.tmpl`·`packaging/nfpm/nfpm.yaml.tmpl`(새 파일).
4. `scripts/release/tap-sync.sh`(새 파일) — 결정 5.
5. `.github/workflows/release.yml` — `PACKAGE_SERVICES`, nfpm 설치 단계, 패키징 단계(결정 7 순서), 머리 주석에 패키지 한 줄.
6. `Makefile` — `nfpm-install` 대상.
7. `scripts/release/package_test.sh`·`tap-sync_test.sh`(새 파일) — 아래 완료 기준의 경우.
8. 루트 `README.md` 설치 단락(brew·deb·rpm·tar.gz, `<svc>` 꼴), `CHANGELOG.md`·`changelog/`.

### 완료 기준

- weather-mcp를 시험 버전 `0.0.0-test`로 빌드해 `package.sh`에 넣으면 dist에 실행 파일 4·tar.gz 4·deb 2·rpm 2·`weather-mcp.rb`·`SHA256SUMS`가 생기고 `shasum -a 256 -c SHA256SUMS`가 통과한다. bsdtar로 연 deb·rpm에 `usr/bin/weather-mcp`가 있다.
- apple-mcp는 실행 파일·tar.gz가 darwin 2개만 생기고 deb·rpm이 없으며 formula에 `on_linux`가 없고 `depends_on :macos`가 있다.
- 로컬 탭(`brew tap-new --no-git <이름>/local`)에 `file://` 주소의 `weather-mcp.rb`를 넣고 `brew install --ignore-dependencies <이름>/local/weather-mcp` → `brew test` → `brew uninstall` → `brew untap`이 이 맥에서 오류 없이 돈다(짝 CLI formula는 아직 탭에 없어 의존성은 건너뛴다).
- `package_test.sh`·`tap-sync_test.sh`가 통과하고, `actionlint`가 `release.yml`에 오류 없이, `make build test`가 통과한다.
- 커밋 `ci: …`/`feat: …`까지. main push·태그는 하지 않는다.

## 릴리스 (계획자 — bb52f444)

P1이 끝나면 계획자가 한다. go-platform-cli #f3ea4988(7개 CLI Release·탭 formula)은 기다리지 않는다(12-11 계획자 판단) — MCP Release에는 CLI 고정 버전이 없고, formula의 짝 CLI 의존은 탭에 넣을 때(P2)만 걸린다. P2는 #f3ea4988 뒤.

- 이 저장소의 `ci` 워크플로우는 꺼져 있다(`disabled_manually`) — PR 검사가 돌지 않는다. main에 올리기 전에 끝 커밋을 `git archive`로 풀어 `make build test`를 직접 돌린다. `release.yml`은 테스트를 돌리지 않고, 태그는 빌드·문자열 점검·패키징이 모두 성공한 뒤에 단다.

1. 주제 브랜치(P1 병합 뒤 끝)를 공개 점검한다: `git log --format=%ae origin/main..<끝>`이 전부 `syaku@naver.com`, diff에 회사 이름·계정·로컬 경로 0건.
2. 그 끝을 origin에 브랜치로 push → PR(→ main) → **같은 커밋 그대로** origin main으로 ff push(`git push origin <끝>:refs/heads/main` — GitHub의 Rebase and merge·Squash는 해시를 새로 만들어 4번의 로컬 병합과 갈라진다). push 때 `release.yml`이 v0.16.0 태그·Release를 만든다. 주제 병합 후보 자리에 `mr-ref`를 남겨도 듣지 않는다 — 후보 자리는 「완료」 상태 할일이고 MR 감시기는 진행 중 할일만 본다(논의 세션 50534683, hive `todo_mr_watch.go:97`, 하이브 결함 초안 #bbb373fd). 후보는 4번으로 닫힌다.
3. Release가 끝나면 #6a238e83(P2)을 `todo`로 올린다.
4. 메인 체크아웃을 `main`(= origin/main)으로 옮기고 이 문서 커밋들(09f89b8·7fe1343·f100aeb와 그 뒤 문서 커밋)을 그 위에 **커밋 하나로 모아** 옮긴다(`git cherry-pick -n` 여러 개 → 커밋 한 번) — 앞 판 본문에 로컬 경로가 있어 낱개로 옮기면 공개 이력에 남는다. 이유: 하이브 통합 브랜치는 `main`인데 메인 체크아웃이 `feat/config-standard`라 main으로 가는 작업자 병합이 off-branch 대기에 걸린다. 🔴 **2번의 main ff보다 먼저 옮기지 않는다** — 열린 주제 병합 후보가 대기에서 풀려 PR 없이 로컬 병합과 흐름 내보내기(push)가 돌 수 있다. 옮긴 뒤 후보가 닫혔는지 본다(올리기 틱은 로컬 `main..주제 브랜치`로 세므로 origin main만 올라가서는 후보가 닫히지 않는다). 릴리스 전에 옮기면 P1이 읽는 이 문서 경로도 사라진다.
5. 옮긴 main에서 계획자가 루트 `README.md`를 현행화해 커밋한다(논의 세션 50534683의 P1 대조): 「패키지로 받기」의 deb·rpm·체크섬을 `gh release download` 대신 토큰 없는 `curl -fsSL https://github.com/hive-ao/go-mcp-server/releases/download/v<ver>/<자산>`으로 안내하고(본뜬 go-platform-cli README와 같게) tar.gz 받는 줄을 더한다. 표의 「push는 사람이 한다」 같은 만드는 쪽 사정은 공개 README에서 빼고, `release.yml` 머리 주석 7~8행의 같은 말도 고친다(「Actions는 탭에 push하지 않고 `tap-sync.sh`가 탭 클론에 커밋한다」는 사실만 남긴다). 문서·`.github/`만 바뀌므로 `release.yml`이 릴리스하지 않는다 — 4번의 문서 커밋과 함께 2번과 같은 길로 올린다: 작업 브랜치 push → PR(→ main) → 같은 커밋 그대로 origin main ff push(그때 다시 사람 승인). PR 없이 main에 직접 올리지 않는다(사전 결정 599191cf·fce7cf97, 이 저장소엔 develop이 없다). 올리기 전 1번과 같은 공개 점검(diff에 로컬 경로 0건)을 건다 — origin/main에 이미 있는 로컬 경로 든 문서 17개는 이번 범위 밖이다. v0.16.0 전에 고치지 않는 이유: README는 릴리스 자산에 들어가지 않고, 끝 커밋을 바꾸면 사람에게 올라간 42c162a push 승인이 낡는다.

## P2 릴리스 확인·탭 (할일 #6a238e83 — 작업자)

### 완료 기준

- v0.16.0 Release에 7개 MCP 실행 파일(apple은 darwin 2개, 나머지 4개)과 P1 패키지가 있고 토큰 없이 `curl -fL`로 받아진다.
- 받은 자산 둘(linux amd64 deb 속 실행 파일, darwin arm64 실행 파일)을 strings로 훑어 회사 이름·회사 계정·`/Users/`·`/Volumes/` 0건.
- `tap-sync.sh`로 7개 formula를 탭 클론(이 저장소 옆 `../homebrew-tap` — `tap-sync.sh` 기본값, 없으면 클론)에 커밋하고 탭에 push한다. `brew install hive-ao/tap/weather-mcp`가 이 맥에서 깔리고(짝 `weather-cli`도 따라온다) `brew test`가 돈다.
- 스크래치 하이브 데몬(실사용 `~/.hive` 아님)에서 카탈로그의 weather를 설치하고 설정 칸을 모두 비운 채 저장한 뒤 연결 확인(verify)까지 키 없이 끝까지 간다. 막히면 하이브 쪽 결함으로 적고 하이브 계획자에게 넘긴다.

## P3 Linux 실기기 deb·rpm 설치 확인 (실행기 작업자)

결정 09159f2f(12-11, 사람 「한다」): Linux 실행기에서 v0.16.0 weather-mcp deb·rpm을 설치하고 `--help`·`config verify`까지 확인한다.

### 지금 (12-11 실측)

- 받을 기계: 실행기 「윈도우 Tailscale」(b1c82bb4, WSL Ubuntu 26.04 LTS, linux/amd64, 이 저장소 체크아웃 `/home/syaku/.hive/projects/go-mcp-server`). `dpkg`·`sudo`는 있고 `rpm`·`rpm2cpio`·`weather-cli`·`weather-mcp`는 없다. 비밀번호 없는 sudo인지는 못 쟀다(세션의 `executor exec` 허용 목록이 sudo를 막는다).
- 자산: v0.16.0의 `weather-mcp_0.16.0_amd64.deb`·`weather-mcp-0.16.0-1.x86_64.rpm`, 짝 CLI는 go-platform-cli `cli/weather/v0.1.0`의 `weather-cli_0.1.0_amd64.deb`·`weather-cli-0.1.0-1.x86_64.rpm`. 토큰 없이 `curl -fsSL https://github.com/<저장소>/releases/download/<태그>/<자산>`으로 받고 각 Release의 `SHA256SUMS`로 대조한다.
- deb·rpm에는 의존성이 없다(P1 결정) — weather-mcp만 깔면 `config verify`가 부를 weather-cli가 없다. 그래서 짝 CLI 꾸러미를 함께 깐다.
- `--help`는 없다(위 「지금」 끝 줄). 이 맥 brew 0.16.0 실측: `weather-mcp --help </dev/null`은 출력 없이 exit 0(stdio 서버가 떠 EOF에 끝남), `weather-mcp config verify`는 `{"ok":true,"message":"연결됨"}` exit 0. 그래서 사람이 말한 「`--help`」 자리는 기동 확인으로 본다: `config schema`가 스키마를 찍고, stdio로 `initialize`·`tools/list`를 보내면 도구 목록이 온다.

### 완료 기준

- deb: 실행기에서 `dpkg`로 weather-cli·weather-mcp deb를 설치하고(시스템 설치든 `--root` 대체 루트든), 깔린 weather-mcp가 `config schema`를 찍고, stdio `tools/list`에 weather 도구가 오고, 설정 없이 `config verify`가 「연결됨」 exit 0.
- rpm: `rpm` 도구로 두 rpm을 설치하고(deb가 깐 `/usr/bin`과 겹치지 않게 대체 루트 허용) 같은 셋이 통과한다. `rpm` 도구는 apt `rpm` 꾸러미로 깔아도 된다 — 결정 09159f2f의 허락 범위다.
- weather-cli 없이 weather-mcp만 둔 상태의 `config verify` 출력·exit를 그대로 메모에 남긴다(판정 아님 — 의존성 없는 꾸러미를 처음 깐 사람이 보는 메시지).
- sudo가 비밀번호를 물으면 그 명령을 그 실행기에서 도는 `hive-terminal` 블록으로 사람에게 넘기고, 사람이 친 뒤 이어서 잰다.
- 깐 꾸러미는 지우지 않고 남긴다 — 깐 것 목록을 메모에 적는다.
- 코드 변경이 없어 커밋하지 않는다. 명령·출력 요지·exit를 done 메모에 적는다. 결함이 보이면 고치지 않고 재현 출력을 메모에 적는다 — 계획자가 후속 할일을 쓴다.

### 범위 밖

Intel 맥 실행, linux arm64, rpm 계열 배포판(Fedora 등) 실기기, 다른 5개 MCP의 deb·rpm.

## 진행 상태

- [x] P1 MCP 패키징 #5d83d49d — 주제 브랜치 78942fc(8604926 옮김)·42c162a
- [x] 릴리스(계획자) — 12-11 06:2x: 1번 공개 점검 통과(18커밋 작성자·커미터 syaku@naver.com, diff 144파일 회사 값·로컬 경로 0건), 42c162a `make build test` 36모듈 통과, `feat/assistant-mcp-release` push·PR #44(https://github.com/hive-ao/go-mcp-server/pull/44). main ff는 사람 승인(결정 dc3f7b51 「이번만 허용」) 뒤 12-11 08:0x에 push(8ca1eb3→42c162a, PR #44는 GitHub가 닫음). release run 48669196329 성공 — v0.16.0(https://github.com/hive-ao/go-mcp-server/releases/tag/v0.16.0)에 7개의 tar.gz·`.rb`, apple 뺀 6개의 deb·rpm, `SHA256SUMS`. 3번 #6a238e83 `todo`로 올림. 4번 메인 체크아웃 `main`(42c162a)으로 옮김·이 문서를 커밋 하나로 옮겨 실음. 5번 README·`release.yml` 머리 주석 현행화 — 72ae837로 origin main에 들어감(결정 fcc415df).
- [x] P2 릴리스 확인·탭 — #6a238e83이 1·2번(자산 84개 토큰 없이 받기·SHA256SUMS·strings 0건)을 통과하고 짝 CLI Release가 없어 중단, 나머지를 #5533a2dd가 끝냄(12-11). go-platform-cli #f3ea4988이 CLI 7개 Release(`cli/<이름>/v0.1.0`)·탭 CLI formula를 낸 뒤: 탭 hive-ao/homebrew-tap에 MCP formula 7개 push(1b7fc48..7a951a6) · 이 맥에서 `brew install hive-ao/tap/weather-mcp`(0.16.0, 짝 weather-cli 0.1.0)·`brew test` exit 0 · 카탈로그 hive-ao/hive-node-packages main에 7개 명세 push(efefc43..27ab778, 결정 b24bdcbc 근거로 사람 「한다」) · 스크래치 하이브 데몬에서 카탈로그 weather 설치 → 빈 칸 configure → verify 「연결됨」, 키 입력 0.
- [ ] P3 Linux 실기기 deb·rpm 설치 확인 — 결정 09159f2f, 할일 #e69a4033(실행기 「윈도우 Tailscale」). 12-11 10:22 1차 중단: 그 기계 sudo가 비밀번호를 물어(`sudo -n` 거절) 설치를 못 했다. 한 것 — amd64 deb·rpm 4개 SHA256 일치 · weather-cli 없는 `config verify` = `{"error":{"code":"error","message":"원본 CLI 실행 파일을 알 수 없습니다"}}` exit 1 · `dpkg -x` 추출본(설치 아님)으로 `config schema` exit 0·`config verify` 「연결됨」 exit 0. stdio `tools/list`는 stdin EOF가 응답보다 먼저 닫혀 못 잡았다(재는 방법 문제). 다음: 사람이 그 기계 터미널에서 deb 설치·apt `rpm`·`rpm --root /opt/rpmroot` 설치를 친 뒤 #e69a4033을 `todo`로 되돌려 설치본에서 잰다.
  - 12-11 10:35 설치 경로: `executor exec`는 TTY·stdin을 넘기지 않아(`echo | … -- cat` 빈 출력) sudo 비밀번호를 받을 수 없다. 그래서 실행기에 스크래치 세션 25966dd4(`p3-sudo-install@윈도우 Tailscale`)를 띄웠다. 이 세션이 hive-terminal 두 줄(curl 4개, `sudo sh -c '<dpkg·apt rpm·rpm --root>'`)을 내면, 사람이 그 세션 터미널에서 비밀번호를 친다. 설치가 확인되면(`/usr/bin/weather-mcp`·`/opt/rpmroot/usr/bin/weather-mcp`) 스크래치 세션을 끝내고 #e69a4033을 `todo`로 되돌린다.
  - 관측(후속 후보): deb·rpm은 짝 CLI에 의존하지 않는데(brew formula는 `depends_on`한다) CLI가 없을 때 메시지(`pkg/climcp/yamlconfig.go:586`)가 무엇이 없는지·어떻게 까는지 말하지 않는다.
- 못 잰 것: Intel 맥 실행(범위 밖).
