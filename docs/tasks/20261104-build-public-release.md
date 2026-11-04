# build.sh가 CLI를 공개 hive-releases에서 받게 한다

## 배경

- `services/{gitlab,dooray,github,git}-mcp/build.sh`는 고정 버전 CLI 바이너리를 아직 GitLab Package Registry(`GITLAB_PACKAGE_TOKEN`)에서 받는다. CLI는 이미 GitHub로 옮겼다(`docs/design.md` 「현황(2026-10-01)」).
- PR #3(feat/build-github-release)은 비공개 CLI 저장소 Release에서 `gh` 인증으로 받는 안이었다. 그 뒤 CLI 릴리스가 garble 빌드본을 공개 저장소 `hive-ao/hive-releases`에 올리게 되어, PR #3은 머지하지 않고 닫는다(2026-11-04 사람 승인, 제안 허용).

## 결정 (계획자 판단)

- 받는 곳: `https://github.com/hive-ao/hive-releases/releases/download/<접두어>/<버전>/<접두어>-<os>-<arch>`. 접두어는 각 CLI의 `TAG_PREFIX`(`gitlab-cli`·`dooray-cli`·`github-cli`·`git-cli`)를 쓰고, 버전은 각 서비스의 `*_CLI_VERSION` 파일을 쓴다. 인증 없이 `curl -fL`로 받는다.
- 고정 파일의 버전이 hive-releases에 없으면, 그 CLI가 hive-releases에 올린 가장 최근 버전으로 고정 파일을 올린다. 새 CLI 버전이 기존 MCP 툴과 맞는지는 build·test로 본다.
- `GITLAB_PACKAGE_TOKEN`과 GitLab 프로젝트·API URL 변수, 그 안내 문구는 지운다. 받을 곳은 `<CLI>_RELEASE_REPO`(기본값 `hive-ao/hive-releases`) 환경변수 하나로만 덮어쓰게 한다.
- 문서: `README.md`·`.env.example`·`docs/design.md`(표의 「다운로드」 설명과 「현황」 절)·`docs/mcp-design.md`에서 Package Registry 서술을 바꾼다. `docs/work-2026*.md`는 이력이라 고치지 않는다.

## 완료 기준

- 네 build.sh 모두 토큰 없이, CLI가 설치되지 않은 상태에서 바이너리를 받아 설치한다. 작업자가 로컬에서 실제로 내려받아 확인한다.
- 전체 build·test가 통과한다.
- 저장소에서 `GITLAB_PACKAGE_TOKEN`·`packages/generic`이 사라진다(`docs/work-2026*.md` 제외).
