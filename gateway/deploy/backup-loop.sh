#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
interval="${BACKUP_INTERVAL_SECONDS:-86400}"

while true; do
  if ! "$root/comfyui-gateway/deploy/backup-gateway.sh" >>"$root/logs/gateway-backup.log" 2>&1; then
    echo "$(date -Iseconds) gateway backup failed" >>"$root/logs/gateway-backup.log"
  fi
  sleep "$interval"
done
