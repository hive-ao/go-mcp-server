# 두레이 구성원 이름 검색 — 이름으로 메신저 DM 보내기

## 배경

요구(사용자 2026-10-08, 그대로): "안되는 부분을 개선할수있게 전달해." — "두레이 메신저로 양진혁에게 '…'라고 보내"처럼 **이름으로** 개인 메시지를 시키면 보낼 수 있어야 한다.

막힌 것(하이브 계획자 실측 2026-10-08):

- `messenger_dm`은 `to`에 organizationMemberId(19자리)를 요구한다.
- `messenger_channel_members`는 organizationMemberId만 돌려주고 이름이 없다.
- `messenger_channel_list`의 direct 채널에도 상대 이름이 없다.
- 이름·이메일로 구성원을 찾는 도구가 없다(`member_me`만 있다).

## 현재 코드 (조사 결과)

| 층 | 지금 | 문제 |
|---|---|---|
| SDK `go-integrations-sdk/pkg/dooray` | `member.go` `GetMe`(일반 토큰), 비공개 `fetchMemberDetail`(`GET /common/v1/members/{id}`, 일반 토큰). `admin.go` `AdminClient.ListMembers`(`/admin/v1/members`, Admin 토큰, 이름 필터 없음). `messenger.go` `ListMessengerChannels`는 participants의 organizationMemberId만 파싱 | 일반 토큰으로 검색하는 `GET /common/v1/members`(필터 필수 — `admin.go` 주석) 함수가 없다. 단건 조회가 비공개다 |
| CLI `go-dooray-cli` | `member list`·`member get`은 Admin 토큰 필수(`cliutil.RequireAdminClient`). `member list`엔 `--name`이 없다. `messenger channel members`는 ID만 출력 | 일반 토큰으로 이름 검색 불가 |
| MCP `services/dooray-mcp` | `internal/tools/member.go`에 `member_me`·`member_project_list`, `messenger.go`에 채널·DM 툴 | CLI가 없으니 노출할 것이 없다 |

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **일반 API 토큰으로 한다 — Admin API를 요구하지 않는다.** Admin 토큰은 별도 발급(Basic 요금제 이상)이라 대부분의 사용자에게 없다. 검색은 `GET /common/v1/members`(필터 `name`·`externalEmailAddresses`·`userCode`, `page`·`size`), 단건은 `GET /common/v1/members/{id}`.
2. **순서는 SDK → CLI → MCP**(`CLAUDE.local.md`). 저장소마다 할일 하나, `--depends-on`으로 잇는다.
3. **새 MCP 툴 `member_search`** — 입력 `name`·`email`·`user_code` 중 하나 이상(전부 비면 CLI가 거절). 결과는 목록: `id`(organizationMemberId)·`name`·`email`·`userCode`. 동명이인이면 여러 명을 그대로 돌려준다 — 고르는 것은 호출자(AI가 사용자에게 확인).
4. **부서는 일반 API 응답에 있을 때만 싣는다.** 실측에서 없으면 싣지 않는다 — 부서를 얻으려면 Admin API(`department-members`)가 필요해 결정 1과 충돌한다. Admin 연동은 범위 밖.
5. **`name` 부분 일치 여부는 실측으로 정한다.** 두레이 문서는 일치 방식을 명시하지 않는다. 부분 일치가 안 되면 서버 쪽 동작을 그대로 두고, SDK·CLI·MCP 설명에 "정확히 일치(성+이름 전체)"라고 적는다. 클라이언트 쪽 부분 일치 흉내(전체 목록을 받아 거르기)는 하지 않는다 — 일반 토큰은 전체 목록을 못 받는다.
6. **`messenger channel members`는 이름·이메일을 기본으로 함께 싣는다** — 구성원별 단건 조회(`GetMember`). 이 명령을 부르는 목적이 사람 식별이라 기본 켬. 조회 실패한 구성원은 ID만 남기고 계속한다(`FetchMembers`와 같은 방식, 429 방지 간격 유지).
7. **`messenger channel list`는 `--with-names` 플래그일 때만** direct 채널 상대 이름을 붙인다 — 채널 수만큼 조회가 늘어 기본으로 켜지 않는다. MCP `messenger_channel_list`엔 `with_names` bool 입력.
8. **`messenger_dm` 툴 설명에 "이름만 알면 `member_search`로 id를 먼저 찾는다"를 적는다** — AI가 길을 알게.
9. **브랜치**: 세 저장소 모두 `develop`이 없고 `main`은 PR 병합으로 들어간다. 작업자는 각 저장소에서 로컬 브랜치 `feat/dooray-member-search`(main에서)를 만들어 커밋한다. 푸시·PR은 사람.
10. **로컬 의존성**: CLI는 SDK 새 함수를 태그 전에 써야 하므로 `go-dooray-cli/go.work`(커밋 금지, `.gitignore`에 이미 있음)로 `../go-integrations-sdk/pkg/dooray`를 오버레이한다 — 드라이브 작업과 같은 방식(`go-dooray-cli/docs/tasks/20260908-dooray-drive-cli.md`). MCP는 CLI를 서브프로세스로 부르므로 fake-CLI 단위 테스트로 검증한다(`register_test.go` 방식).

## 할일별 작업

### 1. SDK — `/Volumes/Develop/workspace/devtools/go-integrations-sdk`

