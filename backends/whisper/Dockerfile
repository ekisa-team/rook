# syntax=docker/dockerfile:1
ARG BUILD_TYPE=cpu
ARG WHISPER_VERSION=v1.8.2
ARG UBUNTU_VERSION=24.04
ARG CUDA_VERSION=13.0.2

FROM ubuntu:${UBUNTU_VERSION} AS base-cpu
FROM nvidia/cuda:${CUDA_VERSION}-devel-ubuntu${UBUNTU_VERSION} AS base-cuda

# ============================================================================
# Stage 1: Download and compile whisper.cpp
# ============================================================================
FROM base-${BUILD_TYPE} AS builder
ARG BUILD_TYPE
ARG WHISPER_VERSION

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    cmake \
    build-essential \
    curl \
    ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build

RUN curl -fsSL "https://github.com/ggerganov/whisper.cpp/archive/refs/tags/${WHISPER_VERSION}.tar.gz" | \
    tar xz --strip-components=1

RUN cmake -B build \
    -DGGML_CUDA=$([ "$BUILD_TYPE" = "cuda" ] && echo "ON" || echo "OFF") \
    -DCMAKE_BUILD_TYPE=Release \
    -DBUILD_SHARED_LIBS=OFF && \
    cmake --build build --target whisper-server -j$(nproc)

# ============================================================================
# Stage 2: Collect binary and shared libraries
# ============================================================================
FROM scratch AS export

COPY --from=builder /build/build/bin/whisper-server /whisper-server

CMD ["/bin/true"]