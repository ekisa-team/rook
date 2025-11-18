# syntax=docker/dockerfile:1

ARG BUILD_TYPE=cpu
ARG UBUNTU_VERSION=24.04
ARG GO_VERSION=1.25

# ============================================================================
# Stage 1: Build Go application
# ============================================================================
FROM golang:${GO_VERSION}-alpine AS go-builder

ARG BUILD_TYPE

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o runtd ./cmd/runtd

# ============================================================================
# Stage 2: Runtime image
# ============================================================================
FROM ubuntu:${UBUNTU_VERSION}

ARG BUILD_TYPE

LABEL org.opencontainers.image.title="runtd"
LABEL org.opencontainers.image.description="Unified runtime for AI models (${BUILD_TYPE})"

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ca-certificates \
    libcurl4 && \
    rm -rf /var/lib/apt/lists/*

# install CUDA runtime libraries for CUDA builds
RUN if [ "$BUILD_TYPE" = "cuda" ]; then \
    apt-get update && \
    apt-get install -y --no-install-recommends \
    cuda-cudart-13-0 \
    libcublas-13-0 && \
    rm -rf /var/lib/apt/lists/*; \
    fi

RUN useradd -m -u 1000 -s /bin/bash runtd

COPY --from=go-builder /build/runtd /usr/local/bin/runtd

# copy pre-built backend binaries (built outside Docker with install-backends.sh)
COPY bin/ /opt/runtd/backends/

COPY jsonschema/runtd.v1.schema.json /opt/runtd/jsonschema/runtd.v1.schema.json


RUN mkdir -p /home/runtd/models /home/runtd/config && \
    chown -R runtd:runtd /home/runtd /opt/runtd

USER runtd
WORKDIR /home/runtd

EXPOSE 8080 50051

ENTRYPOINT ["/bin/sh", "-c"]
CMD ["runtd \
    --config /home/runtd/config/runtd.yaml \
    --schema /opt/runtd/jsonschema/runtd.v1.schema.json \
    --llama-bin /opt/runtd/backends/llama-${BUILD_TYPE}/llama-server \
    --whisper-bin /opt/runtd/backends/whisper-${BUILD_TYPE}/whisper-server \
    --piper-bin /opt/runtd/backends/piper-cpu/piper"]