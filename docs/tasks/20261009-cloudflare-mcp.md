# cloudflare-mcp — Cloudflare 조회·안전한 생성 MCP 서버

## 배경

요구(사용자 2026-10-09, 그대로): "클라우드 플레어 mcp, aws mcp 도 개발해야한다. 이건 sdk 는 공식 라이브러리나 이미개발된 api 를 의존하지만 ai 가 사용하는 cli 나 mcp 는 읽는 기능 위주와 위험하지않는 생성 및수정 기능들을 우선 개발할건데 전부를 다 만드는 게 아니라 점진적으로 하이브를 사용하면서 필요한것들을 개발할것이다."

## 결정 (계획자 판단, 사용자가 뒤집으면 바꾼다)

1. **세 층 — SDK `go-integrations-sdk/pkg/cloudflare` → 새 저장소 `go-cloudflare-cli`(바이너리 `cloudflare-cli`) → `services/cloudflare-mcp`.** 회사에 의존하지 않는다(`CLAUDE.md` 「회사에 의존하지 않는다」).
2. **SDK는 공식 `github.com/cloudflare/cloudflare-go/v4`를 감싼다**(Cloudflare가 유지하는 현행 라이브러리). 버전은 `go list -m -versions`에서 Go 1.25로 빌드되는 안정 버전 중 학습 범위의 것. 의존성은 `pkg/cloudflare`의 독립 `go.mod`에만.
3. **1차는 최소로 — 조회 + 위험하지 않은 생성 하나.** 나머지는 하이브를 쓰며 필요할 때 이 문서의 「다음 후보」에서 하나씩 올린다.
4. **"위험하지 않음"의 기준**: 기존 것을 바꾸거나 없애지 않고, 실패해도 서비스가 멈추지 않는 것. DNS 레코드 **추가**는 여기 든다(기존 레코드 수정은 운영 트래픽을 바꿀 수 있어 들지 않는다). 삭제류는 `RegisterRefusedTool`.
5. **인증**: API 토큰(계정 범위로 발급한 최소 권한 토큰). CLI 설정 `~/.cloudflare-cli/config.yaml`의 프로필 — `api_token`·`account_id`(선택). 모든 명령 `--profile`, MCP 툴 `profile` 입력.
6. **토큰 절약**: 목록 기본 50건·최대 500, 응답은 필요한 필드만(ID·이름·상태·수정 시각).

## MCP 툴 (1차 — 조회 6개 + 생성 1개 + 거부 1개)

| MCP 툴 | CLI 명령 | 종류 |
|---|---|---|
| `zone_list` | `zone list [--name]` | 조회 |
| `zone_view` | `zone view <zone>` | 조회 — 상태·네임서버·플랜 |
| `dns_record_list` | `dns list <zone> [--type] [--name]` | 조회 |
| `dns_record_create` | `dns create <zone> --type --name --content [--ttl] [--proxied]` | 생성 — 같은 이름·타입이 있으면 만들지 않고 오류 |
| `worker_list` | `worker list` | 조회 — 스크립트 이름·수정 시각 |
| `pages_project_list` | `pages list` | 조회 |
| `pages_deployment_list` | `pages deployments <project> [--limit]` | 조회 — 최근 배포 상태 |
| `dns_record_delete` | — | 거부 스텁 |

`<zone>`은 존 ID 또는 도메인 이름.

## 다음 후보 (필요할 때 하나씩)

DNS 레코드 수정, 캐시 퍼지(URL 단위), R2 버킷·객체 조회, Workers 라우트 조회, 방화벽·WAF 규칙 조회, 분석(GraphQL) 조회.

## 할일별 작업

### 1. SDK — `/Volumes/Develop/workspace/devtools/go-integrations-sdk`
소유 파일: `pkg/cloudflare/`(신규), 루트 `go.work`(`use` 한 줄), `docs/design.md`(pkg 표 한 줄), `.github/workflows/ci.yml`(모듈 목록), `CHANGELOG.md`·`changelog/20261009.md`
- 위 표의 API를 감싼 함수, SDK 자체 타입으로 반환. 완료 기준: httptest(`option.WithBaseURL`)로 요청·응답 변환 검증, `go vet`·`go test` 통과, 커밋 `feat: pkg/cloudflare Cloudflare 조회·DNS 레코드 추가 클라이언트`.

### 2. CLI — `/Volumes/Develop/workspace/devtools/go-cloudflare-cli`(신규, 로컬 저장소는 계획자가 만들어 둔다)
참고 구조: `/Volumes/Develop/workspace/devtools/go-ga4-cli`. 소유 파일: 저장소 전체.
- 명령 7개 + `config init [--profile]`. 실측은 하지 않는다(가짜 토큰으로 인증 실패 → `auth`까지). 완료 기준: 빌드·vet·테스트 통과, README(설치·토큰 권한 범위), 커밋 `feat: cloudflare-cli — Cloudflare 조회 CLI 신설`.

### 3. MCP — `/Volumes/Develop/workspace/devtools/go-mcp-server`
소유 파일: `services/cloudflare-mcp/`(신규, `ga4-mcp` 구조), 루트 `go.work`·`Makefile`(`SVCS`), `services/README.md`·루트 `README.md`, `docs/mcp-design.md`(서비스 절), `skills/cloudflare-mcp/`(다른 서비스에 있으면), `CHANGELOG.md`·`changelog/20261009.md`
- 툴 7개 + 거부 1개. 완료 기준: fake-CLI 테스트, `make build`·`make test` 통과, 커밋 `feat: cloudflare-mcp 신설`.

## 범위 밖

- 사람 — API 토큰 발급, GitHub 저장소 생성·푸시·태그, 하이브 카탈로그 등록. 실측 할일은 토큰을 받은 뒤.

## 진행 상태

- [x] 1. SDK — #3e2e76dc, go-integrations-sdk `042c93f`(feat/sdk-sonar-cloudflare-aws). cloudflare-go v4.6.0의 `client.Get/Post` + 자체 응답 타입(생성 서비스의 Pages 목록 타입 오류·DNS union 때문)
- 할일 재등록(선행 정정): CLI #067bd0ac, MCP #ff662c25
- [x] 2. CLI — #067bd0ac, go-cloudflare-cli `e0b10aa`(main). 명령 7개+`config init`, 오류 코드 `conflict`(exit 7) 추가. `go.mod`는 `pkg/cloudflare` v0.1.0을 require — 태그 전엔 go.work 오버레이. 가짜 토큰 → `auth`(exit 2)
- [x] 3. MCP — #ff662c25, `0dd94d7`. 툴 7개 + 거부 `dns_record_delete`, 모든 툴 `profile` 입력
- [x] 배포(사용자 승인 2026-10-09) — SDK PR #6 병합 → `pkg/cloudflare/v0.1.0`, `hive-ao/go-cloudflare-cli`(비공개) 생성·`main` 푸시·`v0.1.0` 태그, go-mcp-server PR #6 병합
