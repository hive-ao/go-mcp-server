# aws-mcp build.sh — 설치된 aws-ro-cli의 프로필 지원 확인

## 배경

`services/aws-mcp/build.sh`는 `aws-ro-cli`가 PATH에 있으면 "이미 설치되어 있습니다"만 찍고 넘어간다. 프로필 이전 버전(`config` 명령 없음)이 깔려 있어도 같다. 그 상태로 `profile_list`·`config init`을 쓰면 `unknown command "config" for "aws-ro-cli"`로 실패한다(2026-10-18 실제 발생).

## 결정(계획자 판단 — 사람이 "추천대로" 승인, 2026-10-18)

- `build.sh`는 CLI를 받거나 설치하지 않는다(기존 방침 유지). 대신 PATH의 `aws-ro-cli`가 `config` 명령을 갖는지(`aws-ro-cli config --help`가 성공하는지) 검사한다.
- 없으면 경고한다: 프로필 지원 버전(go-aws-cli v0.2.0 이상)이 필요하며 `go-aws-cli`에서 `./build.sh`로 다시 설치하라는 안내. 빌드는 실패시키지 않는다(경고만).

## 작업

1. `services/aws-mcp/build.sh` — 마지막 `command -v aws-ro-cli` 분기에서, 설치돼 있으면 `config --help`로 프로필 지원을 검사해 옛 버전이면 위 경고를 출력.
2. `services/aws-mcp/README.md` — 필요한 CLI 버전 문구가 "v0.1.1 다음 릴리스"로 돼 있으면 "v0.2.0 이상"으로 현행화.

## 완료 기준

- 프로필 이전 `aws-ro-cli`가 깔린 상태에서 `build.sh`가 경고를 낸다. 프로필 지원 버전이면 기존 메시지만 나온다.
- 커밋 `fix: aws-mcp build.sh에서 옛 aws-ro-cli 경고`.
