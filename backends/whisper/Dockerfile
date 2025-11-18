# syntax=docker/dockerfile:1

ARG BUILD_TYPE=cpu

FROM nvidia/cuda:12.0-devel-ubuntu22.04 AS builder-cuda
FROM ubuntu:22.04 AS builder-cpu

FROM builder-${BUILD_TYPE} AS builder
ARG BUILD_TYPE=cpu
ARG WHISPER_VERSION=v1.7.3

RUN apt-get update && apt-get install -y \
    git cmake build-essential curl && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build
RUN curl -L https://github.com/ggml-org/whisper.cpp/archive/refs/tags/${WHISPER_VERSION}.tar.gz | tar xz

WORKDIR /build/whisper.cpp-${WHISPER_VERSION#v}

RUN if [ "$BUILD_TYPE" = "cuda" ]; then \
    cmake -B build -DWHISPER_CUDA=ON -DCMAKE_BUILD_TYPE=Release; \
    else \
    cmake -B build -DWHISPER_CUDA=OFF -DCMAKE_BUILD_TYPE=Release; \
    fi

RUN cmake --build build --target whisper-server -j$(nproc)

FROM ubuntu:22.04
ARG BUILD_TYPE=cpu

COPY --from=builder /build/whisper.cpp-*/build/bin/whisper-server /whisper-server

RUN if [ "$BUILD_TYPE" = "cuda" ]; then \
    apt-get update && \
    apt-get install -y --no-install-recommends cuda-cudart-12-0 && \
    rm -rf /var/lib/apt/lists/*; \
    fi

ENTRYPOINT ["/whisper-server"]