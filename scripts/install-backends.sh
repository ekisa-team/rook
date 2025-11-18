#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKENDS_DIR="$ROOT/backends"
BIN_DIR="$ROOT/bin"
BUILD_TYPE="${BUILD_TYPE:-cpu}"

echo "========================================="
echo "Backend installer"
echo "Build type: $BUILD_TYPE"
echo "========================================="

# =============================================
# llama.cpp
# =============================================
echo "[+] Building llama ($BUILD_TYPE)..."
docker build \
    --build-arg BUILD_TYPE="$BUILD_TYPE" \
    -f "$ROOT/backends/llama/Dockerfile" \
    -t "runtd-backend:llama-$BUILD_TYPE" \
    "$ROOT"

docker create --name "runtd-extract-llama-$$" "runtd-backend:llama-$BUILD_TYPE"
mkdir -p "$BIN_DIR/llama-$BUILD_TYPE"
docker cp "runtd-extract-llama-$$:/." "$BIN_DIR/llama-$BUILD_TYPE/"
docker rm "runtd-extract-llama-$$"

echo "[✓] llama installed to backends/llama-$BUILD_TYPE/"
echo ""

# =============================================
# piper
# =============================================
echo "[+] Downloading piper (CPU)..."
PIPER_URL="https://github.com/rhasspy/piper/releases/download/2023.11.14-2/piper_linux_x86_64.tar.gz"
mkdir -p "$BIN_DIR/piper-cpu"
curl -fsSL "$PIPER_URL" | tar -xz -C "$BIN_DIR/piper-cpu" --strip-components=1
echo "[✓] piper installed to backends/piper-cpu/"
echo ""

echo "========================================="
echo "[✓] All backends installed!"
echo "========================================="
echo ""
echo "Usage:"
echo "  llama-server: ./backends/llama-$BUILD_TYPE/llama-server"
echo "  piper:        ./backends/piper-cpu/piper"
