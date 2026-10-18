#!/bin/bash
set -e

APP_NAME="aws-mcp"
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

# aws-ro-cli 바이너리는 이 스크립트가 받지 않는다 — go-aws-cli 저장소를 clone해
# ./build.sh로 빌드하거나, 설치된 aws-ro-cli를 PATH에 두거나 AWS_MCP_CLI_BIN으로 경로를 지정한다.
if command -v aws-ro-cli >/dev/null 2>&1; then
  echo ""
  echo "aws-ro-cli 이미 설치되어 있습니다: $(command -v aws-ro-cli)"
  # 프로필(config 명령)을 지원하지 않는 옛 버전이면 profile_list·config init이 실패한다.
  if ! aws-ro-cli config --help >/dev/null 2>&1; then
    echo ""
    echo "경고: 설치된 aws-ro-cli가 프로필(config 명령)을 지원하지 않는 옛 버전입니다."
    echo "프로필 지원 버전(go-aws-cli v0.2.0 이상)이 필요합니다 — go-aws-cli 저장소에서 ./build.sh로 다시 설치하세요."
  fi
else
  echo ""
  echo "aws-ro-cli가 설치되어 있지 않습니다."
  echo "go-aws-cli 저장소를 clone해 ./build.sh를 실행하거나,"
  echo "AWS_MCP_CLI_BIN 환경변수로 바이너리 경로를 직접 지정하세요."
fi
echo "자격증명은 'aws-ro-cli config init --profile <이름>'으로 ~/.aws-ro-cli/config.yaml에 넣습니다(~/.aws는 읽지 않습니다)."
