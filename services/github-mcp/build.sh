#!/bin/bash
set -e

APP_NAME="github-mcp"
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

# github-cli 바이너리: 소스 체크아웃 없이 공개 릴리스 저장소에서 인증 없이 받는다.
# GITHUB_CLI_RELEASE_REPO 환경변수로 받을 저장소(owner/repo)를 바꾼다. 기본값 hive-ao/hive-releases.
# 받는 경로: https://github.com/<저장소>/releases/download/github-cli/<버전>/github-cli-<os>-<arch>
GITHUB_CLI_BIN="$INSTALL_DIR/github-cli"
GITHUB_CLI_RELEASE_REPO="${GITHUB_CLI_RELEASE_REPO:-hive-ao/hive-releases}"

if [ -x "$GITHUB_CLI_BIN" ]; then
  echo ""
  echo "github-cli 이미 설치되어 있어 건너뜁니다: $GITHUB_CLI_BIN"
else
  GITHUB_CLI_VERSION="$(tr -d '[:space:]' < "$(dirname "$0")/GITHUB_CLI_VERSION")"
  URL="https://github.com/${GITHUB_CLI_RELEASE_REPO}/releases/download/github-cli/${GITHUB_CLI_VERSION}/github-cli-${SUFFIX}"
  echo ""
  echo "github-cli ${GITHUB_CLI_VERSION} 다운로드 중: $URL"
  curl -fL -o "$GITHUB_CLI_BIN" "$URL"
  chmod +x "$GITHUB_CLI_BIN"
  echo "Installed: $GITHUB_CLI_BIN (github-cli ${GITHUB_CLI_VERSION})"
fi
