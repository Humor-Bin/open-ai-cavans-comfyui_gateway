#!/usr/bin/env bash
set -euo pipefail

comfy_root="${COMFYUI_ROOT:-/shortdrama/ComfyUI}"
model_root="${COMFYUI_MODEL_ROOT:-/model}"

link_file() {
  local source="$1"
  local target="$2"
  if [[ ! -f "$source" ]]; then
    echo "missing model file: $source" >&2
    return 1
  fi
  mkdir -p "$(dirname "$target")"
  ln -sfn "$source" "$target"
}

ensure_official_film_model() {
  local target="$1"
  local expected_sha256="f226e51375dc839d4b40e5c3d63da560dd1ea1c962364ec78f5adf2d05db05c0"
  local url="https://huggingface.co/Comfy-Org/frame_interpolation/resolve/main/frame_interpolation/film_net_fp16.safetensors"
  if [[ -f "$target" && "$(sha256sum "$target" | awk '{print $1}')" == "$expected_sha256" ]]; then
    return
  fi
  mkdir -p "$(dirname "$target")"
  local temporary="${target}.part"
  curl -fL --retry 3 --connect-timeout 20 --max-time 900 -o "$temporary" "$url"
  if [[ "$(sha256sum "$temporary" | awk '{print $1}')" != "$expected_sha256" ]]; then
    rm -f "$temporary"
    echo "checksum mismatch for official FILM model" >&2
    return 1
  fi
  mv "$temporary" "$target"
}

link_dir() {
  local source="$1"
  local target="$2"
  if [[ ! -d "$source" ]]; then
    echo "missing model directory: $source" >&2
    return 1
  fi
  mkdir -p "$(dirname "$target")"
  ln -sfn "$source" "$target"
}

models="$comfy_root/models"

link_dir \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image_ComfyUI/split_files/diffusion_models" \
  "$models/diffusion_models/Qwen-Image_ComfyUI"
link_dir \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image-Edit_ComfyUI/split_files/diffusion_models" \
  "$models/diffusion_models/Qwen-Image-Edit_ComfyUI"
link_file \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image_ComfyUI/split_files/text_encoders/qwen_2.5_vl_7b_fp8_scaled.safetensors" \
  "$models/text_encoders/qwen_2.5_vl_7b_fp8_scaled.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image_ComfyUI/split_files/vae/qwen_image_vae.safetensors" \
  "$models/vae/qwen_image_vae.safetensors"
link_dir \
  "$model_root/HuggingFace/lightx2v/Qwen-Image-Lightning" \
  "$models/loras/Qwen-Image-Lightning"
link_dir \
  "$model_root/ModelScope/lightx2v/Qwen-Image-Edit-2511-Lightning" \
  "$models/loras/Qwen-Image-Edit-2511-Lightning"

link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/diffusion_models/minimax_h3_fl2va_pruned_int8_convrot.safetensors" \
  "$models/diffusion_models/minimax_h3_fl2va_pruned_int8_convrot.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/diffusion_models/minimax_h3_ref2va_pruned_int8_convrot.safetensors" \
  "$models/diffusion_models/minimax_h3_ref2va_pruned_int8_convrot.safetensors"
link_file \
  "$model_root/comfyui/models/text_encoders/qwen3vl_32b_minimax_h3_int4_convrot.safetensors" \
  "$models/text_encoders/qwen3vl_32b_minimax_h3_int4_convrot.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/vae/minimax_h3_video_vae_fp16.safetensors" \
  "$models/vae/minimax_h3_video_vae_fp16.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/vae/minimax_h3_audio_vae_fp32.safetensors" \
  "$models/vae/minimax_h3_audio_vae_fp32.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/loras/minimax_h3_fl2v_turbo_8step_v1.0_comfyui_bf16.safetensors" \
  "$models/loras/minimax/minimax_h3_fl2v_turbo_8step_v1.0_comfyui_bf16.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/loras/minimax_h3_ref2v_turbo_4step_v0.1_comfyui_bf16.safetensors" \
  "$models/loras/minimax/minimax_h3_ref2v_turbo_4step_v0.1_comfyui_bf16.safetensors"
