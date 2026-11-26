#!/usr/bin/env bash
set -euo pipefail

root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
platform="${PLATFORM_BASE_URL:?PLATFORM_BASE_URL is required}"
gateway="${GATEWAY_URL:?GATEWAY_URL is required}"
token="${GATEWAY_TOKEN:?GATEWAY_TOKEN is required}"
cookie_file="${PLATFORM_COOKIE_FILE:-}"

curl_args=()
if [[ -n "$cookie_file" ]]; then
  curl_args=(-b "$cookie_file")
fi

curl --noproxy '*' -fsS "$platform/api/model-catalog" |
  jq '.' > "$root/contracts/platform-model-catalog.json"

curl --noproxy '*' -fsS \
  -H "Authorization: Bearer $token" \
  "$gateway/v1/catalog" |
  jq '.' > "$root/contracts/gateway-catalog.json"

if [[ -n "$cookie_file" ]]; then
  curl --noproxy '*' -fsS "${curl_args[@]}" \
    "$platform/api/plugins/catalog?scope=admin.system-channel&capability=video" |
    jq '.' > "$root/contracts/plugin-video-catalog.json"
fi

"$root/scripts/audit-contracts.py" \
  "$root/contracts/platform-model-catalog.json" \
  "$root/contracts/gateway-catalog.json"
