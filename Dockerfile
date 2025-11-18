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

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o rund ./cmd/rund

# ============================================================================
# Stage 2: Runtime image
# ============================================================================
FROM ubuntu:${UBUNTU_VERSION}

ARG BUILD_TYPE

LABEL org.opencontainers.image.title="rund"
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

RUN useradd -m -u 1000 -s /bin/bash rund

COPY --from=go-builder /build/rund /usr/local/bin/rund

# copy pre-built backend binaries (built outside Docker with install-backends.sh)
COPY bin/ /opt/rund/backends/

COPY jsonschema/rund.v1.schema.json /opt/rund/jsonschema/rund.v1.schema.json


RUN mkdir -p /home/rund/models /home/rund/config && \
    chown -R rund:rund /home/rund /opt/rund

USER rund
WORKDIR /home/rund

EXPOSE 8080 50051

ENTRYPOINT ["/bin/sh", "-c"]
CMD ["rund \
    --config /home/rund/config/rund.yaml \
    --schema /opt/rund/jsonschema/rund.v1.schema.json \
    --llama-bin /opt/rund/backends/llama-${BUILD_TYPE}/llama-server \
    --whisper-bin /opt/rund/backends/whisper-${BUILD_TYPE}/whisper-server \
    --piper-bin /opt/rund/backends/piper-cpu/piper"]