link_file \
  "$model_root/HuggingFace/Winnougan/Cobijada_Minimax-H3_Hybrid_Pruned_ComfyUI/Cobijada_H3_Hybrid_Uncensored_pruned_hybrid_int8_convrot_pruned.safetensors" \
  "$models/diffusion_models/Cobijada_H3_Hybrid_Uncensored_pruned_hybrid_int8_convrot_pruned.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/MiniMax-H3/text_encoders/qwen3vl_32b_minimax_h3_nvfp4_awq.safetensors" \
  "$models/text_encoders/qwen3vl_32b_minimax_h3_nvfp4_awq.safetensors"
link_file \
  "$model_root/ModelScope/lightx2v/Minimax-h3-Turbo/minimax_h3_ref2v_turbo_8step_v1.0_768p_comfyui_bf16.safetensors" \
  "$models/loras/minimax/minimax_h3_ref2v_turbo_8step_v1.0_768p_comfyui_bf16.safetensors"
link_file \
  "$model_root/comfyui/models/loras/minimax/电影感H3-loraV1.0正式版.safetensors" \
  "$models/loras/minimax/电影感H3-loraV1.0正式版.safetensors"
link_file \
  "$model_root/HuggingFace/LBH-123-AI/Minimax_h3_latent_Upscaler/minimax_h3_latent_upscaler_3d_fp16.safetensors" \
  "$models/latent_upscale_models/minimax_h3_latent_upscaler_3d_fp16.safetensors"

link_file \
  "$model_root/comfyui/models/checkpoints/sd_xl_base_1.0.safetensors" \
  "$models/checkpoints/SDXL/sd_xl_base_1.0.safetensors"
link_file \
  "$model_root/comfyui/models/unet/flux1-schnell.sft" \
  "$models/unet/flux1-schnell.sft"
link_file \
  "$model_root/comfyui/models/unet/flux1-dev.sft" \
  "$models/unet/flux1-dev.sft"
link_file \
  "$model_root/comfyui/models/clip/clip_l.safetensors" \
  "$models/clip/clip_l.safetensors"
link_file \
  "$model_root/comfyui/models/clip/t5xxl_fp8_e4m3fn.safetensors" \
  "$models/clip/t5xxl_fp8_e4m3fn.safetensors"
link_file \
  "$model_root/comfyui/models/vae/ae.sft" \
  "$models/vae/ae.sft"

link_file \
  "$model_root/comfyui/models/checkpoints/juggernautXL_juggernautX.safetensors" \
  "$models/checkpoints/SDXL/juggernautXL_juggernautX.safetensors"

link_file \
  "$model_root/comfyui/models/diffusion_models/Zimage/Z-Image-Turbo_FP8.safetensors" \
  "$models/diffusion_models/Zimage/Z-Image-Turbo_FP8.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/z_image_turbo/split_files/text_encoders/qwen_3_4b.safetensors" \
  "$models/text_encoders/z_image/qwen_3_4b.safetensors"
link_file \
  "$model_root/comfyui/models/vae/z_image_vae.safetensors" \
  "$models/vae/z_image_vae.safetensors"

link_file \
  "$model_root/comfyui/models/diffusion_models/krea2/Krea2_Remix_RealCosplay_turbo_fp8_v1.safetensors" \
  "$models/diffusion_models/krea2/Krea2_Remix_RealCosplay_turbo_fp8_v1.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/Krea-2/text_encoders/qwen3vl_4b_fp8_scaled.safetensors" \
  "$models/text_encoders/krea2/qwen3vl_4b_fp8_scaled.safetensors"
link_file \
  "$model_root/comfyui/models/diffusion_models/krea2/moodyAmateurMixKrea2_4RawStudioShot_int8.safetensors" \
  "$models/diffusion_models/krea2/moodyAmateurMixKrea2_4RawStudioShot_int8.safetensors"

link_file \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image-2.1/diffusion_models/qwen_image_2.1_int8_convrot.safetensors" \
  "$models/diffusion_models/Qwen/qwen_image_2.1_int8_convrot.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image-2.1/text_encoders/qwen3vl_8b_int8_convrot.safetensors" \
  "$models/text_encoders/qwen3vl_8b_int8_convrot.safetensors"
link_file \
  "$model_root/ModelScope/Comfy-Org/Qwen-Image-2.1/vae/qwen_image_2.1_vae_bf16.safetensors" \
  "$models/vae/qwen_image_2.1_vae_bf16.safetensors"

