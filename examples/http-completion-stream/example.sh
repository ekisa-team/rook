#!/usr/bin/env bash
set -euo pipefail

# Streaming chat completion using Server-Sent Events.
# Sends the same request structure but receives incremental tokens as they’re generated.
# Ideal for interactive UIs, CLI tools, or anything that wants partial output immediately.

API_URL="http://localhost:8080/v1/chat/completions/stream"

curl -N -sS -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -d '{
    "model": "qwen2.5-1.5b-instruct-q4_k_m",
    "messages": [
      { "role": "system", "content": "You are a helpful assistant." },
      { "role": "user", "content": "Count from 1 to 10 in Spanish in list format." }
    ],
    "parameters": {
      "temperature": 0.2     
    }
  }'