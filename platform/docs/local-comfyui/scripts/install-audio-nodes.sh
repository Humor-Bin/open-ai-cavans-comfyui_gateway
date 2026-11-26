#!/usr/bin/env bash
set -euo pipefail

COMFY_ROOT=${COMFY_ROOT:-/root/ComfyUI}
QWEN_TTS_COMMIT=f8f029fab458f7ef09142edd23a6c678856b4850
INDEXTTS_COMMIT=e82998572e0604be9c64f9b91f38dd611f79e4b5

if [[ ! -f "$COMFY_ROOT/main.py" ]]; then
  printf 'ComfyUI root is invalid: %s\n' "$COMFY_ROOT" >&2
  exit 1
fi

detect_python() {
  if [[ -n ${COMFY_PYTHON:-} ]]; then
    printf '%s\n' "$COMFY_PYTHON"
    return
  fi
  local pid
  pid=$(pgrep -f "$COMFY_ROOT/main.py" | head -n 1 || true)
  if [[ -n "$pid" && -e "/proc/$pid/exe" ]]; then
    readlink -f "/proc/$pid/exe"
    return
  fi
  for candidate in "$COMFY_ROOT/venv/bin/python" "$COMFY_ROOT/.venv/bin/python" python3; do
    if [[ "$candidate" == python3 ]] || [[ -x "$candidate" ]]; then
      command -v "$candidate"
      return
    fi
  done
  return 1
}

COMFY_PYTHON=$(detect_python) || {
  printf 'Cannot detect the Python executing ComfyUI. Set COMFY_PYTHON explicitly.\n' >&2
  exit 1
}

command -v git >/dev/null || {
  printf 'git is required. Install git in the instance first.\n' >&2
  exit 1
}

install_node() {
  local name=$1
  local repo=$2
  local commit=$3
  local target="$COMFY_ROOT/custom_nodes/$name"

  if [[ -d "$target/.git" ]]; then
    git -C "$target" fetch origin
  elif [[ -e "$target" ]]; then
    printf 'Refusing to overwrite unmanaged path: %s\n' "$target" >&2
    exit 1
  else
    git clone "$repo" "$target"
  fi
  git -C "$target" checkout --detach "$commit"

  if [[ -f "$target/requirements.txt" ]]; then
    "$COMFY_PYTHON" -m pip install --no-cache-dir -r "$target/requirements.txt"
  fi
}

install_node \
  ComfyUI-Qwen-TTS \
  https://github.com/flybirdxx/ComfyUI-Qwen-TTS.git \
  "$QWEN_TTS_COMMIT"
install_node \
  ComfyUI-Easy-IndexTTS2 \
  https://github.com/yolain/ComfyUI-Easy-IndexTTS2.git \
  "$INDEXTTS_COMMIT"

printf 'Python: %s\n' "$COMFY_PYTHON"
printf 'Installed fixed custom-node commits. Restart ComfyUI, then verify /object_info.\n'
