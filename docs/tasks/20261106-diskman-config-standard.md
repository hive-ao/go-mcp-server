# diskman-mcp 하이브 설정 표준 — 규칙·stale·제외 (2026-11-06)

상태: 할일 `#7fa38ff2` 등록(원문 go-diskman `#5f633ba4`, 묶음 「용량 설정 diskman 연결」). 계약 정본은 hive `docs/design-mcp-cli-standard.md` 「표준 접점 — `config` 명령」이다. 공통 틀과 앞선 어댑터는 [`20261105-config-standard.md`](./20261105-config-standard.md)에 있다. 이 문서는 diskman만의 차이를 적는다.

## 요구 (사람 2026-11-06, 그대로)

「그리고 설정에는 대상 경로와 같은 설정들이 glob 로할수있다. 즉 mcp cli 설정에 따라 하이브 mcp 에서 설정을 할수있어야한다. 그리고 하이브 설정 용량에서 제어할수있어야한다. cli 로 작동하니까」

원문은 diskman 원본에 `config`를 두자고 했다. go-diskman 계획자가 하이브 원칙 1·3(원본은 하이브를 모른다, 공식 프로그램은 `*-mcp` 래퍼가 표준을 구현한다)에 따라 이 래퍼 몫으로 넘겼다.

## 지금 상태 (`feat/config-standard` `b568969` 실측)

- `pkg/climcp`에 `RunConfig`·`ConfigAdapter`·`BackupFile`·`WriteFileAtomic`과 계약 검사 도우미 `configtest`가 있다. 목록 항목 어댑터의 본보기는 `services/sshman-mcp/internal/config`다. 여러 값 칸을 JSON 문자열 배열로 나르고, `lists`는 `ai_writable:false`다.
- `services/diskman-mcp/cmd/main.go`에는 `config` 분기가 없다. diskman은 봉투 모양이 달라 자체 실행기 `internal/tools/run.go`를 쓴다.
- diskman 원본 파일(go-diskman `docs/design-clean.md` 「위치와 병합」「규칙 형식」「오래되고 큰 항목 › 설정」「제외」):
  - `$XDG_CONFIG_HOME/diskman/rules.yaml`(없으면 `~/.config/diskman/rules.yaml`): 사용자 규칙의 YAML 시퀀스다. 같은 `id`면 내장 규칙을 통째로 덮고, 내장을 끄려면 같은 `id`로 `disabled: true`를 쓴다. 엄격하게 읽어서 오류가 하나라도 있으면 파일 전체를 버리고 삭제를 막는다.
  - `…/diskman/config.yaml`: `stale.{enabled,paths,older_than,min_size,exclude}`·`clean.exclude`·`agent`.
  - `diskman --agent clean --rules`는 병합된 규칙과 출처를 낸다. 규칙 파일과 `clean.exclude`의 오류는 `warnings`로 낸다. `stale`은 검사하지 않는다(스캔할 때만 읽는다).

## 결정 (계획자 판단)

1. **진입점·틀**: `diskman-mcp config <schema|get|export|apply|verify>`. 다른 서비스와 같이 `cmd/main.go`에서 `climcp.IsConfigCommand`로 분기한다. MCP 도구로는 내놓지 않는다. 경로를 바꾸는 플래그는 `--config-dir <디렉터리>`다. 파일이 둘이라 디렉터리를 받는다. 기본값은 `$XDG_CONFIG_HOME/diskman`, 없으면 `~/.config/diskman`이다.
2. **스키마**: `profiles:false`. 다른 무프로필 서비스처럼 상태는 프로필 `default` 하나로 나른다(`LayoutFlat` 규약).
   - `fields`(`config.yaml`): `stale_enabled`(choice `true`·`false`), `stale_paths`(JSON 문자열 배열, glob 없음), `stale_older_than`(예 `180d`), `stale_min_size`(예 `500MB`), `stale_exclude`(JSON 배열), `clean_exclude`(JSON 배열 — 「제외」 절 문법). 빈 값은 그 키를 지운다. 그러면 diskman 기본값이 쓰인다.
   - `lists.rules`(`rules.yaml`, `ai_writable:false`): 행 `id` = 규칙 `id`. 칸은 `name`·`group`(choice safe·review)·`paths`(JSON 배열)·`action`(choice contents·remove·command·files)·`reason`·`regen`·`command`(JSON 배열)·`requires`·`app`·`name_glob`(JSON 배열)·`older_than`·`marker`(JSON 배열)·`estimate`(choice exact·max)·`os`·`disabled`(choice). `id`를 바꾸는 것은 삭제와 추가다.
   - 🔴 `config.yaml`의 `agent` 절(`detect_env`·`delete_requires_tty`)은 스키마에 넣지 않는다. 삭제 경계라 AI가 닿는 설정 경로에 내놓지 않는다(go-diskman `docs/design-agent.md`). `apply`는 그 절을 건드리지 않고 그대로 둔다.