소유 파일: `pkg/dooray/member.go`, `pkg/dooray/messenger.go`, `pkg/dooray/member_test.go`(신규), `pkg/dooray/README.md`(있는 절만)

- `SearchMembers(opts SearchMembersOptions) ([]Member, error)` — `Name`·`ExternalEmailAddresses []string`·`UserCode`. 필터가 전부 비면 네트워크 호출 전 오류. 페이지를 끝까지 돈다.
- `fetchMemberDetail`을 `GetMember(id) (*Member, error)`로 공개(`FetchMembers`는 그것을 쓰게). 응답에 부서 필드가 있으면 `DepartmentName`에 싣는다(없으면 비운다 — 결정 4).
- `MessengerChannel`에 direct 채널 상대를 알 수 있게 participants ID가 이미 있으면 그대로, 없으면 파싱 추가.
- 완료 기준: httptest로 쿼리 파라미터·페이지 순회·빈 필터 거절·단건 파싱 검증, `go test ./...`·`go vet` 통과, 커밋 `feat: pkg/dooray 일반 토큰 구성원 검색(SearchMembers)·단건 조회(GetMember) 추가`.

### 2. CLI — `/Volumes/Develop/workspace/devtools/go-dooray-cli`

소유 파일: `internal/cli/member/search.go`(신규), `internal/cli/member/member.go`, `internal/cli/messenger/channel/members.go`, `internal/cli/messenger/channel/list.go`, `README.md`, `skills/`의 dooray 스킬(있으면 명령 목록만), `CHANGELOG.md`·`changelog/20261008.md`

- `member search --name|--email|--user-code` — 일반 토큰(`dooray.New`), 출력 열 `ID NAME EMAIL USER_CODE`(+부서가 실측에서 나오면 `DEPARTMENT`). JSON 출력 지원(기존 `cliutil.WriteResult`).
- `messenger channel members`에 이름·이메일 열(결정 6), `messenger channel list --with-names`(결정 7).
- **실측**(실 토큰, 읽기 전용만): `member search --name <실존 성+이름>`과 `--name <성만>`(부분 일치 여부), `--email`, `messenger channel members <채널>` 이름 표시. 결과(부분 일치 여부·부서 필드 유무)를 완료 메모에 적는다. 메시지 전송은 하지 않는다.
- 완료 기준: 빌드·테스트 통과, 위 실측 결과가 메모에 있다, 커밋 `feat: member search 명령 추가, 채널 구성원에 이름 표시`.

### 3. MCP — `/Volumes/Develop/workspace/devtools/go-mcp-server`

소유 파일: `services/dooray-mcp/internal/tools/member.go`, `services/dooray-mcp/internal/tools/messenger.go`, `services/dooray-mcp/internal/tools/register_test.go`, `services/dooray-mcp/README.md`, `skills/`의 dooray-mcp 스킬(있으면), `CHANGELOG.md`·`changelog/20261008.md`

- `member_search`(결정 3) — `climcp` 기존 등록 방식으로 `member search` 감싸기. 설명에 일치 방식(CLI 실측 메모 기준)과 "동명이인이면 여러 명 — 사용자에게 확인"을 적는다.
- `messenger_channel_list`에 `with_names`, `messenger_dm`·`messenger_channel_members` 설명 보강(결정 8).
- 완료 기준: `register_test.go` 툴 개수·인자 조립 서브테스트 갱신, `make build`·`make test` 통과, 커밋 `feat: dooray-mcp에 member_search 툴 추가`.

## 범위 밖

- 사람 — 세 저장소 브랜치 푸시·PR, SDK 태그(`pkg/dooray/vX.Y.Z`), CLI `go.mod` SDK 버전 갱신, CLI 릴리스 태그, `services/dooray-mcp/DOORAY_CLI_VERSION` 올리기. 이것이 끝나야 실제 MCP에서 `member_search`가 동작한다.
- Admin API로 부서·조직 경로 붙이기.

## 진행 상태

- [x] 1. SDK — #30f05274, go-integrations-sdk `df7c86b`(브랜치 feat/dooray-member-search). messenger.go 변경 없음(participants가 이미 ID), 부서는 CLI 실측 전까지 비움
- [x] 2. CLI — #ea6267ec, go-dooray-cli `d562e4d`(go.work 오버레이). 실측: `--name` 부분 일치 O(전체 이름·성·이름 모두 매칭), `--email` 동일 이메일이면 여러 명, 부서 없음(결정 4대로 미표시)
- [x] 3. MCP — #19eee27b, `025d698`. 설명에 "이름 부분 일치" 기재
- [x] 배포 — SDK PR #3 → `pkg/dooray/v0.8.0`, CLI PR #3 → `v0.3.0`(GitHub Release), MCP PR #4(`DOORAY_CLI_VERSION` v0.3.0) 병합(사용자 승인 2026-10-08)
- [ ] 사람 — 로컬 `dooray-cli`·`dooray-mcp` 재설치 후 실 MCP로 "이름으로 DM" 종단 확인. `services/dooray-mcp/build.sh`는 dooray-cli를 옛 GitLab 패키지 레지스트리에서 받고 이미 설치돼 있으면 건너뛰므로, `go-dooray-cli/build.sh`로 직접 설치한다
