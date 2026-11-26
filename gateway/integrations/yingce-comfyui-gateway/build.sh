#!/usr/bin/env bash
set -euo pipefail

root="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
gateway="$(CDPATH= cd -- "$root/../.." && pwd)"
output="$gateway/dist/yingce-comfyui-gateway.yingce-plugin"
temporary="$gateway/dist/.yingce-comfyui-gateway.yingce-plugin.tmp"

mkdir -p "$gateway/dist"
rm -f "$temporary"
(
  cd "$root"
  zip -X -q "$temporary" manifest.json README.md
)
mv "$temporary" "$output"
sha256sum "$output"
