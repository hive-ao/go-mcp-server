# go-mcp-server

여러 MCP(Model Context Protocol) 서버를 한 저장소에서 개발하는 Go 모노레포다. 공통 코드는 `pkg/`에서 공유해 보일러플레이트를 줄이고, 각 MCP 서버는 `services/` 아래 독립 배포 단위로 관리한다.

## 구조

```
go-mcp-server/
├── pkg/           서비스 간 공유 라이브러리 (독립 go.mod)
├── services/      MCP 서버별 독립 배포 단위 (독립 go.mod)
├── deployments/   여러 서비스 통합 배포 정의 (docker-compose.yml)
├── go.work        워크스페이스 정의
├── Makefile       모듈 순회 build/test/tidy/lint
└── Procfile       로컬 다중 서비스 동시 실행 정의
```

모듈을 추가하는 규칙은 `pkg/README.md`, `services/README.md`를 참고한다. 구성 원칙 전체는 `~/.claude/guidelines/go-monorepo.md`를 따른다.

## 현재 상태

골격만 구성된 상태이며, 아직 등록된 MCP 서버는 없다.

## 개발

```bash
make build   # 등록된 모든 모듈 빌드
make test    # 등록된 모든 모듈 테스트
make tidy    # go work sync + 모듈별 go mod tidy
make lint    # 등록된 모든 모듈 lint
make run     # Procfile 기준 goreman으로 로컬 다중 서비스 실행
```
