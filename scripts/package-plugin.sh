#!/usr/bin/env bash
set -euo pipefail

root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
plugin="$root/gateway/integrations/yingce-comfyui-gateway"

node --test "$plugin/contract.test.mjs"
(
  cd "$plugin"
  ./build.sh
)
cp "$root/gateway/dist/yingce-comfyui-gateway.yingce-plugin" \
  "$root/release/yingce-comfyui-gateway.yingce-plugin"
sha256sum "$root/release/yingce-comfyui-gateway.yingce-plugin"
