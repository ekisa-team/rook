#!/usr/bin/env bash
set -euo pipefail

echo "[+] Pruning cache..."
go clean -cache -modcache -testcache
echo "[+] Cache pruned successfully."