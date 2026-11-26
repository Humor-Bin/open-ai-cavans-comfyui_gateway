#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
comfy_root="$root/ComfyUI"
venv="$comfy_root/.venv"

export DEBIAN_FRONTEND=noninteractive
install -d "$root/tools"
apt-get update
apt-get install -y python3-pip python3-venv ffmpeg rsync curl ca-certificates sox libsox-fmt-all

python3 -m pip install --upgrade uv
if [[ ! -x "$venv/bin/python" ]] || ! "$venv/bin/python" -c 'import sys; raise SystemExit(sys.version_info < (3, 12))'; then
  if [[ -d "$venv" && ! -d "$comfy_root/.venv-py310-failed" ]]; then
    mv "$venv" "$comfy_root/.venv-py310-failed"
  fi
  UV_PYTHON_INSTALL_DIR="$root/tools/python" python3 -m uv venv --python 3.12 "$venv"
fi

if ! "$venv/bin/python" -c 'import sys; raise SystemExit(sys.version_info < (3, 12))'; then
  echo "ComfyUI venv must use Python >= 3.12" >&2
  exit 1
fi

"$venv/bin/python" -m ensurepip --upgrade
"$venv/bin/python" -m pip install --upgrade pip setuptools wheel
"$venv/bin/python" -m pip install \
  --index-url https://download.pytorch.org/whl/cu130 \
  torch==2.9.1+cu130 torchvision==0.24.1+cu130 torchaudio==2.9.1+cu130

# The template package's media-assets-02 subpackage is not available on every
# mirror. It is not required for API execution; the UI remains fully usable.
grep -v '^comfyui-workflow-templates' "$comfy_root/requirements.txt" >"$root/tools/comfy-requirements-no-templates.txt"
"$venv/bin/python" -m pip install -r "$root/tools/comfy-requirements-no-templates.txt"

install -d "$comfy_root/custom_nodes"
if [[ ! -d "$comfy_root/custom_nodes/ComfyUI-Qwen-TTS/.git" ]]; then
  git clone --depth 1 https://github.com/flybirdxx/ComfyUI-Qwen-TTS.git \
    "$comfy_root/custom_nodes/ComfyUI-Qwen-TTS"
fi
"$venv/bin/python" -m pip install -r "$comfy_root/custom_nodes/ComfyUI-Qwen-TTS/requirements.txt"
"$venv/bin/python" -m pip install 'transformers==4.57.3'

"$root/comfyui-gateway/deploy/comfyui-model-links.sh"

if [[ -d "$comfy_root/custom_nodes/ComfyUI-Easy-IndexTTS2" ]]; then
  "$venv/bin/python" -m pip install -r \
    "$comfy_root/custom_nodes/ComfyUI-Easy-IndexTTS2/requirements.txt"
  "$venv/bin/python" -m pip install -r \
    "$root/comfyui-gateway/deploy/requirements-index-tts2.lock.txt"
  "$root/comfyui-gateway/deploy/install-indextts2-assets.sh"
fi

"$venv/bin/python" - <<'PY'
import torch
print(
    "torch", torch.__version__,
    "cuda", torch.version.cuda,
    "available", torch.cuda.is_available(),
    "devices", torch.cuda.device_count(),
)
if torch.cuda.is_available():
    print(torch.cuda.get_device_name(0))
PY
