# 官方模型替换矩阵

目标是把 eggs 工作流中的私有命名和量化模型逐步替换为 ComfyUI 官方模板使用的模型。当前 `/object_info`、模型软链接和真实生成结果均已通过独立 Gateway 验收。

> 当前生产模型、候选状态、Task/Resource ID 和 LoRA 合同的权威记录位于独立
> Gateway 仓库的 `docs/production-baseline.md`、`docs/acceptance-results.md` 和
> `docs/lora.md`。本页保留下方模型替换决策和历史实测。

## 替换规则

1. 不直接把 eggs 模型文件名替换为官方文件名。
2. 先确认加载节点类一致：
   - safetensors 扩散模型使用 `UNETLoader`
   - GGUF 使用 `UnetLoaderGGUF`
   - 文本编码器使用 `CLIPLoader`
   - VAE 使用 `VAELoader`
3. 尺寸、步数、CFG、采样器、LoRA 和提示词增强按官方模板重新校准。
4. 官方模型的许可证、量化格式和推理精度必须记录。
5. 每次模型替换都保留原工作流摘要、替换日期和实测结果。

## 当前扩展模型

2026-11-25 的最终生产目录包含 24 个模型：

- 图片 12 个：Qwen Image 五个、FLUX 两个、SDXL 两个、Z-Image 两个、Krea2 一个。
- 视频 9 个：MiniMax H3 五个、Wan 2.1 T2V/I2V、Wan 2.2 T2V/I2V。
- 音频 3 个：Qwen3-TTS VoiceDesign、Serena、Ryan。

候选模型为 `h3-r2v-multimodal` 和 `indextts2-voice-clone`，原因是影策
`v1.8.7.2` 现有插件不能传输它们需要的参考视频或参考音频。

2026-11-23 首批新增的 ComfyUI 核心工作流：

| 工作流 | 模型文件 | 能力 | 实测 |
| --- | --- | --- | --- |
| `sdxl-base-t2i` | `SDXL/sd_xl_base_1.0.safetensors` | 文生图 | 1024×1024，约 23 秒 |
| `flux1-schnell-t2i` | `flux1-schnell-fp8.safetensors` + `clip_l` / `t5xxl_fp8` + `ae.sft` | 文生图 | 1024×1024，约 21 秒 |
| `wan21-t2v` | `wan2.1/wan2.1_t2v_1.3B_fp16.safetensors` | 文生视频 | 480×864、16 fps、5.06 秒 |
| `wan21-i2v` | `wan2.1/wan2.1_i2v_480p_14B_fp8_e4m3fn.safetensors` | 首帧图生视频 | 480×864、16 fps、5.06 秒 |

能力差异：

- SDXL 适合通用图片、角色定妆和风格化画面，30 步，参数生态最完整。
- FLUX.1 Schnell 使用 4 步，适合快速草图和提示词探索，速度与 SDXL 接近。
- 两者当前使用的 CLIP/T5 文本编码器对中文提示词语义稳定性较差。同一 FLUX 工作流使用中文提示词会生成无关场景；改成对应的英文主体、服装、环境、光线和镜头描述后可准确出图。短剧资产生成应先由文本模型把中文导演描述编译为英文提示词。
- Wan 2.1 T2V 1.3B 输出无音轨的 16 fps 视频，适合快速镜头草稿和运动验证。
- Wan 2.1 I2V 14B 以一张首帧驱动，画质和动作能力更高，但单次 5 秒在 RTX 5090 上约 379 秒；不适合作为默认批量档。
- H3 仍是短剧正式链路首选，因为它原生输出 24 fps 音视频，并支持图片、视频和音频多模态参考。

## Qwen Image 2512

当前优云实际可用、且已由 Gateway 真实生成验证的官方模型：

### 文生图

```text
Qwen-Image_ComfyUI/qwen_image_2512_fp8_e4m3fn.safetensors
qwen_2.5_vl_7b_fp8_scaled.safetensors
qwen_image_vae.safetensors
```

可选高精度替代：

```text
Qwen-Image_ComfyUI/qwen_image_2512_bf16.safetensors
qwen_2.5_vl_7b.safetensors
```

Qwen Image 通用 4-step Lightning 不直接混入基础文生图。生产目录将它作为独立模型
`qwen-image-2512-lightning-4step` 验收。`qwen-image-2512-realism-lora` 实际使用
Qwen 基础 50-step、CFG 4 分支，再叠加固定写实 LoRA；Lightning 分支关闭：

```text
Qwen-Image-Lightning/Qwen-Image-Lightning-4steps-V1.0.safetensors
```

### Qwen Image Edit 2511

```text
Qwen-Image-Edit_ComfyUI/qwen_image_edit_2511_fp8mixed.safetensors
qwen_2.5_vl_7b_fp8_scaled.safetensors
qwen_image_vae.safetensors
```

单图和双图编辑均已真实生成。当前 Edit 2511 模板没有专用加速 LoRA，因此保持 40 步；加载器列表中可用的 Edit 2509 Lightning LoRA 只写入备选节点，不作为默认正确性依据。

| eggs 私有路径 | 当前替换 |
| --- | --- |
| `diffusion_models/qwen-image-2.1-UC-Q6_K.gguf` | `Qwen-Image_ComfyUI/qwen_image_2512_fp8_e4m3fn.safetensors` + `UNETLoader` |
| `text_encoders/零度qwen3vl_8b_int8_convrot.safetensors` | `qwen_2.5_vl_7b_fp8_scaled.safetensors` |
| `vae/零度qwen_image_2.1_vae_bf16.safetensors` | `qwen_image_vae.safetensors` |

## MiniMax H3

当前优云实际可用、且三种生成方式均已完成：

### T2V 和 I2V

