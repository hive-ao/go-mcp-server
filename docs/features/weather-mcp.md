# weather-mcp — 날씨 MCP 서버(Open-Meteo, 키 없음)

AI가 Open-Meteo로 예보·대기질·과거 관측을 읽고 지명을 좌표로 바꾸게 하는 기능. `go-platform-cli/pkg/openmeteo` → `go-platform-cli/cli/weather`(`weather-cli`) → `services/weather-mcp` 3계층이다. 이 저장소는 마지막 층만 소유한다. 사용법·툴 표는 [`services/weather-mcp/README.md`](../../services/weather-mcp/README.md)가 갖는다.

## 📌 업무 지침

- **키 없이 쓴다.** 필수 설정 칸이 없다. `apikey`(선택, `kind:secret`)는 상업 용도일 때만 하이브 키 저장소에서 고른다.
- **읽기 전용이다.** 닫힌 것은 `api` 툴의 POST·PUT·PATCH뿐이고 `~/.config/hive-cli/allow.yaml`로만 열린다(`CLAUDE.md` 「MCP 툴 노출 원칙」).
- **`config verify`는 `detail`을 비운다.** 하이브 `StdVerify`가 `detail`을 문자열로 풀어 객체가 오면 읽기 오류가 된다(하이브 #2cc087bc가 고치지만 비워 두면 둘 다와 맞는다).
- **테스트는 실호출 없이 한다.** 가짜 `weather-cli` 기준.

## 🎯 Why

- 비서 앱이 「오늘 비 와?」에 답하게 한다. 뉴스는 brave-mcp가, 증시는 만들지 않는다(사람 결정 2026-12-10).
- 지명만 있으면 `place`로 바로 부르게 해 geocode를 먼저 부르는 왕복을 없앤다.

## ⚠️ 확인할 것 (Brain Dump)

- **지명은 영문·행정구역 전체 이름이어야 한다.** 「서울」은 빈 결과(`not_found`), `Seoul`·`서울특별시`는 된다. 툴 설명이 이를 안내한다.
- **좌표 칸은 숫자로 쓴다.** CLI가 `latitude`·`longitude`를 실수로 읽어서 `pkg/climcp`에 `YAMLField.Float`를 더했다(따옴표 문자열이면 CLI가 못 읽는다). 기본 위치는 설정 파일의 `location:` 매핑이다.
- **`verify`의 위치.** 기본 위치가 없으면 서울 좌표(`--lat=37.5665 --lon=126.978`)로 한 번 부른다.

## 🔥 Priority To Do

- [x] `services/weather-mcp` — 툴 5개, `config` 표준, 가짜 CLI 테스트, 실제 `weather-cli`로 `verify` 통과(키 없음)
- [ ] 릴리스·카탈로그 등록 — MCP 배포 할일(#6a238e83) 몫
