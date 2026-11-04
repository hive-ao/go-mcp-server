# 공용 릴리스 워크플로 — check-strings·release.yml 14벌을 한 곳으로

## 왜

- 요구(사람, 2026-11-04 결정 답 「제안 허용」): "check-strings.sh·release.yml을 공용 재사용 워크플로(한 저장소)로 옮겨 CLI 14곳이 참조하게 한다"
- 같은 결함을 14개 복사본에서 세 번 따로 고쳤다(11-04): ① 값 노출(`head -3`)·키 놓침(`-m3`) ② 없는 파일 fail-open ③ garble 빌드 중 러너 종료(go-aws-cli). 회차마다 할일 14건·PR·머지·수동 release가 따라왔다.

## 지금 상태 (2026-11-04 확인)

- `scripts/release/check-strings.sh` 복사본: go-aws·cloudflare·dooray·ga4·git·github·gitlab·grafana·kafka·quality·slack·sonar·youtube-cli + go-mcp-server = 14곳. 모두 private 저장소(hive-ao).
- release.yml 공통 흐름: 버전 계산(마지막 `v*` 태그 이후 feat → minor, 아니면 patch) → 일반 빌드 + garble `-literals` 빌드(darwin·linux × arm64·amd64) → 문자열 점검 → 일반↔garble 출력 대조 → 태그 → 이 저장소 Release(일반) → `PUBLIC_RELEASE_REPO`(hive-ao/hive-releases)의 `<접두어>/vX.Y.Z` Release(garble).
- 저장소마다 다른 것:
  | 차이 | 값 |
  |---|---|
  | 바이너리·접두어 | `BIN`, `TAG_PREFIX` (예: aws-ro-cli / aws-cli) |
  | 대조 스크립트 | CLI는 `cli-json-diff.sh`(또는 `json-diff.sh`), go-mcp-server는 `tools-list-diff.sh` + 서비스 여러 개 |
  | 빌드 자원 | go-aws-cli만 대상별 매트릭스 + 스왑(1c6061ec3·0a01ea3d7) — 대상 하나의 garble도 러너를 죽였다 |
  | 릴리스 대상 경로 | CLI: `cmd/`·`internal/`·`go.mod`·`go.sum`·`go.work*`, go-mcp-server: docs·md·changelog·.github·scripts/release 밖 전부 |

## 결정 (계획자 판단)

- 공용 단위는 **재사용 워크플로(`on: workflow_call`)** 하나 + 그 안에 **점검 스크립트를 인라인**한다. 공용 저장소를 따로 checkout해 스크립트를 부르면 private 저장소 토큰이 하나 더 든다.
- 빌드는 **대상별 매트릭스를 기본**으로 한다(go-aws-cli에서 확인된 형태). 스왑 크기는 입력으로 받는다(기본 0 = 안 함).
- 저장소별 차이는 입력으로 받는다: `bin`, `tag_prefix`, `main_pkg`(기본 `./cmd/`), `release_paths`(ERE), `diff_mode`(`cli-json`|`mcp-tools`|`none`), `swap_gb`. 시크릿은 호출 쪽에서 `secrets: inherit`.
- 호출 쪽은 `uses: hive-ao/<공용 저장소>/.github/workflows/release.yml@<태그>`로 **태그를 고정**한다 — 공용을 고쳐도 소비 저장소가 태그를 올리기 전에는 바뀌지 않는다(버전 올리기는 사람 관문).
- 버전 계산의 기준 태그는 `git describe`가 아니라 **HEAD에서 닿는 `v*` 태그 중 semver 최대값**(`git tag --merged HEAD --list 'v[0-9]*' | sort -V | tail -1`)으로 한다. go-dooray-cli에서 v0.4.0이 main 밖 브랜치에만 있어 v0.3.1로 역행했고, 머지로 태그 둘이 조상이 되면 describe는 어느 쪽을 고를지 보장하지 않는다.
- 공용 저장소 자리는 **새 저장소 `hive-ao/go-release-workflows`**로 정한다(2026-11-04, 사람 답 「이걸 다 물어봐야 하냐」에 따라 계획자가 정함). go-mcp-server 안에 두면 워크플로 태그가 MCP 릴리스 태그(`v*`)와 섞여 자동 버전 계산을 흐린다. 저장소 생성은 사람 몫이다.
- 범위를 릴리스에서 **공용 Actions 전체**로 넓힌다(사람 답 「릴리스뿐 아니라 공용으로 쓰는 actions여야 하지 않냐」). 저장소 이름은 `hive-ao/go-workflows`로 바꾸고 `.github/workflows/ci.yml`(workflow_call)도 둔다 — CLI 12곳의 ci.yml이 같은 내용(md5 일치)이고 go-mcp-server·go-integrations-sdk·한 곳은 다르다(차이는 입력으로 받거나 전환 때 판단). 조각 1-B(go-kafka-cli)는 ci.yml·release.yml 둘 다 새 이름으로 부르게 고친 뒤 실행한다.

## 미정