```text
minimax_h3_fl2va_pruned_int8_convrot.safetensors
qwen3vl_32b_minimax_h3_int4_convrot.safetensors
minimax_h3_video_vae_fp16.safetensors
minimax_h3_audio_vae_fp32.safetensors
minimax_h3_fl2v_turbo_8step_v1.0_comfyui_bf16.safetensors
```

### R2V 多参考

```text
minimax_h3_ref2va_pruned_int8_convrot.safetensors
qwen3vl_32b_minimax_h3_int4_convrot.safetensors
minimax_h3_video_vae_fp16.safetensors
minimax_h3_audio_vae_fp32.safetensors
minimax_h3_ref2v_turbo_4step_v0.1_comfyui_bf16.safetensors
```

官方模板：

```text
video_minimax_h3_t2v.json
video_minimax_h3_i2v.json
video_minimax_h3_r2v.json
video_minimax_h3_multiframe_reference.json
```

正式工作流已扩展为：

- `h3-i2v-first-last`：`LoadImage` 分别连接 `first_frame` 和 `last_frame`。
- `h3-r2v-audio`：`LoadAudio` 连接 `ref_audios.ref_audio_0`。
- `h3-r2v-multimodal`：`LoadVideo -> GetVideoComponents` 的画面连接 `ref_videos.ref_video_0`，原音轨连接 `ref_video_audios.ref_video_audio_0`，独立音色连接 `ref_audios.ref_audio_0`。

三参考状态已真实生成：输入一张图片、一段 5 秒 H3 视频和从该视频抽取的 WAV，输出 480×864、24 fps、5.167 秒、H.264+AAC。

H3 官方参考槽上限：

```text
ref_images: 9
ref_videos: 3
ref_video_audios: 3
ref_audios: 3
```

### eggs 私有替代

| eggs 路径 | 官方策略 |
| --- | --- |
| `Cobijada_H3_Hybrid_Uncensored_pruned_hybrid_int8_convrot_pruned.safetensors` | 改用 `minimax_h3_fl2va_pruned_int8_convrot.safetensors` 或 `minimax_h3_ref2va_pruned_int8_convrot.safetensors` |
| `qwen3vl_32b_heretic_minimax_h3_nvfp4.safetensors` | 改用 `qwen3vl_32b_minimax_h3_nvfp4_awq.safetensors` |
| `qwen3vl_32b_minimax_h3_int8_convrot.safetensors` | 保持为显存兼容备选 |
| `minimax_h3_video_vae_fp16.safetensors` | 当前实测使用该 FP16 VAE |

实测结果均为 480×864、24 fps、5.167 秒、H.264+AAC：

| 模式 | 默认步骤 | 耗时 |
| --- | --- | --- |
| T2V | 8 | 68.9 秒 |
| I2V | 8 | 35.0 秒 |
| R2V 双参考 | 4 | 43.5 秒 |

## Krea2

Krea2 工作流节点本身可在 ComfyUI 0.42.5 运行，但模型命名来自 eggs：

```text
Krea2/素人写真Krea2-moodyAmateurMixKrea2_4RawStudioShot_v4_int8_convrot.safetensors
Krea2/W艺术感Krea2-rayArtshoot_v5_int8_convrot.safetensors
qwen3vl_4b_fp8_scaled.safetensors
qwen_image_vae.safetensors
```

优先检查是否已有以下官方或节点作者模型：

```text
diffusion_models/krea2/*.safetensors
text_encoders/qwen3vl_4b_fp8_scaled.safetensors
vae/qwen_image_vae.safetensors
```

不要仅因为文件名相似就替换；必须确认 `CLIPLoader` 的 type、隐藏层、VAE 和采样参数兼容。

## 音频

### Qwen3-TTS

eggs Bridge 工作流使用 `FB_Qwen3TTSVoiceDesign`，输入包括：

```text
text
instruct
language
model_choice
precision
device
seed
temperature
top_p
top_k
repetition_penalty
```

可迁移上游：

```text
ComfyUI Manager: Qwen3-TTS - Voice Synthesis & Cloning
Repository:      https://github.com/flybirdxx/ComfyUI-Qwen-TTS
Version:         1.0.7
License:         Apache-2.0
```

该包提供语音克隆、语音设计、预定义语音、声音特征缓存等 9 类节点。模型优先从 ModelScope 下载，具体模型目录和文件名以安装后加载器枚举为准。优云当前 `/object_info` 尚未包含该节点。

### IndexTTS2

可迁移上游：

```text
ComfyUI Manager: ComfyUI-Easy-IndexTTS2
Repository:      https://github.com/yolain/ComfyUI-Easy-IndexTTS2
Version:         1.0.1
```

eggs 工作流预期模型目录：

```text
models/IndexTTS-2/
```

工作流使用：

```text
easy downloadIndexTTSAndLoadModel
easy indexTTSGenerate
easy indexTTSEmotionVector
easy indexTTSEmotionAudio
easy indexTTSAudioMerge
```

优云当前 `/object_info` 没有 Easy-IndexTTS2 节点。该模型使用 Bilibili Model Use License，部署前必须确认使用和分发边界。节点可使用 `download_from=modelscope` 下载；在正式图里固定来源，不允许运行时默认回退到未知镜像。

## 优先下载集合

首轮只准备以下能力，避免一次性搬运约 233 GB 全量基线：

首轮已在优云验证：

1. Qwen Image 2512 T2I。
2. Qwen Image Edit 2511 单图和双图。
3. MiniMax H3 T2V、I2V 和 R2V。

待补：

1. Krea2 主风格和角色卡模型。
2. Qwen3-TTS 1.7B VoiceDesign 模型。
3. IndexTTS2 模型与许可审查。
4. SSH 文件系统软链接目标、大小和权重 SHA-256。

