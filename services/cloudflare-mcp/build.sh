#!/bin/bash
set -e

APP_NAME="cloudflare-mcp"
BUILD_DIR="./dist"
INSTALL_DIR="$HOME/.local/bin"

mkdir -p "$BUILD_DIR" "$INSTALL_DIR"

GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-arm64" ./cmd/
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-amd64" ./cmd/

echo "Build complete:"
ls -lh "$BUILD_DIR"/

ARCH="$(uname -m)"
case "$ARCH" in
  arm64) SUFFIX="darwin-arm64" ;;
  *)     SUFFIX="darwin-amd64" ;;
esac
SRC="$BUILD_DIR/${APP_NAME}-${SUFFIX}"

rm -f "$INSTALL_DIR/${APP_NAME}"
cp "$SRC" "$INSTALL_DIR/${APP_NAME}"
echo ""
echo "Installed: $INSTALL_DIR/${APP_NAME} (from $SRC)"

# cloudflare-cli 바이너리는 이 스크립트가 받지 않는다 — go-platform-cli 저장소를 clone해
# cli/cloudflare에서 ./build.sh로 빌드하거나, 설치된 cloudflare-cli를 PATH에 두거나 CLOUDFLARE_MCP_CLI_BIN으로 경로를 지정한다.
if command -v cloudflare-cli >/dev/null 2>&1; then
  echo ""
  echo "cloudflare-cli 이미 설치되어 있습니다: $(command -v cloudflare-cli)"
else
  echo ""
  echo "cloudflare-cli가 설치되어 있지 않습니다."
  echo "go-platform-cli 저장소를 clone해 cli/cloudflare에서 ./build.sh를 실행하거나,"
  echo "CLOUDFLARE_MCP_CLI_BIN 환경변수로 바이너리 경로를 직접 지정하세요."
fi
