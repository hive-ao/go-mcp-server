#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 MCP tools/list 응답(도구 이름·입력 스키마)이 같은지 대조한다.
#
# 사용: scripts/release/tools-list-diff.sh <일반 디렉터리> <garble 디렉터리> <서비스…>
# 각 디렉터리에는 <서비스>-<os>-<arch> 파일이 있고, 여기서는 현재 기계의 os-arch 파일을 쓴다.
# 서비스는 시작할 때 감쌀 CLI 경로를 환경변수로 받으므로(cmd/main.go의 ResolveBinary) 그 변수에
# 아무 실행 파일 경로를 넣는다 — tools/list는 CLI를 실행하지 않는다.
set -euo pipefail

if [ "$#" -lt 3 ]; then
  echo "사용: $0 <일반 디렉터리> <garble 디렉터리> <서비스…>" >&2
  exit 2
fi
plain_dir="$1"; garble_dir="$2"; shift 2
root="$(cd "$(dirname "$0")/../.." && pwd)"
suffix="$(go env GOOS)-$(go env GOARCH)"

req='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"release-check","version":"0"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}'

# 한 바이너리의 tools/list 결과를 도구 이름 순으로 정렬한 JSON으로 낸다.
list_tools() {
  local bin="$1" envvar="$2"
  { printf '%s\n' "$req"; sleep 1; } \
    | env "$envvar=/bin/true" "$bin" 2>/dev/null \
    | grep '"id":2' \
    | jq -S '.result.tools | sort_by(.name)'
}

fail=0
for svc in "$@"; do
  main="$root/services/$svc/cmd/main.go"
  envvar="$(grep -o 'ResolveBinary("[^"]*", "[A-Z0-9_]*")' "$main" | sed 's/.*, "\(.*\)")/\1/')"
  if [ -z "$envvar" ]; then
    echo "::error::$svc: cmd/main.go에서 ResolveBinary 환경변수를 못 찾았다" >&2
    fail=1; continue
  fi
  a="$(list_tools "$plain_dir/$svc-$suffix" "$envvar")"
  b="$(list_tools "$garble_dir/$svc-$suffix" "$envvar")"
  n="$(printf '%s' "$a" | jq length)"
  if [ -z "$a" ] || [ "$n" -eq 0 ]; then
    echo "::error::$svc: 일반 빌드본의 tools/list가 비었다" >&2
    fail=1; continue
  fi
  if [ "$a" != "$b" ]; then
    echo "::error::$svc: tools/list가 다르다(일반 $n개)" >&2
    diff <(printf '%s' "$a") <(printf '%s' "$b") | head -20 >&2 || true
    fail=1; continue
  fi
  echo "ok $svc — 도구 $n개 동일"
done
exit "$fail"
