# kafka-mcp

`kafka-cli`(`go-platform-cli`의 `cli/kafka`)를 MCP(Model Context Protocol) 서버로 감싼다. `kafka-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 변환한다. 자세한 설계는 [`docs/mcp-design.md`](../../docs/mcp-design.md) 참고.

`kafka-cli`의 내부 SDK(`go-integrations-sdk/pkg/kafka`)가 조회 전용이라, 이 서버가 노출하는 툴도 거의 전부 읽기 전용이다 — `topic_delete`만 예외로, CLI에 없는 삭제를 사람이 직접 하도록 안내하는 항상-거부 스텁이다(`internal/tools/delete.go`).

## 사전 준비

`kafka-cli` 바이너리가 필요하다. 아래 중 하나로 준비한다.

- PATH에 설치 (기본으로 탐색하는 방식) — `go-platform-cli` 소스를 체크아웃해 `cli/kafka`에서 `./build.sh`로 직접 빌드
- `KAFKA_MCP_CLI_BIN` 환경변수로 바이너리 경로를 직접 지정

`kafka-cli` 자체의 설정(`~/.kafka-cli/config.yaml` 또는 `KAFKA_CLI_*` 환경변수)이 이미 되어 있어야 한다 — 이 서버는 자격증명(및 bootstrap 서버 주소)을 다루지 않는다.

`kafka-cli`는 연결 프로필(클러스터 한 개 = 프로필 한 개)을 여럿 둘 수 있다. 이 서버의 모든 툴(삭제 거부 스텁 제외)은 선택 입력 `profile`을 받아 CLI에 전역 플래그 `--profile <이름>`으로 넘긴다. 생략하면 `--profile`을 붙이지 않아 CLI의 기본 프로필을 쓴다. `profile_list` 툴이 설정된 프로필(이름·bootstrap 서버·기본 여부)을 알려 준다. `--profile`은 `internal/tools` 각 입력 구조체가 `climcp.ProfileInput`을 임베드하면 `pkg/climcp`가 한 곳에서 붙인다. 프로필을 지원하는 `kafka-cli`(v0.2.0 이상)여야 동작한다(생략하면 구버전도 그대로 동작).

`gitlab-mcp`/`grafana-mcp` 등의 `build.sh`처럼 공개 릴리스 저장소에서 CLI 바이너리를 자동 다운로드하는 옵션은 이 서비스에 아직 없다 — 후속 작업으로 추가한다.

## 빌드 및 설치

```bash
./build.sh
```

현재 아키텍처(arm64/amd64)를 감지해 `~/.local/bin/kafka-mcp`에 설치한다 (sudo 불필요). arm64/amd64 산출물은 `./dist/`에 남는다.

## mcp.json 연결 (Claude Code, Codex 등)

```json
{
  "mcpServers": {
    "kafka": {
      "command": "/absolute/path/to/kafka-mcp"
    }
  }
}
```

PATH에 설치했다면 `"command": "kafka-mcp"`만으로 충분하다. 등록 절차·전역 등록·세션 재시작·동작 확인까지 전체 가이드는 [루트 `README.md`의 "mcp.json 등록 및 사용"](../../README.md#mcpjson-등록-및-사용)을 참고한다.

## 노출 툴

`cluster_info`, `topic_list`, `topic_view`, `topic_config`, `topic_offsets`, `group_list`, `group_view`, `message_peek`, `profile_list`, `topic_delete`(항상 거부)

`message_peek`은 컨슈머 그룹에 절대 join하지 않는다 — 파티션·오프셋을 직접 지정해 읽고, 운영 컨슈머의 오프셋을 건드릴 방법이 없다.

전체 화이트리스트 근거는 `docs/mcp-design.md`를 참고한다. 새 CLI 명령을 노출하려면 `internal/tools/`에 파일을 추가한다.

## 하이브 설정 표준 (`config` 명령)

`kafka-mcp config <하위>`는 MCP 서버가 아니라 설정 명령이다(첫 인자가 `config`일 때만). 하이브가 `kafka-cli`의 설정 파일(`~/.kafka-cli/config.yaml`)을 제어·보관하는 표준 접점이며, MCP 도구로는 노출하지 않는다. 입출력은 JSON 한 덩어리(표준 출력)이고 비밀은 표준 입력으로만 받는다. 오류는 종료 코드 ≠ 0과 `{"error":{"code","message"}}`다. `--config <경로>`로 파일 경로를 바꿀 수 있다.

- `config schema`의 `auth`(계정을 잇는 방식): `[]`. 계정 칸이 없다.
- 칸: `bootstrap_servers`(text, 필수 — `host:port`를 쉼표로 구분, 파일에는 YAML 목록)·`client_id`(text).
- 프로필은 `profiles.<이름>`이고, `profiles.default`가 없으면 `default.bootstrap_servers`·`default.client_id`가 프로필 `default`다. 기본 프로필은 `default.profile`. 이 설정에는 비밀이 없다.
- `config schema|get|export|apply`는 `kafka-cli` 없이 동작한다. `config verify [--profile <이름>]`만 `kafka-cli cluster info`를 실행해 연결을 확인한다(실패는 `ok:false`, 종료 코드 0).
- `apply`: 들어온 프로필 집합이 곧 설정이다(없는 프로필은 지우고 이름이 바뀐 것은 새 이름으로 쓴다). `values`·`secrets`에 키가 없으면 기존 값을 유지하고 빈 문자열은 지운다(필수 칸은 오류). 새 프로필에 필수 값이 없으면 아무것도 쓰지 않고 오류다. 스키마 밖의 키·주석은 그대로 두고, 결과가 지금과 같으면 쓰지 않으며(`changed:[]`, `backup:""`), 바꿀 때는 `<경로>.bak-<YYYYMMDDHHMMSS>`로 백업한다. 새 파일은 권한 600이다.
