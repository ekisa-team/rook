#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKENDS_DIR="$ROOT/backends"
BACKEND_ARTIFACTS_DIR="$ROOT/.rund/backends"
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
        -t "rund-backend:$name-$build_type" \
        "$ROOT"
    
    # extract the binary
    local container_name="rund-extract-$name-$$"
    docker create --name "$container_name" "rund-backend:$name-$build_type"
    
    local output_dir="$BACKEND_ARTIFACTS_DIR/$name-$build_type"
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

# piper (CPU only)
build_backend "piper" "cpu" "$BACKENDS_DIR/piper/Dockerfile" \
    --build-arg PIPER_VERSION="2023.11.14-2"

echo "[✓] All backends installed successfully."
