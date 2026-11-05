#!/bin/bash
set -e

APP_NAME="sysman-mcp"
BUILD_DIR="./dist"
INSTALL_DIR="$HOME/.local/bin"

mkdir -p "$BUILD_DIR" "$INSTALL_DIR"

# 이 기계의 OS·아키텍처로 빌드한다(sysman이 도는 서버에서 MCP도 돈다).
SUFFIX="$(go env GOOS)-$(go env GOARCH)"
go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-${SUFFIX}" ./cmd/

rm -f "$INSTALL_DIR/${APP_NAME}"
cp "$BUILD_DIR/${APP_NAME}-${SUFFIX}" "$INSTALL_DIR/${APP_NAME}"
echo "Installed: $INSTALL_DIR/${APP_NAME}"

# sysman 바이너리는 공개 Release가 없어 받지 않는다. PATH나 SYSMAN_MCP_CLI_BIN에 있어야 한다.
# 없으면 소스 저장소(hive-ao/go-sysman)의 ./build.sh로 설치한다.
if [ -n "${SYSMAN_MCP_CLI_BIN:-}" ] && [ -x "$SYSMAN_MCP_CLI_BIN" ]; then
  echo "sysman: $SYSMAN_MCP_CLI_BIN"
elif command -v sysman >/dev/null 2>&1; then
  echo "sysman: $(command -v sysman)"
else
  echo ""
  echo "sysman이 없습니다. go-sysman 저장소에서 설치하세요:"
  echo "  git clone https://github.com/hive-ao/go-sysman && cd go-sysman && ./build.sh"
fi
