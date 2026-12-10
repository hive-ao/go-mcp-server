# brave-mcp — Brave Search MCP 서버

AI가 Brave Search API로 웹·뉴스·이미지·동영상을 검색하고 자동완성·맞춤법·요약·지역 장소를 읽게 하는 기능. `go-platform-cli/pkg/brave` → `go-platform-cli/cli/brave`(`brave-cli`) → `services/brave-mcp` 3계층이다. 이 저장소는 마지막 층만 소유한다. 사용법·툴 표는 [`services/brave-mcp/README.md`](../../services/brave-mcp/README.md)가 갖는다.

## 📌 업무 지침

- **읽기 전용이다.** Brave Search API에는 쓰기·삭제가 없다 — 항상-거부 스텁을 두지 않는다. 닫힌 것은 `api` 툴의 POST·PUT·PATCH뿐이고 `~/.config/hive-cli/allow.yaml`로만 열린다(`CLAUDE.md` 「MCP 툴 노출 원칙」).
- **토큰은 하이브 키 저장소가 정본이다.** `config schema`가 `token`을 `kind:secret`으로 내고 하이브가 `config apply`·`HIVE_CLI_CONFIG`로 넣는다. MCP는 토큰을 읽지도 로그에 남기지도 않는다.
- **테스트는 실계정 없이 한다.** 가짜 `brave-cli`·httptest 가짜 API 기준이며 라이브 호출은 완료 조건이 아니다.

## 🎯 Why

- 비서 앱이 웹 검색을 MCP로 쓰게 한다 — 다른 `*-mcp`와 같은 stdio 어댑터 모양이다([mcp-design.md](../mcp-design.md)).
- 요금제별 호출 한도(429)를 CLI의 `quota` 오류 그대로 전해 AI가 기다릴지 포기할지 판단하게 한다.

## ⚠️ 확인할 것 (Brain Dump)

- **`brave-cli`는 키를 설정 파일 최상위에 둔다**(`token:`) — 다른 CLI의 `default:` 섹션이 아니다. 그래서 `pkg/climcp`에 `LayoutRoot`를 더했다(`pkg/climcp/yamlconfig.go`).
- **검색어는 `--` 뒤로 넘긴다.** `-site:…` 같은 질의가 플래그로 읽히지 않게 `internal/tools/run.go`의 실행기가 `--agent --json`을 `--` 앞에 둔다. `climcp.Run`은 뒤에 붙여 쓸 수 없다.
- **`config verify`는 요금제 호출 1회를 쓴다**(`web brave --count 1`). 토큰이 없거나 거절되면 `ok:false`다.
- **`auth login|logout`은 툴이 아니다.** 토큰은 설정으로 넣는다.

## 🔥 Priority To Do

- [x] `go-platform-cli/cli/brave`·`pkg/brave` — 작업 브랜치 `hive/topic/ffdc6ed0`(병합 전)
- [x] `services/brave-mcp` — 툴 11개, `config` 표준, 목록 대조·가짜 API 테스트
- [ ] 카탈로그 등록(`hive-node-packages`)·릴리스 — 배포 할일 몫
