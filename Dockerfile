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
COPY rook-api ./rook-api

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o rook ./cmd/rook

# ============================================================================
# Stage 2: Runtime image
# ============================================================================
FROM ubuntu:${UBUNTU_VERSION}
ARG BUILD_TYPE

LABEL org.opencontainers.image.title="rook"
LABEL org.opencontainers.image.description="Unified runtime for AI models (${BUILD_TYPE})"

RUN useradd -m -s /bin/bash rook

COPY --from=go-builder /build/rook /usr/local/bin/rook

# copy pre-built backend binaries (built outside Docker with install-backends.sh)
COPY .rook/backends/ /opt/rook/backends/

COPY rook.default.yaml /home/rook/config/rook.yaml
COPY jsonschema/rook.v1.schema.json /opt/rook/jsonschema/rook.v1.schema.json

RUN mkdir -p /home/rook/models /home/rook/config && \
    chown -R rook:rook /home/rook /opt/rook

USER rook
WORKDIR /home/rook

EXPOSE 8080 50051

ENTRYPOINT ["/bin/sh", "-c"]
CMD ["rook \
    --config /home/rook/config/rook.yaml \
    --schema /opt/rook/jsonschema/rook.v1.schema.json \
    --llama-server-bin /opt/rook/backends/llama-${BUILD_TYPE}/llama-server \
    --whisper-server-bin /opt/rook/backends/whisper-${BUILD_TYPE}/whisper-server \
    --piper-server-bin /opt/rook/backends/piper-cpu/piper-server"]