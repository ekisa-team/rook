#!/usr/bin/env bash
set -euo pipefail

# Verbose transcription returns segments with timestamps.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
AUDIO_FILE="${SCRIPT_DIR}/audio.wav"

API_URL="http://localhost:8080/v1/audio/transcriptions"

curl -sS -X POST "$API_URL" \
  -H "Content-Type: multipart/form-data" \
  -F "file=@${AUDIO_FILE}" \
  -F 'model=whisper-tiny' \
  -F 'parameters={ "language":"en", "response_format":"verbose_json"}' \
  | jq .
