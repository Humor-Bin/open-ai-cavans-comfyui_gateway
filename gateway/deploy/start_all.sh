#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
comfy_root="$root/ComfyUI"
gateway_root="$root/comfyui-gateway"
run_dir="$root/run"
log_dir="$root/logs"

mkdir -p "$run_dir" "$log_dir"

if [[ -f "$gateway_root/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$gateway_root/.env"
  set +a
fi

: "${YINGCE_COMFY_GATEWAY_TOKEN:?YINGCE_COMFY_GATEWAY_TOKEN is required}"

if command -v supervisorctl >/dev/null 2>&1 && [[ -f /etc/supervisor/conf.d/shortdrama-comfyui.conf ]]; then
  supervisorctl reread >/dev/null
  supervisorctl update >/dev/null
  supervisorctl start shortdrama-comfyui shortdrama-comfyui-gateway shortdrama-gateway-backup >/dev/null 2>&1 || true
  for _ in $(seq 1 120); do
    if curl -fsS --max-time 2 http://127.0.0.1:18188/system_stats >/dev/null 2>&1 &&
      curl -fsS --max-time 2 http://127.0.0.1:8188/health >/dev/null 2>&1; then
      echo "ComfyUI and Gateway are running under supervisor"
      exit 0
    fi
    sleep 2
  done
  echo "Supervisor health check failed; see supervisorctl status and $log_dir" >&2
  exit 1
fi

if ! curl -fsS --max-time 2 http://127.0.0.1:18188/system_stats >/dev/null 2>&1; then
  if [[ -f "$run_dir/comfyui.pid" ]] && kill -0 "$(cat "$run_dir/comfyui.pid")" 2>/dev/null; then
    :
  else
    (
      cd "$comfy_root"
      nohup "$comfy_root/.venv/bin/python" main.py \
        --listen 127.0.0.1 \
        --port 18188 \
        --disable-auto-launch \
        >"$log_dir/comfyui.log" 2>&1 &
      echo $! >"$run_dir/comfyui.pid"
    )
  fi
fi

for _ in $(seq 1 120); do
  if curl -fsS --max-time 2 http://127.0.0.1:18188/system_stats >/dev/null 2>&1; then
    break
  fi
  sleep 2
done
curl -fsS --max-time 5 http://127.0.0.1:18188/system_stats >/dev/null

if [[ -f "$run_dir/comfyui-gateway.pid" ]] && kill -0 "$(cat "$run_dir/comfyui-gateway.pid")" 2>/dev/null; then
  :
else
  nohup "$gateway_root/bin/comfyui-gateway" \
    -listen 0.0.0.0:8188 \
    -comfy http://127.0.0.1:18188 \
    -workflows "$gateway_root/workflows" \
    >"$log_dir/comfyui-gateway.log" 2>&1 &
  echo $! >"$run_dir/comfyui-gateway.pid"
fi

for _ in $(seq 1 30); do
  if curl -fsS --max-time 2 http://127.0.0.1:8188/health >/dev/null 2>&1; then
    echo "ComfyUI and Gateway are running"
    exit 0
  fi
  sleep 1
done

echo "Gateway health check failed; see $log_dir/comfyui-gateway.log" >&2
exit 1
