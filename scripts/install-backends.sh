#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKENDS_DIR="$ROOT/backends"
BACKEND_ARTIFACTS_DIR="$ROOT/.rook/backends"
BUILD_TYPE="${BUILD_TYPE:-cpu}"

echo "========================================="
echo "Backend installer"
echo "Build type: $BUILD_TYPE"
echo "========================================="

build_backend() {
    local name="$1"
    local build_type="$2"
    local dockerfile="$3"
    shift 3
    local build_args=("$@")
    
    echo "[+] Building $name ($build_type)..."
        
    docker build \
        "${build_args[@]}" \
        -f "$dockerfile" \
        -t "rook-backend:$name-$build_type" \
        "$ROOT"
    
    # extract the binary
    local container_name="rook-extract-$name-$$"
    docker create --name "$container_name" "rook-backend:$name-$build_type"
    
    local output_dir="$BACKEND_ARTIFACTS_DIR/$name-$build_type"
    rm -rf "$output_dir"
    mkdir -p "$output_dir"
    docker cp "$container_name:/." "$output_dir/"
    docker rm "$container_name"
    
    echo "[✓] $name installed to $output_dir/"
    echo ""
}

# llama.cpp
build_backend "llama" "$BUILD_TYPE" "$BACKENDS_DIR/llama/Dockerfile" \
    --build-arg BUILD_TYPE="$BUILD_TYPE"

# whisper.cpp
build_backend "whisper" "$BUILD_TYPE" "$BACKENDS_DIR/whisper/Dockerfile" \
    --build-arg BUILD_TYPE="$BUILD_TYPE"

# piper
build_backend "piper" "$BUILD_TYPE" "$BACKENDS_DIR/piper/Dockerfile" \
    --build-arg BUILD_TYPE="$BUILD_TYPE"

echo "[✓] All backends installed successfully."
