# syntax=docker/dockerfile:1
ARG PIPER_VERSION=2023.11.14-2
ARG UBUNTU_VERSION=24.04

# ============================================================================
# Stage 1: Fetch pre-built piper release
# ============================================================================
FROM ubuntu:${UBUNTU_VERSION} AS downloader
ARG PIPER_VERSION

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    curl \
    ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /download

RUN curl -fsSL "https://github.com/rhasspy/piper/releases/download/${PIPER_VERSION}/piper_linux_x86_64.tar.gz" | \
    tar xz --strip-components=1

# ============================================================================
# Stage 2: Collect all piper binaries and dependencies
# ============================================================================
FROM scratch AS export

# copy all piper files (binary + shared libraries + data)
COPY --from=downloader /download/ /

CMD ["/bin/true"]