"""
Piper TTS FastAPI Server

A production-ready text-to-speech API server using Piper TTS.
Provides both complete WAV file generation and real-time audio streaming.

Usage:
    python main.py
    # or with custom settings:
    python main.py --host 0.0.0.0 --port 8000
"""

import io
import struct
import wave
from pathlib import Path
from typing import Annotated

from fastapi import FastAPI, HTTPException, Response
from fastapi.responses import StreamingResponse
from piper import PiperVoice, SynthesisConfig
from pydantic import BaseModel, Field
import structlog

log = structlog.get_logger()

app = FastAPI(
    title="Piper TTS API",
    description="Text-to-speech synthesis using Piper",
    version="1.0.0",
)

_MODEL_CACHE: dict[tuple[str, bool], PiperVoice] = {}


class SynthesisRequest(BaseModel):
    """Request parameters for text-to-speech synthesis."""

    model_config = {
        "json_schema_extra": {
            "example": {
                "text": "Hello, this is a test of the Piper text to speech system.",
                "model_path": "/models/en_US-lessac-medium.onnx",
                "use_cuda": False,
                "volume": 1.0,
            }
        }
    }

    text: Annotated[str, Field(min_length=1, description="Text to synthesize")]
    model_path: Annotated[str, Field(description="Path to Piper model file (.onnx)")]
    use_cuda: Annotated[
        bool, Field(default=False, description="Enable GPU acceleration")
    ]
    volume: Annotated[
        float, Field(default=1.0, ge=0.0, le=2.0, description="Output volume")
    ]
    length_scale: Annotated[
        float,
        Field(default=1.0, ge=0.1, le=2.0, description="Speech speed (lower = faster)"),
    ]
    noise_scale: Annotated[
        float, Field(default=0.5, ge=0.0, le=1.0, description="Variability in speech")
    ]
    noise_w_scale: Annotated[
        float,
        Field(default=0.96, ge=0.0, le=1.0, description="Phoneme duration variability"),
    ]
    normalize_audio: Annotated[
        bool, Field(default=True, description="Normalize audio amplitude")
    ]

    model_config = {
        "json_schema_extra": {
            "example": {
                "text": "Hello, this is a test of the Piper text to speech system.",
                "model_path": "/models/en_US-lessac-medium.onnx",
                "use_cuda": False,
                "volume": 1.0,
            }
        }
    }


def get_voice(model_path: str, use_cuda: bool) -> PiperVoice:
    """Load or retrieve a cached Piper voice model."""
    cache_key = (model_path, use_cuda)

    if cache_key not in _MODEL_CACHE:
        path = Path(model_path)
        if not path.exists():
            raise HTTPException(
                status_code=404, detail=f"Model not found: {model_path}"
            )

        log.info("loading_model", path=model_path, cuda=use_cuda)
        _MODEL_CACHE[cache_key] = PiperVoice.load(model_path, use_cuda=use_cuda)

    return _MODEL_CACHE[cache_key]


def create_synthesis_config(req: SynthesisRequest) -> SynthesisConfig:
    """Create Piper synthesis configuration from request parameters."""
    return SynthesisConfig(
        volume=req.volume,
        length_scale=req.length_scale,
        noise_scale=req.noise_scale,
        noise_w_scale=req.noise_w_scale,
        normalize_audio=req.normalize_audio,
    )


def create_wav_header(sample_rate: int, channels: int, sample_width: int) -> bytes:
    """
    Generate a WAV file header for streaming audio.

    Uses infinite size markers (0xFFFFFFFF) to enable immediate playback
    without knowing the total audio length upfront.
    """
    byte_rate = sample_rate * channels * sample_width
    block_align = channels * sample_width
    bits_per_sample = sample_width * 8

    return (
        b"RIFF"
        + b"\xff\xff\xff\xff"  # Chunk size: infinite
        + b"WAVE"
        + b"fmt "
        + struct.pack(
            "<IHHIIHH",
            16,
            1,
            channels,
            sample_rate,
            byte_rate,
            block_align,
            bits_per_sample,
        )
        + b"data"
        + b"\xff\xff\xff\xff"  # Data size: infinite
    )


@app.post(
    "/synthesize",
    response_class=Response,
    summary="Generate complete WAV file",
    responses={
        200: {"content": {"audio/wav": {}}, "description": "Complete WAV audio file"},
        404: {"description": "Model file not found"},
    },
)
def synthesize_wav(req: SynthesisRequest) -> Response:
    """
    Synthesize text to speech and return a complete WAV file.

    Useful for:
    - Downloading audio files
    - Batch processing
    - When file size information is needed

    For real-time playback, use `/synthesize/stream` instead.
    """
    voice = get_voice(req.model_path, req.use_cuda)
    config = create_synthesis_config(req)

    buffer = io.BytesIO()
    with wave.open(buffer, "wb") as wav_file:
        voice.synthesize_wav(req.text, wav_file, syn_config=config)

    buffer.seek(0)
    return Response(content=buffer.read(), media_type="audio/wav")


@app.post(
    "/synthesize/stream",
    response_class=StreamingResponse,
    summary="Stream audio in real-time",
    responses={
        200: {"content": {"audio/wav": {}}, "description": "Streaming WAV audio"},
        404: {"description": "Model file not found"},
    },
)
def synthesize_stream(req: SynthesisRequest) -> StreamingResponse:
    """
    Synthesize text to speech with ultra-low-latency streaming.

    Audio chunks are sent immediately as they're synthesized, with a proper
    WAV header for instant playback compatibility.

    Useful for:
    - Interactive applications
    - Real-time speech synthesis
    - Minimal time-to-first-byte requirements
    """
    voice = get_voice(req.model_path, req.use_cuda)
    config = create_synthesis_config(req)

    def generate():
        """Generate audio chunks with immediate streaming."""
        stream = voice.synthesize(req.text, syn_config=config)
        stream_iter = iter(stream)

        # get first chunk to determine audio properties
        first_chunk = next(stream_iter, None)
        if not first_chunk:
            return

        # yield WAV header immediately
        yield create_wav_header(
            first_chunk.sample_rate,
            first_chunk.sample_channels,
            first_chunk.sample_width,
        )

        # stream raw PCM data as it's generated
        yield first_chunk.audio_int16_bytes
        for chunk in stream_iter:
            yield chunk.audio_int16_bytes

    return StreamingResponse(generate(), media_type="audio/wav")


@app.get("/health", summary="Health check")
def health_check() -> dict[str, str]:
    """Check if the service is running."""
    return {"status": "healthy"}


if __name__ == "__main__":
    import uvicorn
    import argparse

    parser = argparse.ArgumentParser(description="Piper TTS API Server")
    parser.add_argument("--host", default="0.0.0.0", help="Host to bind to")
    parser.add_argument("--port", type=int, default=8000, help="Port to bind to")
    parser.add_argument("--reload", action="store_true", help="Enable auto-reload")
    args = parser.parse_args()

    uvicorn.run(
        "main:app",
        host=args.host,
        port=args.port,
        reload=args.reload,
        log_level="info",
    )
