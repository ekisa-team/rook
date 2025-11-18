# syntax=docker/dockerfile:1

ARG BUILD_TYPE=cpu
ARG LLAMA_VERSION=b7087
ARG UBUNTU_VERSION=24.04
ARG CUDA_VERSION=13.0.2

# ============================================================================
# Base images
# ============================================================================
FROM ubuntu:${UBUNTU_VERSION} AS base-cpu
FROM nvidia/cuda:${CUDA_VERSION}-devel-ubuntu${UBUNTU_VERSION} AS base-cuda

# ============================================================================
# Build stage: Download and compile llama.cpp
# ============================================================================
FROM base-${BUILD_TYPE} AS builder

ARG BUILD_TYPE
ARG LLAMA_VERSION

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    cmake \
    build-essential \
    curl \
    libcurl4-openssl-dev \
    ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build

RUN curl -fsSL "https://github.com/ggml-org/llama.cpp/archive/refs/tags/${LLAMA_VERSION}.tar.gz" | \
    tar xz --strip-components=1

RUN cmake -B build \
    -DLLAMA_CUDA=$([ "$BUILD_TYPE" = "cuda" ] && echo "ON" || echo "OFF") \
    -DCMAKE_BUILD_TYPE=Release \
    -DBUILD_SHARED_LIBS=OFF \
    -DLLAMA_CURL=ON && \
    cmake --build build --target llama-server -j$(nproc)

# ============================================================================
# Export stage: Collect binary and shared libraries
# ============================================================================
FROM scratch AS export

COPY --from=builder /build/build/bin/llama-server /llama-server

CMD ["/bin/true"]