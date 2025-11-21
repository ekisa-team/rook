# ♖ Rook

[![CI](https://img.shields.io/github/actions/workflow/status/ju4n97/rook/ci.yaml)](https://github.com/ju4n97/rook/actions/workflows/ci.yaml)
[![Release](https://img.shields.io/github/actions/workflow/status/ju4n97/rook/release.yaml?label=release)](https://github.com/ju4n97/rook/actions/workflows/release.yaml)
[![Version](https://img.shields.io/github/v/release/ju4n97/rook?include_prereleases)](https://github.com/ju4n97/rook/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/ju4n97/rook)](https://goreportcard.com/report/github.com/ju4n97/rook)
[![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c)](https://pkg.go.dev/github.com/ju4n97/rook/rook-go)

> [!IMPORTANT]
> In development. Certain parts may not work yet. The API design is driven by production voice assistant use cases I currently have, but built for general-purpose AI applications.

Rook is a small, straightforward runtime that serves local LLMs, speech, and vision models through a single HTTP/gRPC API. Useful for offline voice assistants, on-device chat systems, autonomous agents, CLI tools, background services, and other AI applications that need a simplified abstraction layer over local models.

## Quick start

### CPU

```bash
docker run -d -p 8080:8080 -p 50051:50051 --name rook ghcr.io/ju4n97/rook:latest-cpu
```

### NVIDIA GPU

Requires [NVIDIA Container Toolkit](https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html).

```bash
docker run -d -p 8080:8080 -p 50051:50051 --gpus all --name rook ghcr.io/ju4n97/rook:latest-cuda
```

### Verify installation

```bash
curl http://localhost:8080/health
```

### Custom models & configuration

To use your own models or customize configuration, mount local directories:

```bash
docker run -d \
  -p 8080:8080 \
  -p 50051:50051 \
  -v $(pwd)/rook.yaml:/home/rook/config/rook.yaml \
  -v $(pwd)/models:/home/rook/models \
  --name rook \
  ghcr.io/ju4n97/rook:latest
```

## Configuration

Rook uses a `rook.yaml` file to define models to download and expose. Models are downloaded and cached automatically from the specified source on the first run.

```yaml
# rook.yaml
version: "1"

# Models that rook will fetch and make available locally
models:
    qwen2.5-1.5b-instruct-q4_k_m:
        type: llm
        backend: llama.cpp
        source:
            huggingface:
                repo: Qwen/Qwen2.5-1.5B-Instruct-GGUF
                include: ["qwen2.5-1.5b-instruct-q4_k_m.gguf"]

    whisper-small:
        type: stt
        backend: whisper.cpp
        source:
            huggingface:
                repo: ggerganov/whisper.cpp
                include: ["ggml-small.bin"]
        tags: [multilingual, streaming]

    piper-es-ar-daniela:
        type: tts
        backend: piper
        source:
            huggingface:
                repo: rhasspy/piper-voices
                include: ["es/es_AR/daniela/high/*"]
        tags: [spanish, argentina, high-quality]
```

### Environment variables

| Variable                | Description                       |
| ----------------------- | --------------------------------- |
| `ROK_SERVER_HTTP_HOST`  | HTTP server host                  |
| `ROK_SERVER_GRPC_HOST`  | gRPC server host                  |
| `ROOK_SERVER_HTTP_PORT` | HTTP server port                  |
| `ROOK_SERVER_GRPC_PORT` | gRPC server port                  |
| `ROOK_MODELS_PATH`      | Path to models directory          |
| `ROOK_CONFIG_PATH`      | Path to config file (`rook.yaml`) |

## Examples

Working demos can be found in the [examples](examples) directory.

### HTTP (raw API)

- [http-completion](examples/http-completion): Basic chat completion via cURL
- [http-completion-stream](examples/http-completion-stream): Server-sent events (SSE) streaming chat completion via cURL
- [http-transcription](examples/http-transcription): Speech transcription via cURL
- [http-transcription-verbose](examples/http-transcription-verbose): Speech transcription with verbose output via cURL

### [`rook-go`](https://pkg.go.dev/github.com/ju4n97/rook/rook-go) examples

- [go-sdk-completion](examples/go-sdk-completion): Basic chat completion via `rook-go`
- [go-sdk-completion-stream](examples/go-sdk-completion-stream): Streaming chat completion via `rook-go`
- [go-sdk-transcription](examples/go-sdk-transcription): Speech transcription via `rook-go`

## Supported backends

### LLM

| Backend                                                | Source                                     | License | Runtime   | Status          |
| ------------------------------------------------------ | ------------------------------------------ | ------- | --------- | --------------- |
| [**llama.cpp**](https://github.com/ggml-org/llama.cpp) | [`backends/llamacpp`](./backends/llamacpp) | MIT     | CPU, CUDA | 🟡 Experimental |

### STT

| Backend                                                    | Source                                         | License | Runtime   | Status          |
| ---------------------------------------------------------- | ---------------------------------------------- | ------- | --------- | --------------- |
| [**whisper.cpp**](https://github.com/ggml-org/whisper.cpp) | [`backends/whispercpp`](./backends/whispercpp) | MIT     | CPU, CUDA | 🟡 Experimental |

### TTS

| Backend                                       | Source                               | License | Runtime | Status          |
| --------------------------------------------- | ------------------------------------ | ------- | ------- | --------------- |
| [**Piper**](https://github.com/rhasspy/piper) | [`backends/piper`](./backends/piper) | MIT     | CPU     | 🟡 Experimental |

## Roadmap

Planned backends for future releases:

| Type           | Backend                                                                  | License    | Description                                 | Status     |
| -------------- | ------------------------------------------------------------------------ | ---------- | ------------------------------------------- | ---------- |
| **STT**        | [Vosk](https://github.com/alphacep/vosk-api)                             | Apache 2.0 | Offline speech recognition                  | 🔴 Planned |
| **NLU**        | [Rasa](https://github.com/RasaHQ/rasa)                                   | Apache 2.0 | Intent classification and entity extraction | 🔴 Planned |
| **VAD**        | [Silero VAD](https://github.com/snakers4/silero-vad)                     | MIT        | Voice activity detection                    | 🔴 Planned |
| **TTS**        | [Coqui TTS](https://github.com/coqui-ai/TTS)                             | MPL 2.0    | Neural text-to-speech                       | 🔴 Planned |
| **Vision**     | [ONNX Runtime + OpenCV](https://github.com/microsoft/onnxruntime)        | MIT        | Image processing                            | 🔴 Planned |
| **Vision**     | [Ultralytics YOLO](https://github.com/ultralytics/ultralytics)           | AGPL-3.0   | Object detection                            | 🔴 Planned |
| **Embeddings** | [sentence-transformers](https://github.com/UKPLab/sentence-transformers) | Apache 2.0 | Text embeddings                             | 🔴 Planned |
| **Embeddings** | [nomic-embed-text](https://github.com/nomic-ai/nomic)                    | Apache 2.0 | Dense embeddings                            | 🔴 Planned |

**Status legend:**

- 🟢 Supported: tested, stable, and recommended for production.
- 🟡 Experimental: functional but subject to changes, bugs, or limitations.
- 🟠 Development: active integration with features still under construction.
- 🔴 Planned: intended for future implementation (PRs welcome).

## Local development

### Requirements

- [Go v1.25+](https://go.dev)
- [Docker](https://www.docker.com)
- [Task](https://taskfile.dev)
- [protoc](https://github.com/protocolbuffers/protobuf)

```bash
git clone
cd rook

task install
# Install backends (this may take several minutes the first time)
task install-backends          # CPU
# task install-backends-cuda   # CUDA
task help
```

[Taskfile.yaml](./Taskfile.yaml) is your guide.

## License

[MIT](LICENSE)
