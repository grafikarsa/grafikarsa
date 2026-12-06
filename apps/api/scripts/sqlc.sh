#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
api_dir="$(cd "$script_dir/.." && pwd)"

docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$api_dir:/src" \
  -w /src \
  sqlc/sqlc:1.31.1 generate
