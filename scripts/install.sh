#!/bin/sh
set -eu

REPO="WAOR/go-tgeraser"
BIN_NAME="tgeraser"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
VERSION="${VERSION:-latest}"

err() { echo "错误: $*" >&2; exit 1; }

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in
  linux|darwin) ;;
  *) err "不支持的操作系统: $OS" ;;
esac

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) err "不支持的 CPU 架构: $(uname -m)" ;;
esac

ASSET="${BIN_NAME}-${OS}-${ARCH}"

if [ "$VERSION" = "latest" ]; then
  BASE_URL="https://github.com/${REPO}/releases/latest/download"
else
  BASE_URL="https://github.com/${REPO}/releases/download/v${VERSION#v}"
fi

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT
cd "$TMP_DIR"

echo "正在从 $BASE_URL 下载 $ASSET" >&2
curl -fsSL -o "$ASSET" "$BASE_URL/$ASSET" || err "下载失败"
curl -fsSL -o SHA256SUMS "$BASE_URL/SHA256SUMS" || err "下载 SHA256SUMS 校验文件失败"

grep " ${ASSET}\$" SHA256SUMS > CHECKSUM || err "未找到 $ASSET 的校验和"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum -c CHECKSUM >/dev/null || err "SHA256 校验和不匹配"
else
  shasum -a 256 -c CHECKSUM >/dev/null || err "SHA256 校验和不匹配"
fi

chmod +x "$ASSET"
SUDO=""
mkdir -p "$INSTALL_DIR" 2>/dev/null && [ -w "$INSTALL_DIR" ] || SUDO="sudo"
$SUDO mkdir -p "$INSTALL_DIR"
$SUDO mv "$ASSET" "$INSTALL_DIR/$BIN_NAME"

echo "已安装至 $INSTALL_DIR/$BIN_NAME" >&2
case ":$PATH:" in
  *":$INSTALL_DIR:"*) "$INSTALL_DIR/$BIN_NAME" --version ;;
  *) echo "警告: $INSTALL_DIR 不在 PATH 环境变量中" >&2 ;;
esac
