#!/usr/bin/env bash
set -euo pipefail

# Non-streaming chat completion.
# Sends a single POST request and waits for the full response in one payload.
# Useful for batch jobs, server-side logic, or any case where incremental output isn't needed.

API_URL="http://localhost:8080/v1/chat/completions"

curl -sS -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen2.5-1.5b-instruct-q4_k_m",
    "messages": [
      { "role": "system", "content": "You are a helpful assistant." },
      { "role": "user", "content": "Tell me a short, random, useful fact." }
    ],
    "parameters": {
      "temperature": 0.7,
      "max_tokens": 100
    }
  }' | jq .