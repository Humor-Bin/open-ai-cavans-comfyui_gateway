#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
backup_dir="${BACKUP_DIR:-$root/backups}"
keep_days="${KEEP_DAYS:-14}"
stamp="$(date +%Y%m%d-%H%M%S)"
target="$backup_dir/comfyui-gateway-$stamp.tar.gz"
temporary="$target.tmp"

install -d -m 700 "$backup_dir"
umask 077
trap 'rm -f "$temporary"' EXIT

tar -czf "$temporary" \
  -C "$root" \
  comfyui-gateway/.env \
  comfyui-gateway/bin \
  comfyui-gateway/cmd \
  comfyui-gateway/internal \
  comfyui-gateway/docs \
  comfyui-gateway/Dockerfile \
  comfyui-gateway/Makefile \
  comfyui-gateway/README.md \
  comfyui-gateway/VERSION \
  comfyui-gateway/go.mod \
  comfyui-gateway/workflows \
  comfyui-gateway/deploy
mv "$temporary" "$target"
chmod 600 "$target"
sha256sum "$target" >"$target.sha256"
chmod 600 "$target.sha256"

find "$backup_dir" -maxdepth 1 -type f -name 'comfyui-gateway-*.tar.gz' -mtime +"$keep_days" -delete
find "$backup_dir" -maxdepth 1 -type f -name 'comfyui-gateway-*.tar.gz.sha256' -mtime +"$keep_days" -delete

echo "$target"
