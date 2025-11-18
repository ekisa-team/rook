<pre>
██████╗ ██╗   ██╗███╗   ██╗██████╗
██╔══██╗██║   ██║████╗  ██║██╔══██╗
██████╔╝██║   ██║██╔██╗ ██║██║  ██║
██╔══██╗██║   ██║██║╚██╗██║██║  ██║
██║  ██║╚██████╔╝██║ ╚████║██████╔╝
╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═══╝╚═════╝
</pre>

[![CI](https://img.shields.io/github/actions/workflow/status/ju4n97/rund/ci.yaml?style=plastic)](https://github.com/ju4n97/rund/actions/workflows/ci.yaml)
![Release](https://img.shields.io/github/actions/workflow/status/ju4n97/rund/release.yaml?label=release&style=plastic)
![Version](https://img.shields.io/github/v/release/ju4n97/rund?include_prereleases&style=plastic)
[![Go Report Card](https://goreportcard.com/badge/github.com/ju4n97/rund?style=plastic)](https://goreportcard.com/report/github.com/ju4n97/rund)
[![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?style=plastic)](https://pkg.go.dev/github.com/ju4n97/rund/rund-go)

> [!IMPORTANT]
> In development. Certain parts may not work yet. The API design is driven by production voice assistant use cases I currently have, but built for general-purpose AI applications.

`rund` is a small, straightforward runtime that serves local LLMs, speech, and vision models through a single HTTP/gRPC API. Useful for offline voice assistants, on-device chat systems, autonomous agents, CLI tools, background services, and other AI applications that need a simplified abstraction layer over local models.

## Quick start

### CPU

```bash
docker run -d \
  -p 8080:8080 \    # HTTP API
  -p 50051:50051 \  # gRPC API
  --name rund \
  ghcr.io/ju4n97/rund:latest
```

### NVIDIA GPU

Requires [NVIDIA Container Toolkit](https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html).

```bash
docker run -d \
  -p 8080:8080 \
  -p 50051:50051 \
  --gpus all \
  --name rund \
  ghcr.io/ju4n97/rund:cuda
```

### Verify installation

Check that rund is running:

```bash
curl http://localhost:8080/health
```

### Custom models & configuration

To use your own models or customize configuration, mount local directories:

```bash
docker run -d \
  -p 8080:8080 \
  -p 50051:50051 \
  -v $(pwd)/models:/home/rund/models \
  -v $(pwd)/config:/home/rund/config \
  --name rund \
  ghcr.io/ju4n97/rund:latest
```

## Configuration

rund uses a `rund.yaml` file to define which models to download and which services to expose. Models are downloaded automatically from the specified source on the first run.

```yaml
# rund.yaml
version: "1"

# Models that rund will fetch and make available locally
models:
    llama-cpp-qwen2.5-1.5b-instruct:
        type: llm
        backend: llama.cpp
        source:
            huggingface:
                repo: Qwen/Qwen2.5-1.5B-Instruct-GGUF
                include: ["qwen2.5-1.5b-instruct-q4_k_m.gguf"]

    whisper-cpp-small:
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

# Services exposed by rund and the models backing each one
services:
    llm:
        models: [llama-cpp-qwen2.5-1.5b-instruct]
    stt:
        models: [whisper-cpp-small]
    tts:
        models: [piper-es-ar-daniela]
```

### Environment variables

| Variable                 | Description                               |
| ------------------------ | ----------------------------------------- |
| `RUND_ENV`              | Runtime environment (`dev`, `prod`, etc.) |
| `RUND_SERVER_HTTP_PORT` | HTTP server port                          |
| `RUND_SERVER_GRPC_PORT` | gRPC server port                          |
| `RUND_MODELS_PATH`      | Path to models directory                  |
| `RUND_CONFIG_PATH`      | Path to config file (`rund.yaml`)        |

## Examples

Working demos can be found in the [examples](examples) directory.

### Go SDK examples

- [Basic completion](examples/go-basic-completion): Simple LLM inference
- [Streaming response](examples/go-streaming-response): Real-time token streaming
- [Multi-turn conversation](examples/go-multi-turn-conversation) - Stateful chat
- [Speech-to-Text](examples/go-speech-to-text): Audio transcription
- [Text-to-Speech](examples/go-text-to-speech): Audio synthesis
- [Voice assistant pipeline](examples/go-voice-assistant-pipeline): Complete STT -> LLM -> TTS flow

## Supported backends

### 🟡 Experimental

| Type    | Backend                                                 | Source                                       | License | Notes                                     |
| ------- | ------------------------------------------------------- | -------------------------------------------- | ------- | ----------------------------------------- |
| **LLM** | [llama.cpp](https://github.com/ggml-org/llama.cpp)      | [`backends/llamacpp`](backends/llamacpp)     | MIT     | Qwen, Mistral, Llama, Phi, DeepSeek, etc. |
| **STT** | [whisper.cpp](https://github.com/ggerganov/whisper.cpp) | [`backends/whispercpp`](backends/whispercpp) | MIT     | All Whisper variants (tiny to large-v3)   |
| **TTS** | [Piper](https://github.com/rhasspy/piper)               | [`backends/piper`](backends/piper)           | MIT     | 200+ voices across 50+ languages          |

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
cd rund

task install
# Install backends (this may take several minutes the first time)
task install-backends          # CPU
# task install-backends-cuda   # CUDA
task help
```

[Taskfile.yaml](./Taskfile.yaml) is your guide.

## License

[MIT](LICENSE)
