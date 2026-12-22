#!/usr/bin/env bash
# Stop the local dev stack. --wipe also deletes the Postgres volume.
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ "${1:-}" == "--wipe" ]]; then docker compose --profile seed down -v; else docker compose --profile seed down; fi
