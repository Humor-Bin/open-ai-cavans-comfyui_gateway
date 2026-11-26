#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
set -a
# shellcheck disable=SC1091
source "$root/comfyui-gateway/.env"
set +a

curl -fsS --max-time 5 http://127.0.0.1:18188/system_stats >/dev/null
curl -fsS --max-time 5 http://127.0.0.1:8188/health >/dev/null

catalog="$(curl -fsS --max-time 15 \
  -H "Authorization: Bearer ${YINGCE_COMFY_GATEWAY_TOKEN:?missing token}" \
  http://127.0.0.1:8188/v1/catalog)"

python3 - "$catalog" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
if payload.get("preflightError"):
    raise SystemExit(payload["preflightError"])
workflows = payload.get("workflows") or []
bad = [item for item in workflows if not item.get("compatible")]
if not workflows:
    raise SystemExit("Gateway returned no workflows")
if bad:
    raise SystemExit(f"incompatible workflows: {[item.get('id') for item in bad]}")
print(f"healthy: {len(workflows)} compatible workflows")
PY
