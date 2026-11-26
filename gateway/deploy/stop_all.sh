#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
run_dir="$root/run"

if command -v supervisorctl >/dev/null 2>&1 && [[ -f /etc/supervisor/conf.d/shortdrama-comfyui.conf ]]; then
  supervisorctl stop shortdrama-gateway-backup shortdrama-comfyui-gateway shortdrama-comfyui >/dev/null 2>&1 || true
  rm -f "$run_dir/comfyui-gateway.pid" "$run_dir/comfyui.pid"
  echo "Stopped supervisor-managed ComfyUI and Gateway"
  exit 0
fi

stop_pid() {
  local name="$1"
  local pid_file="$run_dir/$name.pid"
  if [[ ! -f "$pid_file" ]]; then
    return
  fi
  local pid
  pid="$(cat "$pid_file")"
  if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
    kill "$pid"
    for _ in $(seq 1 30); do
      kill -0 "$pid" 2>/dev/null || break
      sleep 1
    done
  fi
  rm -f "$pid_file"
}

stop_pid comfyui-gateway
stop_pid comfyui
echo "Stopped ComfyUI and Gateway"
