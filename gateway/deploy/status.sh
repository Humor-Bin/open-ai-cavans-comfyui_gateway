#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
if [[ -f "$root/comfyui-gateway/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$root/comfyui-gateway/.env"
  set +a
fi

printf 'ComfyUI: '
curl -fsS --max-time 3 http://127.0.0.1:18188/system_stats >/dev/null && echo healthy || echo unavailable
printf 'Gateway health: '
curl -fsS --max-time 3 http://127.0.0.1:8188/health >/dev/null && echo healthy || echo unavailable
if command -v supervisorctl >/dev/null 2>&1 && [[ -f /etc/supervisor/conf.d/shortdrama-comfyui.conf ]]; then
  supervisorctl status shortdrama-comfyui shortdrama-comfyui-gateway || true
fi
printf 'Gateway auth: '
if [[ -n "${YINGCE_COMFY_GATEWAY_TOKEN:-}" ]]; then
  catalog="$(curl -fsS --max-time 10 \
    -H "Authorization: Bearer $YINGCE_COMFY_GATEWAY_TOKEN" \
    http://127.0.0.1:8188/v1/catalog)" || {
    echo failed
    exit 1
  }
  python3 - "$catalog" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
workflows = payload.get("workflows") or []
bad = [item for item in workflows if not item.get("compatible")]
print(f"OK ({len(workflows)} workflows, incompatible={len(bad)})")
for item in bad:
    print(
        f"  {item.get('id')}: nodes={item.get('missingNodeClasses') or []} "
        f"models={item.get('missingModels') or []}"
    )
if payload.get("preflightError"):
    print(f"  preflightError={payload['preflightError']}")
    raise SystemExit(1)
raise SystemExit(1 if bad else 0)
PY
else
  echo "token missing"
  exit 1
fi
