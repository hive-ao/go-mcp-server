#!/bin/bash
set -e

APP_NAME="diskman-mcp"
BUILD_DIR="./dist"
INSTALL_DIR="$HOME/.local/bin"

mkdir -p "$BUILD_DIR" "$INSTALL_DIR"

# 이 기계의 OS·아키텍처로 빌드한다(diskman이 도는 곳에서 MCP도 돈다).
SUFFIX="$(go env GOOS)-$(go env GOARCH)"
go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-${SUFFIX}" ./cmd/

rm -f "$INSTALL_DIR/${APP_NAME}"
cp "$BUILD_DIR/${APP_NAME}-${SUFFIX}" "$INSTALL_DIR/${APP_NAME}"
echo "Installed: $INSTALL_DIR/${APP_NAME}"

# diskman 바이너리는 공개 Release가 없어 받지 않는다. PATH나 DISKMAN_MCP_CLI_BIN에 있어야 한다.
# 없으면 소스 저장소(hive-ao/go-diskman)의 ./build.sh로 설치한다.
if [ -n "${DISKMAN_MCP_CLI_BIN:-}" ] && [ -x "$DISKMAN_MCP_CLI_BIN" ]; then
  echo "diskman: $DISKMAN_MCP_CLI_BIN"
elif command -v diskman >/dev/null 2>&1; then
  echo "diskman: $(command -v diskman)"
else
  echo ""
  echo "diskman이 없습니다. go-diskman 저장소에서 설치하세요:"
  echo "  git clone https://github.com/hive-ao/go-diskman && cd go-diskman && ./build.sh"
fi
