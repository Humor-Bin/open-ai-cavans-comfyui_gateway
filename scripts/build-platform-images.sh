#!/usr/bin/env bash
set -euo pipefail

root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
backend_tag="${BACKEND_TAG:-yingce-local/backend:dev}"
web_tag="${WEB_TAG:-yingce-local/web:dev}"

docker build -t "$backend_tag" -f "$root/platform/backend/Dockerfile" "$root/platform/backend"
docker build -t "$web_tag" "$root/platform"

printf 'backend=%s\nweb=%s\n' "$backend_tag" "$web_tag"
