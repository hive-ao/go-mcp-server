# pkg/

서비스 간 공유하는 라이브러리를 담는다. 각 라이브러리는 독립된 `go.mod`를 가지며 버전을 각자 관리한다.

## 규칙

- 모듈 경로: `github.com/syakuis/pkg/<name>`
- 애플리케이션 상태나 서비스별 설정은 두지 않는다. 순수 재사용 로직만 둔다.
- 새 라이브러리를 추가하면 저장소 루트 `go.work`의 `use`와 `Makefile`의 `PKGS`에 등록한다.

자세한 구성 규칙은 `~/.claude/guidelines/go-monorepo.md`를 따른다.
