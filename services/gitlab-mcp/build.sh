#!/bin/bash
set -e

APP_NAME="gitlab-mcp"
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

# gitlab-cli 바이너리: 소스 체크아웃 없이 공개 릴리스 저장소에서 인증 없이 받는다.
# GITLAB_CLI_RELEASE_REPO 환경변수로 받을 저장소(owner/repo)를 바꾼다. 기본값 hive-ao/hive-releases.
# 받는 경로: https://github.com/<저장소>/releases/download/gitlab-cli/<버전>/gitlab-cli-<os>-<arch>
GITLAB_CLI_BIN="$INSTALL_DIR/gitlab-cli"
GITLAB_CLI_RELEASE_REPO="${GITLAB_CLI_RELEASE_REPO:-hive-ao/hive-releases}"

if [ -x "$GITLAB_CLI_BIN" ]; then
  echo ""
  echo "gitlab-cli 이미 설치되어 있어 건너뜁니다: $GITLAB_CLI_BIN"
else
  GITLAB_CLI_VERSION="$(tr -d '[:space:]' < "$(dirname "$0")/GITLAB_CLI_VERSION")"
  URL="https://github.com/${GITLAB_CLI_RELEASE_REPO}/releases/download/gitlab-cli/${GITLAB_CLI_VERSION}/gitlab-cli-${SUFFIX}"
  echo ""
  echo "gitlab-cli ${GITLAB_CLI_VERSION} 다운로드 중: $URL"
  curl -fL -o "$GITLAB_CLI_BIN" "$URL"
  chmod +x "$GITLAB_CLI_BIN"
  echo "Installed: $GITLAB_CLI_BIN (gitlab-cli ${GITLAB_CLI_VERSION})"
fi
