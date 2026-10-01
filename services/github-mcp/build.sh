#!/bin/bash
set -e

# 저장소 루트의 .env가 있으면 로드한다 (이미 shell에 export된 값이 우선).
ENV_FILE="$(dirname "$0")/../../.env"
if [ -z "${GH_TOKEN:-}" ] && [ -f "$ENV_FILE" ]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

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

# github-cli 바이너리: go-github-cli 소스 체크아웃 없이 GitHub Release에서 받는다.
# 비공개 저장소라 `gh` CLI 인증이 필요하다 (`gh auth login` 또는 GH_TOKEN 환경변수).
# GITHUB_CLI_GITHUB_REPO 환경변수로 저장소를 오버라이드할 수 있다 (기본값은 hive-ao/go-github-cli).
GITHUB_CLI_BIN="$INSTALL_DIR/github-cli"
GITHUB_CLI_GITHUB_REPO="${GITHUB_CLI_GITHUB_REPO:-hive-ao/go-github-cli}"

if [ -x "$GITHUB_CLI_BIN" ]; then
  echo ""
  echo "github-cli 이미 설치되어 있어 건너뜁니다: $GITHUB_CLI_BIN"
elif ! command -v gh >/dev/null 2>&1 || ! gh auth status >/dev/null 2>&1; then
  echo ""
  echo "github-cli가 설치되어 있지 않고 gh(GitHub CLI)가 없거나 인증되어 있지 않습니다."
  echo "gh를 설치하고 인증(gh auth login 또는 GH_TOKEN)하면 go-github-cli 소스 없이"
  echo "GitHub Release에서 바이너리를 받아 함께 설치합니다."
  echo "직접 빌드하려면 go-github-cli 저장소의 build.sh를 실행하세요."
else
  GITHUB_CLI_VERSION="$(cat "$(dirname "$0")/GITHUB_CLI_VERSION")"
  ASSET="github-cli-${SUFFIX}"
  echo ""
  echo "github-cli $GITHUB_CLI_VERSION 다운로드 중: $GITHUB_CLI_GITHUB_REPO ($ASSET)"
  if ! gh release download "$GITHUB_CLI_VERSION" --repo "$GITHUB_CLI_GITHUB_REPO" --pattern "$ASSET" --output "$GITHUB_CLI_BIN" --clobber; then
    echo "다운로드 실패: $GITHUB_CLI_GITHUB_REPO 의 Release $GITHUB_CLI_VERSION 에 $ASSET 이 없거나 접근 권한이 없습니다." >&2
    echo "gh auth status 를 확인하고, GITHUB_CLI_VERSION 파일의 버전에 GitHub Release가 발행되어 있는지 확인하세요." >&2
    exit 1
  fi
  chmod +x "$GITHUB_CLI_BIN"
  echo "Installed: $GITHUB_CLI_BIN (github-cli $GITHUB_CLI_VERSION)"
fi
