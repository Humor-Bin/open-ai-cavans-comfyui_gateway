#!/usr/bin/env bash
set -euo pipefail

root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
output="$root/SOURCE_MANIFEST.sha256"

(
  cd "$root"
  find . -type f \
    ! -path './.git/*' \
    ! -path '*/node_modules/*' \
    ! -path '*/dist/*' \
    ! -path '*/bin/*' \
    ! -path '*/__pycache__/*' \
    ! -name '.env' \
    ! -name '*.log' \
    ! -name '*.pyc' \
    ! -name 'SOURCE_MANIFEST.sha256' \
    -print0 |
    LC_ALL=C sort -z |
    xargs -0 sha256sum
) > "$output"

printf 'manifest=%s entries=%s\n' "$output" "$(wc -l < "$output")"
