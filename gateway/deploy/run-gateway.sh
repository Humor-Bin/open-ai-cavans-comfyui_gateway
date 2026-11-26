#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
gateway_root="$root/comfyui-gateway"

set -a
# shellcheck disable=SC1091
source "$gateway_root/.env"
set +a

: "${YINGCE_COMFY_GATEWAY_TOKEN:?YINGCE_COMFY_GATEWAY_TOKEN is required}"

exec "$gateway_root/bin/comfyui-gateway" \
  -listen "${YINGCE_COMFY_GATEWAY_ADDR:-0.0.0.0:8188}" \
  -comfy "${YINGCE_COMFY_URL:-http://127.0.0.1:18188}" \
  -workflows "${YINGCE_COMFY_WORKFLOWS:-$gateway_root/workflows}"
