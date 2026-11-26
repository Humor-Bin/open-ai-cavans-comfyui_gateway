#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
source_config="$root/comfyui-gateway/deploy/supervisord.conf"
target_config="/etc/supervisor/conf.d/shortdrama-comfyui.conf"

if ! command -v supervisorctl >/dev/null 2>&1; then
  echo "supervisorctl is unavailable; use start_all.sh with the nohup fallback" >&2
  exit 1
fi

if [[ ! -f "$target_config" ]]; then
  "$root/comfyui-gateway/deploy/stop_all.sh"
fi

install -d -m 755 /etc/supervisor/conf.d
install -m 644 "$source_config" "$target_config"
supervisorctl reread
supervisorctl update

"$root/comfyui-gateway/deploy/start_all.sh"
echo "supervisor-managed ComfyUI and Gateway are installed"
