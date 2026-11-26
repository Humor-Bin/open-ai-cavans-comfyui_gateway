#!/usr/bin/env bash
set -euo pipefail

root="${SHORTDRAMA_ROOT:-/shortdrama}"
model_root="${COMFYUI_MODEL_ROOT:-/model}"
models="$root/ComfyUI/models"
target="$models/IndexTTS-2"

install -d "$target" "$target/bigvgan" "$target/semantic_codec"
for name in bpe.model config.yaml feat1.pt feat2.pt gpt.pth s2mel.pth wav2vec2bert_stats.pt qwen0.6bemo4-merge; do
  ln -sfn "$model_root/HuggingFace/IndexTeam/IndexTTS-2/$name" "$target/$name"
done
ln -sfn "$model_root/HuggingFace/facebook/w2v-bert-2.0" "$target/w2v-bert-2.0"
ln -sfn \
  "$model_root/HuggingFace/nvidia/bigvgan_v2_22khz_80band_256x" \
  "$target/bigvgan/bigvgan_v2_22khz_80band_256x"

download_file() {
  local url="$1"
  local output="$2"
  local expected="$3"
  if [[ -s "$output" ]] && [[ "$(sha256sum "$output" | awk '{print $1}')" == "$expected" ]]; then
    return
  fi
  local temporary="$output.tmp"
  curl -fL --retry 3 --max-time 900 -o "$temporary" "$url"
  local actual
  actual="$(sha256sum "$temporary" | awk '{print $1}')"
  if [[ "$actual" != "$expected" ]]; then
    echo "checksum mismatch for $output: $actual" >&2
    return 1
  fi
  mv "$temporary" "$output"
}

download_file \
  "https://huggingface.co/amphion/MaskGCT/resolve/main/semantic_codec/model.safetensors" \
  "$target/semantic_codec/model.safetensors" \
  "ec947271175d8cad75ec37e83aa487e27c97a0f72a303393772da5ffa84bddf2"
download_file \
  "https://huggingface.co/funasr/campplus/resolve/main/campplus_cn_common.bin" \
  "$target/campplus_cn_common.bin" \
  "3388cf5fd3493c9ac9c69851d8e7a8badcfb4f3dc631020c4961371646d5ada8"

echo "IndexTTS2 models are ready under $target"
