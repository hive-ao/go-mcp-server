# client-mcp

`client-cli`(`go-platform-cli`의 `cli/client`)를 MCP(Model Context Protocol) 서버로 감싼다. `client-cli` 소스를 재사용하지 않고, 설치된 바이너리를 `--agent --json` 모드로 서브프로세스 실행해 그 결과를 MCP 툴 응답으로 바꾼다. 에이전트가 `curl` 대신 쓰는 네트워크 클라이언트(HTTP·TCP·UDP·TLS·DNS·WebSocket)다. 설정·프로필은 없다.

## 툴

| 툴 | CLI 명령 | 입력 |
|---|---|---|
| `http_request` | `http <METHOD> <URL>` | `method`·`url`, 선택 `headers`(`'K: V'` 목록)·`data`·`data_file`·`json_body`·`form`(`k=v`·`k=@경로`)·`timeout`·`follow`·`max_redirects`·`insecure`·`output`·`max_body`·`include`·`fail` |
| `tcp_send` | `tcp <host:port>` | `address`, 선택 `send`·`recv`·`max_bytes`·`timeout`·`read_timeout` |
| `udp_send` | `udp <host:port>` | `address`·`send`, 선택 `count`·`max_bytes`·`timeout`·`read_timeout` |
| `tls_inspect` | `tls <host[:port]>` | `address`, 선택 `servername`·`alpn`(목록)·`timeout` |
| `dns_lookup` | `dns <name>` | `name`, 선택 `type`(A·AAAA·CNAME·MX·TXT·NS·SRV·PTR)·`server`·`timeout` |
| `websocket` | `ws <URL>` | `url`, 선택 `headers`·`send`(목록)·`binary`·`count`·`subprotocol`(목록)·`max_bytes`·`timeout`·`insecure` |

- **HTTP `DELETE`는 기본으로 막힌다**(`code: "not_allowed"`, 요청을 보내지 않는다). 사람이 `~/.config/hive-cli/allow.yaml`의 `client-cli` 목록에 `http DELETE`를 넣었을 때만 열린다 — 이 서버는 그 파일을 읽거나 우회하지 않고 `client-cli`의 판단을 그대로 돌려준다. 에이전트는 이 파일을 고치지 않는다.
- `output`은 이미 있는 파일을 덮어쓰지 않는다(요청 전에 거절).
- `Authorization`·`Cookie`·`Set-Cookie`와 이름에 `token`·`secret`·`password` 등이 든 헤더 값은 결과에서 `<redacted>`로 가린다. `client-cli`의 `--show-secrets`는 **노출하지 않는다** — 에이전트 출력은 대화 기록에 남기 때문이다. 본문은 가리지 않는다.
- 4xx·5xx는 성공 결과(`status`에 코드), `fail`이면 오류. 리다이렉트는 `follow`일 때만 따라간다. UDP 무응답·WebSocket 시간 초과·DNS 레코드 없음은 오류가 아니다(`timed_out`·`not_found`).
- `send`·`data_file`·`form`의 `@경로`는 이 서버가 도는 기계의 로컬 파일이다.

## 설정

| 환경변수 | 뜻 |
|---|---|
| `CLIENT_MCP_CLI_BIN` | `client-cli` 경로(없으면 PATH에서 찾는다) |
| `HIVE_CLI_ALLOW_FILE` | 허용 목록 파일 경로(기본 `~/.config/hive-cli/allow.yaml`, `client-cli`가 읽는다) |
| `HTTPS_PROXY`·`HTTP_PROXY`·`NO_PROXY` | 프록시(`client-cli`가 따른다) |

## 빌드 및 설치

```bash
./build.sh
```

client-mcp를 `~/.local/bin`에 설치하고, `client-cli`가 없으면 공개 저장소 `hive-ao/hive-releases`의 `client-cli/<CLIENT_CLI_VERSION>` Release에서 인증 없이 받는다(`CLIENT_CLI_RELEASE_REPO`로 저장소 변경).

## 테스트

```bash
go test ./...
# 실제 client-cli로 통합 테스트(httptest 서버 GET, DELETE 거부)
CLIENT_MCP_CLI_BIN=$HOME/.local/bin/client-cli go test -run Integration -v ./internal/tools/
```
