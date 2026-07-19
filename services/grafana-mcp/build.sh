#!/bin/bash
set -e

APP_NAME="grafana-mcp"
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

# grafana-cli 바이너리는 이 스크립트가 자동으로 받지 않는다 — go-grafana-cli에
# 아직 발행된 태그가 없어 GitLab Package Registry 다운로드 경로를 쓸 수 없다.
# go-grafana-cli 저장소를 clone해 ./build.sh로 직접 빌드하거나, 이미 설치된
# grafana-cli를 PATH에 두거나 GRAFANA_MCP_CLI_BIN으로 경로를 지정한다.
if command -v grafana-cli >/dev/null 2>&1; then
  echo ""
  echo "grafana-cli 이미 설치되어 있습니다: $(command -v grafana-cli)"
else
  echo ""
  echo "grafana-cli가 설치되어 있지 않습니다."
  echo "go-grafana-cli 저장소를 clone해 ./build.sh를 실행하거나,"
  echo "GRAFANA_MCP_CLI_BIN 환경변수로 바이너리 경로를 직접 지정하세요."
fi
