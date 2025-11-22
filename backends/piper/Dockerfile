# syntax=docker/dockerfile:1
ARG PYTHON_VERSION=3.13
ARG BUILD_TYPE=cpu

# ============================================================================
# Stage 1: Build standalone executable with shiv
# ============================================================================
FROM python:${PYTHON_VERSION}-slim AS builder

WORKDIR /build

# install shiv and uv
RUN pip install --no-cache-dir shiv uv

# copy application files
COPY backends/piper/server/pyproject.toml backends/piper/server/uv.lock* ./
COPY backends/piper/server/main.py ./

# create a temporary directory for dependencies
RUN mkdir -p site-packages

# install dependencies using uv into site-packages
RUN uv pip install --target site-packages --no-cache -r pyproject.toml

# copy main.py into site-packages
RUN cp main.py site-packages/

# create the shiv executable
# -o: output file
# -e: entry point (module:function)
# -p: python interpreter to use
# --site-packages: directory containing dependencies
# --compressed: compress the zipapp
RUN shiv \
    --site-packages site-packages \
    --compressed \
    -p '/usr/bin/env python3' \
    -e main:main \
    -o piper-server

RUN chmod +x piper-server

RUN ls -lh piper-server

# ============================================================================
# Stage 2: Extract binary
# ============================================================================
FROM scratch AS export

COPY --from=builder /build/piper-server /piper-server

CMD ["/bin/true"]