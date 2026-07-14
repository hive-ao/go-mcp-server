#!/bin/bash
set -e

# 저장소 루트의 .env가 있으면 로드한다 (이미 shell에 export된 값이 우선).
ENV_FILE="$(dirname "$0")/../../.env"
if [ -z "${GITLAB_PACKAGE_TOKEN:-}" ] && [ -f "$ENV_FILE" ]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

APP_NAME="dooray-mcp"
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

# dooray-cli 바이너리: go-dooray-cli 소스 체크아웃 없이 GitLab Package Registry에서 받는다.
# DOORAY_CLI_GITLAB_PROJECT/GITLAB_API_URL 환경변수로 오버라이드 가능 (기본값은 이 프로젝트 기준).
DOORAY_CLI_BIN="$INSTALL_DIR/dooray-cli"
DOORAY_CLI_GITLAB_PROJECT="${DOORAY_CLI_GITLAB_PROJECT:-frefins/go-dooray-cli}"
GITLAB_PROJECT_PATH="${DOORAY_CLI_GITLAB_PROJECT//\//%2F}"
GITLAB_API_URL="${GITLAB_API_URL:-https://gitlab.frefins.link/api/v4}"

if [ -x "$DOORAY_CLI_BIN" ]; then
  echo ""
  echo "dooray-cli 이미 설치되어 있어 건너뜁니다: $DOORAY_CLI_BIN"
elif [ -z "$GITLAB_PACKAGE_TOKEN" ]; then
  echo ""
  echo "dooray-cli가 설치되어 있지 않습니다."
  echo "GITLAB_PACKAGE_TOKEN 환경변수(scope: read_api)를 설정하면 go-dooray-cli 소스 없이"
  echo "GitLab Package Registry에서 바이너리를 받아 함께 설치합니다."
  echo "직접 빌드하려면 go-dooray-cli 저장소의 build.sh를 실행하세요."
else
  DOORAY_CLI_VERSION="$(cat "$(dirname "$0")/DOORAY_CLI_VERSION")"
  URL="${GITLAB_API_URL}/projects/${GITLAB_PROJECT_PATH}/packages/generic/dooray-cli/${DOORAY_CLI_VERSION}/dooray-cli-${SUFFIX}"
  echo ""
  echo "dooray-cli ${DOORAY_CLI_VERSION} 다운로드 중: $URL"
  curl --fail --header "PRIVATE-TOKEN: ${GITLAB_PACKAGE_TOKEN}" -o "$DOORAY_CLI_BIN" "$URL"
  chmod +x "$DOORAY_CLI_BIN"
  echo "Installed: $DOORAY_CLI_BIN (dooray-cli ${DOORAY_CLI_VERSION})"
fi