3. **`get`·`export`**: 사용자 파일에 있는 것만 낸다. 규칙은 사용자 규칙 행만이고 내장 덮어쓰기 행도 포함한다. 내장 규칙은 내지 않는다. 비밀 칸이 없어 둘은 같은 출력이다. 파일이 없으면 빈 상태다.
4. **`apply` — 쓰기 전에 diskman으로 검사한다**: 바뀔 두 파일을 임시 디렉터리에 만든다. 그 디렉터리를 `XDG_CONFIG_HOME`으로 주고 `diskman --agent clean --rules`를 돌린다. `warnings`가 하나라도 있으면 아무것도 쓰지 않고 `invalid` 오류로 그 경고를 돌려준다. 이유: 잘못 쓴 `rules.yaml`은 조용히 통째로 버려지고 삭제가 막힌다. 엄격 규칙을 래퍼에 다시 구현하지 않고 원본이 판정하게 한다. `stale_*`는 diskman이 이 명령에서 검사하지 않는다. 그래서 래퍼가 형식(기간 `<N>d`, 크기 `KB·MB·GB·TB`, JSON 배열)만 검사한다. 등록할 수 없는 경로 판정은 diskman 몫이다.
5. **보존·멱등·백업**: YAML 노드 트리로 고친다. 바뀌지 않은 규칙 행·주석·`agent`·스키마 밖 키는 그대로 둔다. 결과가 같으면 쓰지 않는다(`changed: []`·`backup: ""`). 바뀐 파일이 있으면 `<설정 디렉터리>/backup-<YYYYMMDDHHMMSS>/`에 바뀌기 전 파일을 복사하고 그 디렉터리를 `backup`으로 낸다. 🔴 계약의 `backup`은 경로 하나인데 파일이 둘이라 디렉터리로 낸 것이다. 이 해석은 hive `#952d5285` 스레드에 알린다. 새 파일은 권한 600이다.
6. **`verify`**: `diskman --agent clean --rules`를 실제 설정으로 돌린다. 경고가 없으면 `ok:true`이고, `detail`에 출처별 규칙 수를 담는다. 경고가 있으면 `ok:false`와 경고를 낸다. diskman이 없거나 실행에 실패해도 `ok:false`·종료 코드 0이다. `--profile`은 무시한다.
7. **범위 밖**: 카탈로그 명세(`hive-node-packages/mcp/diskman.json`을 `configure.method: standard`로)는 hive-node-packages N1 `#06ec2bf6` 몫이다. 하이브 화면과 데몬 호출은 hive `#da56b70f`·`#491a501a`다. go-diskman 변경은 없다.
8. **릴리스**: 태그는 사람 몫이다. 같은 브랜치 `feat/config-standard`에 커밋하고 작업 브랜치 push까지만 한다.

## 작업 — `#7fa38ff2`

- 브랜치: `feat/config-standard`
- 소유 파일: `services/diskman-mcp/cmd/main.go`, `services/diskman-mcp/internal/config/`(새), `services/diskman-mcp/go.mod`·`go.sum`, `services/diskman-mcp/README.md`(「하이브 설정 표준」 절), `CHANGELOG.md`·`changelog/20261106.md`
- 완료 기준:
  - [ ] `configtest` 계약 검사를 통과한다. schema·get·export·apply·verify가 계약 모양대로 동작한다.
  - [ ] `apply`로 규칙 추가·수정·삭제·`id` 바꾸기, 내장 끄기(`disabled: true`), `stale_*`·`clean_exclude` 바꾸기가 된다. 같은 입력 두 번이면 두 번째는 `changed: []`이고 백업이 없다(시험).
  - [ ] `apply` 뒤 `agent` 절·주석·바뀌지 않은 행이 보존된다(시험).
  - [ ] diskman이 경고를 내는 입력(잘못된 `group`·빠진 `reason` 등)이면 파일이 그대로이고 오류가 난다. 시험은 가짜 diskman 바이너리로 한다.
  - [ ] MCP 도구 목록에 config 도구가 없다(기존 `register_test` 통과).
  - [ ] 결정 5의 backup 해석을 hive `#952d5285`에 `hivectl todo thread`로 알렸다.
  - [ ] 로컬 `make build test`가 통과한다(CI는 꺼져 있다).