- private 저장소의 재사용 워크플로를 다른 private 저장소가 부르려면 공용 저장소의 Actions 설정 「Access: Accessible from repositories in the organization」이 필요하다. hive-ao 요금제에서 이 설정이 열리는지는 확인 전 — 첫 조각에서 소비 저장소 하나로 확인한다. 안 되면 대안: 공용 저장소를 public으로(스크립트에 비밀 없음) 또는 각 저장소에 동기화 봇. github-cli·MCP에 이 설정 API가 없어 사람이 Settings → Actions → General → Access에서 바꾼다(1-A #4be4c7ce 완료 e1098b2 때 확인).

## 조각 (의존 순서)

- 1 결과(2026-11-04): go-workflows develop 1557ea8(ci.yml·release.yml). go-kafka-cli 브랜치 ci/shared-release-workflow d33280d에서 ci run 41778536439·release run 41783146947(plan·build 4종·publish) 성공, 브랜치라 태그·Release 안 생김(kafka 태그 v0.2.1 그대로). 조각 2는 go-workflows에 태그(v1.0.0, 사람 관문)를 단 뒤 `@v1.0.0`으로 부르게 등록한다 — go-kafka-cli도 @develop을 태그로 바꾸고 PR까지.
- 태그(2026-11-04): go-workflows `v1.0.0`(annotated, 1557ea8)을 origin에 올렸다(결정 #9264551e 사람 승인). 조각 2는 `@v1.0.0`으로 부른다.

1. 공용 저장소에 재사용 워크플로 작성 + 소비 저장소 하나(go-kafka-cli — 가장 작다)를 브랜치에서 전환해 workflow_dispatch로 끝까지(점검·대조, 게시 단계는 main 가드) 도는지 확인.
2. 나머지 CLI 12곳 + go-mcp-server를 전환 — 저장소마다 한 할일, 1이 끝난 뒤. 각 저장소의 `scripts/release/check-strings.sh`·`*-diff.sh`는 지우고(git rm) release.yml을 호출 한 덩어리로 바꾼다.
3. 묶음이 끝나면 이 문서 「✅ 결과」와 `docs/tasks/README.md`.

## 완료 기준

- 소비 저장소 14곳의 release.yml이 공용 워크플로를 태그로 부르고, 각자 `scripts/release/` 복사본이 없다.
- 전환한 저장소마다 브랜치 workflow_dispatch 실행이 build·점검·대조까지 성공한다.

## main 반영 (2026-11-04, 논의 세션 a73bf1a3 요청)

- go-mcp-server 문서 커밋 7개는 main 기준으로 `docs/shared-release-workflow`에 옮겨 push했다. PR·머지는 사람 결정 대기 중이다. ci/public-release의 25216ce는 같은 패치가 main(c22b354, #25)에 있다.
- PR #3(feat/build-github-release)은 지금 배포 방식(공개 hive-releases)과 겹쳐 닫는다. 댓글·닫기는 분류기 허용 결정 대기 중이다. build.sh가 hive-releases에서 받도록 바꾸는 일은 따로 남았다.
- 다른 저장소 할일: go-git-cli #02232c8b · go-gitlab-cli #21e176e2 · go-quality-cli #25088c99 · go-kafka-cli #b64015d9 · go-dooray-cli #48b6efb6 (구독 중). 다 끝나면 a73bf1a3에 ahead_by를 보고한다.
- 15:30 결과: go-git-cli PR #4, go-gitlab-cli PR #13, go-kafka-cli PR #7이 만들어졌고 셋 다 머지 결정 대기다. 세 저장소 모두 main push가 release.yml을 돌려 patch 태그와 공개 발행이 뒤따른다. kafka는 먼저 @develop을 @v1.0.0으로 고정한다(#ba9b8da0).
- 15:40: go-mcp-server PR #27을 squash 머지했다(5d92ea6). main 내용이 docs 브랜치와 같다. 그 뒤 커밋(239c356 등)은 다음 PR에 함께 싣는다. build.sh 할일은 #21ae627b로 넘겼다.
- 15:45: go-gitlab-cli #13(fa76409)·go-kafka-cli #7(8243068)·go-quality-cli #4(a0aaa30)을 merge 커밋으로 머지했다. 세 저장소 모두 release run 성공(gitlab 41786679080·kafka 41786684777·quality 41786688403). go-dooray-cli #6 머지 6d54ec5, ahead 0. PR #3은 사유 댓글을 달고 닫았다. go-git-cli #4는 충돌로 머지가 거절돼 #02232c8b를 다시 열었다(main을 merge해 충돌 해소 후 push).
- 15:55: go-git-cli #4 머지(97f173c), release 41786904385·ci 성공. 요청받은 6개 저장소 모두 main에 반영됐다.
- 16:00: go-workflows에 main을 만들었다(develop 67edd42와 같음). 기본 브랜치를 main으로 바꾸고 README에 「작업은 develop, 태그는 main」 규칙을 적었다. v1.0.0은 main에서 닿는다(사람 결정 11-04 15:55).
- 16:15: go-mcp-server PR #28(ci/public-release → main, build.sh 공개 hive-releases 다운로드) 머지 6d6b8e8(squash, 사람 결정 11-04 15:45). 먼저 squash된 #25·#27과 문서 3개(CHANGELOG.md·changelog/20261104.md·이 문서)가 충돌해, main 내용을 모두 담은 브랜치 쪽으로 푼 병합 커밋 f6ab6e0을 push했다. CI 성공, 머지 뒤 main과 브랜치 트리 동일. #02232c8b(go-git-cli #4)는 15:55에 이미 머지돼 후속 없음.
