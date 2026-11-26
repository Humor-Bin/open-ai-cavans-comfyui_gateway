#!/usr/bin/env bash
set -euo pipefail

swap_file="${CANVAS_SWAP_FILE:-/swapfile}"
swap_size="${CANVAS_SWAP_SIZE:-2G}"

if ! swapon --show=NAME --noheadings | grep -qx "$swap_file"; then
  if [[ ! -f "$swap_file" ]]; then
    fallocate -l "$swap_size" "$swap_file"
    chmod 600 "$swap_file"
    mkswap "$swap_file"
  fi
  swapon "$swap_file"
fi

grep -qE "^${swap_file//\//\\/}[[:space:]]" /etc/fstab ||
  printf '%s none swap sw 0 0\n' "$swap_file" >>/etc/fstab

sysctl -w vm.swappiness=10 >/dev/null
grep -q '^vm.swappiness=' /etc/sysctl.conf ||
  printf 'vm.swappiness=10\n' >>/etc/sysctl.conf

install -d -m 700 /shortdrama/data/backend /shortdrama/data/postgres /shortdrama/data/redis /shortdrama/data/web
install -d -m 700 /shortdrama/backups
chown -R 100:101 /shortdrama/data/backend
chown -R 70:70 /shortdrama/data/postgres
chown -R 101:101 /shortdrama/data/web

echo "orchestration node prepared"
