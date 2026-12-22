# weather-mcp

[Open-Meteo](https://open-meteo.com) 날씨를 AI가 읽게 하는 MCP 서버(stdio). 날씨 예보·대기질·과거 관측·지명 찾기를 툴로 노출한다. **키 없이** 쓴다 — 설치만 하면 바로 동작한다. 서브프로세스로 `weather-cli`([go-platform-cli](https://github.com/hive-ao/go-platform-cli) `cli/weather`)를 부르는 얇은 어댑터라 SDK를 import하지 않는다. 읽기 전용이다.

## 툴

| 툴 | CLI 명령 | 쓰임 |
|---|---|---|
| `forecast` | `forecast` | 「오늘 비 와?」·「내일 아침 기온」. 현재·시간별·일별. 변수를 안 주면 현재 + 3일 |
| `air` | `air` | 미세먼지(PM10·PM2.5)·오존·자외선·AQI |
| `history` | `history` | 지난 날짜 관측(`start`·`end` 필수) |
| `geocode` | `geocode` | 지명 → 좌표·시간대 후보. `forecast` 등이 `place`를 바로 받으므로 동명 지역을 가릴 때만 쓴다 |
| `api` | `api` | 임의 경로(`v1/marine`·`v1/flood`·`v1/elevation` …). GET·HEAD만 바로, POST·PUT·PATCH는 허용 목록, DELETE 불가 |

위치는 `place`(지명) · `latitude`+`longitude` · 둘 다 없으면 설정의 기본 위치다. `place`에는 **영문 이름이나 행정구역 전체 이름**을 넣는다 — `Seoul`·`서울특별시`는 되고 줄임말 `서울`은 빈 결과(`not_found`)다. `auth`는 툴이 아니다(상업 키는 설정으로 넣는다).

## 설정 (하이브 설정 표준)

`weather-mcp config schema|get|export|apply|verify`. 필수 칸은 없다.

| 칸 | 뜻 |
|---|---|
| `apikey` | (선택, `kind:secret`) 상업용 키. 비우면 무료 주소(비상업 조건) — 하이브 키 저장소에서 고른다 |
| `location_name`·`latitude`·`longitude` | 기본 위치(개인 정보 — CLI가 출력·로그에 찍지 않는다) |
| `temperature_unit`·`wind_speed_unit`·`precipitation_unit` | 단위 |
| `language`·`timeout` | 지명 언어·요청 제한(초) |

`config verify`는 키 없이 기본 위치(없으면 서울 좌표)로 `forecast` 한 번이 되면 `ok:true`다. 결과는 `ok`·`message`만 싣고 `detail`은 비운다.

- `config schema`의 `auth`(계정을 잇는 방식): `key` — `apikey`. 키는 선택이다 — 비워도 돈다.

## 실행

`weather-cli`를 `PATH`에서 찾거나 `WEATHER_MCP_CLI_BIN`으로 지정한다. `./build.sh`로 빌드·설치한다. 하이브가 `HIVE_CLI_CONFIG`로 넘긴 설정은 메모리에서만 `WEATHER_CLI_CONFIG_DATA`가 된다.

## 출처 표기

Open-Meteo 자료는 CC BY 4.0이다. CLI 결과의 `attribution` 칸을 인용할 때 함께 보인다.

## 테스트

`go test ./...` — 가짜 CLI(고정 응답)로 툴·인자 조립·실패 전달·설정 계약을 본다. 실호출 확인은 수동이다(`weather-mcp config verify`).
