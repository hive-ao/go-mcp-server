# services/

독립 배포되는 MCP 서버(프로세스)를 담는다. 서비스 하나 = 배포 단위 하나이며, 각자 독립된 `go.mod`를 가진다.

## 규칙

- 모듈 경로: `github.com/hive-ao/go-mcp-server/services/<service-name>` (`pkg/` 하위가 아닌 최상위 경로)
- 다른 서비스의 `internal/`을 직접 참조하지 않는다. 공유가 필요하면 `pkg/`로 분리한다.
- 서비스 내부 구조는 `cmd/`(진입점) + `internal/`(도메인 패키지) 형태를 따른다 (`~/.claude/guidelines/go.md` 참고).
- 새 서비스를 추가하면 저장소 루트 `go.work`의 `use`, `Makefile`의 `SVCS`, `Procfile`에 등록한다.

자세한 구성 규칙은 `~/.claude/guidelines/go-monorepo.md`를 따른다.
