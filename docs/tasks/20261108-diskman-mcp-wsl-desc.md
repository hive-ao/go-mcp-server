# diskman-mcp — mem 도구 설명을 WSL2(Linux)까지로 넓힌다 (2026-11-08)

상태: ✅ 완료 — 할일 `#dfc5ad6f` 커밋 `2bad881`(feat/config-standard, push됨). vet·test 통과, `macOS only`·`(macOS)` 소멸 확인. main 반영: PR #39, fast-forward(main=a673368, 11-08 사람 결정). main push 뒤 release run 42407136798이 러너 없이 실패했다(annotation: 「recent account payments have failed or your spending limit needs to be increased」 — hive-ao 결제 문제, 앞선 main release run들도 같은 증상). 사람 답(11-08): 결제는 못 고친다, 로컬에서 빌드한다 → `services/diskman-mcp/build.sh`로 `~/.local/bin/diskman-mcp`에 설치, 바이너리에 새 설명 2곳 확인. CI 릴리스(태그)는 결제가 풀릴 때까지 없다. 남은 것: WSL 실물 확인(go-diskman 쪽 사람 몫). 원문 `#3f0afa5d`·`#d4da8403`을 하나로 합침. diskman 쪽 계획·설계는 go-diskman `#2cfb6e6e`, `docs/design-wsl.md`.

## 요구 (사람, 그대로)

「윈도우 버전이 아닌 윈도우 wsl 버전이 필요한거다.」 — 범위 채택(11-08): WSL용 diskman에 디스크·정리·메모리 보기·종료를 모두 넣는다.

## 지금 (main 23df30a 실측)

- go-diskman b621c99부터 `mem`·`mem kill`이 Linux `/proc`(PSS)로 돈다. WSL에서는 VM 안의 프로세스만 보인다. WSL2에서는 clean·트리 결과의 `warnings`에 vhdx 공간 회수 안내가 붙는다.
- `services/diskman-mcp/internal/tools/register.go:112`(`mem_usage`)·`:129`(`mem_kill`) 설명에 `macOS only.`가 있다. 이 문구 때문에 AI가 WSL에서 이 도구를 쓰지 않는다.
- `services/diskman-mcp/README.md:16-17` 표에 `(macOS)`가 있다.
- 따로 고칠 필요가 없는 것:
  - `clean_list`·`disk_tree` 설명에는 macOS 전제가 없다.
  - `warnings`는 `run.go`가 두 번째 텍스트로 그대로 붙인다(`register_test.go`의 `w1` 단언이 이미 검사한다). 그래서 vhdx 안내는 결과에 실린다.
  - linux 바이너리는 `release.yml`이 이미 darwin·linux × arm64·amd64로 낸다(v0.14.0에 `diskman-mcp-linux-*`가 실려 있다).

## 결정 (계획자 판단)

1. 두 설명의 `macOS only.`를 `macOS and Linux (WSL2: only processes inside the VM).`로 바꾼다. 도구 이름·인자·동작은 그대로 둔다.
2. README 표의 `(macOS)` 두 곳을 `(macOS·Linux/WSL2)`로 바꾼다.
3. `register_test.go`에 `mem_usage`·`mem_kill` 설명에 `macOS only`가 없다는 단언을 하나 더한다. 다시 들어오는 것을 막기 위해서다.
4. 버전·태그·릴리스는 하지 않는다. 다음 정식 릴리스에 실린다.

## 완료 기준

- 위 세 파일이 바뀌고 diskman-mcp `go vet`·`go test`가 통과한다.
- 커밋 `fix: diskman-mcp mem 도구 설명을 macOS·Linux(WSL2)로`을 공유 체크아웃의 현재 브랜치 `feat/config-standard`(main과 같은 23df30a)에 올리고 push한다. 이 저장소에는 develop이 없다. main 반영은 계획자가 사람 결정으로 따로 한다.