link_file \
  "$model_root/HuggingFace/uwg/upscaler/ESRGAN/OmniSR_X4_DIV2K.safetensors" \
  "$models/upscale_models/OmniSR_X4_DIV2K.safetensors"
ensure_official_film_model "$models/frame_interpolation/film_net_fp16.safetensors"

link_file \
  "$model_root/comfyui/models/loras/Qwen/Kook_Qwen_V3极致真实.safetensors" \
  "$models/loras/Qwen/Kook_Qwen_V3极致真实.safetensors"
link_file \
  "$model_root/comfyui/models/loras/Zimage/Zimage真实皮肤(0.4-1.0)skintexturePhotorealisticstylev4.5.safetensors" \
  "$models/loras/Zimage/Zimage真实皮肤(0.4-1.0)skintexturePhotorealisticstylev4.5.safetensors"

link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.1_ComfyUI_repackaged/split_files/diffusion_models/wan2.1_i2v_480p_14B_fp8_e4m3fn.safetensors" \
  "$models/diffusion_models/wan2.1/wan2.1_i2v_480p_14B_fp8_e4m3fn.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.1_ComfyUI_repackaged/split_files/diffusion_models/wan2.1_t2v_1.3B_fp16.safetensors" \
  "$models/diffusion_models/wan2.1/wan2.1_t2v_1.3B_fp16.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/text_encoders/umt5_xxl_fp8_e4m3fn_scaled.safetensors" \
  "$models/text_encoders/umt5_xxl_fp8_e4m3fn_scaled.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/vae/wan_2.1_vae.safetensors" \
  "$models/vae/wan_2.1_vae.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/diffusion_models/wan2.2_t2v_high_noise_14B_fp8_scaled.safetensors" \
  "$models/diffusion_models/wan2.2/wan2.2_t2v_high_noise_14B_fp8_scaled.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/diffusion_models/wan2.2_t2v_low_noise_14B_fp8_scaled.safetensors" \
  "$models/diffusion_models/wan2.2/wan2.2_t2v_low_noise_14B_fp8_scaled.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/diffusion_models/wan2.2_i2v_high_noise_14B_fp8_scaled.safetensors" \
  "$models/diffusion_models/wan2.2/wan2.2_i2v_high_noise_14B_fp8_scaled.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/diffusion_models/wan2.2_i2v_low_noise_14B_fp8_scaled.safetensors" \
  "$models/diffusion_models/wan2.2/wan2.2_i2v_low_noise_14B_fp8_scaled.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/loras/wan2.2_t2v_lightx2v_4steps_lora_v1.1_high_noise.safetensors" \
  "$models/loras/wan2.2/wan2.2_t2v_lightx2v_4steps_lora_v1.1_high_noise.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/loras/wan2.2_t2v_lightx2v_4steps_lora_v1.1_low_noise.safetensors" \
  "$models/loras/wan2.2/wan2.2_t2v_lightx2v_4steps_lora_v1.1_low_noise.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/loras/wan2.2_i2v_lightx2v_4steps_lora_v1_high_noise.safetensors" \
  "$models/loras/wan2.2/wan2.2_i2v_lightx2v_4steps_lora_v1_high_noise.safetensors"
link_file \
  "$model_root/HuggingFace/Comfy-Org/Wan_2.2_ComfyUI_Repackaged/split_files/loras/wan2.2_i2v_lightx2v_4steps_lora_v1_low_noise.safetensors" \
  "$models/loras/wan2.2/wan2.2_i2v_lightx2v_4steps_lora_v1_low_noise.safetensors"

link_dir \
  "$model_root/ModelScope/Qwen/Qwen3-TTS-12Hz-1.7B-VoiceDesign" \
  "$models/qwen-tts/Qwen3-TTS-12Hz-1.7B-VoiceDesign"
link_dir \
  "$model_root/comfyui/models/Qwen3-TTS-Models/Qwen3-TTS-12Hz-1.7B-CustomVoice" \
  "$models/qwen-tts/Qwen3-TTS-12Hz-1.7B-CustomVoice"
if [[ -d "$model_root/ModelScope/Qwen/Qwen3-TTS-Tokenizer-12Hz" ]]; then
  link_dir \
    "$model_root/ModelScope/Qwen/Qwen3-TTS-Tokenizer-12Hz" \
    "$models/qwen-tts/Qwen3-TTS-Tokenizer-12Hz"
fi

echo "ComfyUI model links are ready under $models"
