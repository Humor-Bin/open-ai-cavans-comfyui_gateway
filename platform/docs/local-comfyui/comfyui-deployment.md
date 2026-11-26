# ComfyUI 部署与模型使用

本文面向独立 ComfyUI 底座，覆盖纯净镜像准备、模型目录、正式工作流、启动、鉴权、验证和排障。影策平台部署见 [影策本地 ComfyUI 部署](deployment.md)。

## 推荐环境

当前已验证组合：

```text
ComfyUI 0.43.x
Python 3.12
PyTorch 2.9.1 + CUDA 13.0
NVIDIA RTX 4090 24 GB
系统内存与 /model 持久卷
Linux
```

当前 24 GB RTX 4090 已通过 Qwen Image、Qwen Edit、MiniMax H3、Wan 2.1/2.2、
Qwen3-TTS 和 IndexTTS2 原生验收。单卡并发必须保持为 1，不能并行叠加视频模型和
大型文本编码器。

## 目录布局

建议：

```text
/opt/comfyui/
├── ComfyUI/
├── models/
│   ├── diffusion_models/
│   ├── text_encoders/
│   ├── vae/
│   └── loras/
├── input/
├── output/
└── user/
```

模型可以通过挂载或软链接进入 ComfyUI 的 `models` 子目录。软链接必须是 ComfyUI 进程用户可读，并在 `/object_info` 加载器枚举中出现。

## 当前正式模型

### Qwen Image 2512

```text
models/diffusion_models/Qwen-Image_ComfyUI/qwen_image_2512_fp8_e4m3fn.safetensors
models/text_encoders/qwen_2.5_vl_7b_fp8_scaled.safetensors
models/vae/qwen_image_vae.safetensors
```

高精度替代：

```text
Qwen-Image_ComfyUI/qwen_image_2512_bf16.safetensors
qwen_2.5_vl_7b.safetensors
```

### Qwen Image Edit 2511

```text
models/diffusion_models/Qwen-Image-Edit_ComfyUI/qwen_image_edit_2511_fp8mixed.safetensors
models/text_encoders/qwen_2.5_vl_7b_fp8_scaled.safetensors
models/vae/qwen_image_vae.safetensors
```

### MiniMax H3

```text
models/diffusion_models/minimax_h3_fl2va_pruned_int8_convrot.safetensors
models/diffusion_models/minimax_h3_ref2va_pruned_int8_convrot.safetensors
models/text_encoders/qwen3vl_32b_minimax_h3_nvfp4_awq.safetensors
models/vae/minimax_h3_video_vae_fp16.safetensors
models/vae/minimax_h3_audio_vae_fp32.safetensors
models/loras/minimax_h3_fl2v_turbo_8step_v1.0_comfyui_bf16.safetensors
models/loras/minimax_h3_ref2v_turbo_4step_v0.1_comfyui_bf16.safetensors
```

模型加载器显示的是相对模型根目录的路径。例如 `UNETLoader` 需要：

```text
Qwen-Image_ComfyUI/qwen_image_2512_fp8_e4m3fn.safetensors
```

不能只写文件名，除非文件确实位于模型目录根部且加载器枚举到了该值。

## 节点要求

当前生产工作流只依赖已固定的 ComfyUI 内置或受控自定义节点：

- `UNETLoader`、`CLIPLoader`、`VAELoader`
- `LoraLoaderModelOnly`
- `MiniMaxH3ImageToVideo`、`MiniMaxH3ReferenceToVideo`
- `TextEncodeQwenImageEditPlus`
- `LoadAudio`、`LoadVideo`、`GetVideoComponents`
- `SaveImage`、`SaveVideo`、`VAEDecodeAudio`

当前正式工作流不需要 eggs `TE_MAN`、Windows `.pyd` 或 GGUF 加载器。不要为了
“兼容文件名”复制 `TE_MAN`，其许可证禁止复制和衍生发布。

Qwen3-TTS 和 IndexTTS2 节点已安装在当前 ComfyUI 容器中：

```text
Qwen3-TTS - Voice Synthesis & Cloning
flybirdxx/ComfyUI-Qwen-TTS@1.0.7
Apache-2.0

ComfyUI-Easy-IndexTTS2
yolain/ComfyUI-Easy-IndexTTS2@1.0.1
```

安装和模型要求见 [音频模型与音色能力](audio-models.md)。IndexTTS2 的独立资产和
SHA-256 由独立 Gateway 仓库的 `deploy/install-indextts2-assets.sh` 管理；节点或
Python 依赖变化后必须重启 ComfyUI，并重新执行 `/v1/catalog` 预检。

## 安装工作流

正式 API Graph 位于仓库：

```text
docs/local-comfyui/workflows/
```

每个工作流由主图和 sidecar 成对存在：

```text
<workflow-id>.json
<workflow-id>.config.json
```

正式集合：

- `qwen-image-2512-t2i`
- `qwen-image-edit-2511`
- `qwen-image-edit-2511-multi`
- `h3-t2v`
- `h3-i2v`
- `h3-r2v`
- `h3-i2v-first-last`
- `h3-r2v-audio`
- `h3-r2v-multimodal`
- `sdxl-base-t2i`
- `flux1-schnell-t2i`
- `wan21-t2v`
- `wan21-i2v`

新增模型能力：

| 工作流 | 输入 | 输出 | 音轨 |
| --- | --- | --- | --- |
| `sdxl-base-t2i` | 文本 | 1024 级图片 | 无 |
| `flux1-schnell-t2i` | 文本 | 1024 级图片，4 步 | 无 |
| `wan21-t2v` | 文本 | 480×864、16 fps 视频 | 无 |
| `wan21-i2v` | 首帧图片 + 文本 | 480×864、16 fps 视频 | 无 |

本地视频协议不再固定写入 24 fps。工作流未显式接收 `fps` 时保留图内默认值；H3 为 24 fps，Wan 2.1 为 16 fps。

这些文件是 API Graph，不能替换为 ComfyUI UI 工作流。Gateway 会拒绝包含 `nodes` / `links` 的 UI 格式。

可以把目录只读挂载给 Gateway：

```bash
-v "$PWD/docs/local-comfyui/workflows:/workflows:ro"
```

## 启动 ComfyUI

示例：

```bash
cd /opt/comfyui/ComfyUI
python main.py \
  --listen 0.0.0.0 \
  --port 8188
```

生产部署建议只监听内网、通过防火墙限制 Gateway 主机访问，并由 systemd 或容器守护进程管理。

启用网页访问密码时，Gateway 需要 Netscape Cookie 文件。Cookie 过期后更新文件并重启 Gateway。

## 验证模型和节点

登录后检查版本：

```bash
curl -fsS "$COMFY_BASE/system_stats"
```

导出节点和加载器枚举：

```bash
curl -fsS "$COMFY_BASE/object_info" > /tmp/object_info.json
jq -r '.UNETLoader.input.required.unet_name[0][]' /tmp/object_info.json
jq -r '.CLIPLoader.input.required.clip_name[0][]' /tmp/object_info.json
jq -r '.VAELoader.input.required.vae_name[0][]' /tmp/object_info.json
jq -r '.LoraLoaderModelOnly.input.required.lora_name[0][]' /tmp/object_info.json
```

检查关键节点：

```bash
jq 'has("MiniMaxH3ImageToVideo") and has("MiniMaxH3ReferenceToVideo") and
    has("TextEncodeQwenImageEditPlus") and has("LoadAudio") and
    has("LoadVideo") and has("GetVideoComponents")' \
  /tmp/object_info.json
```

输出必须为 `true`。下载了权重但加载器枚举不到，生产任务仍会失败。

Gateway 还提供模型发现接口：

```bash
curl --noproxy '*' http://127.0.0.1:8799/models
```

影策“读取模型”会使用该接口发现全部正式工作流，并同步中文展示名、协议、operation、媒体槽位、比例、时长、分辨率和 fps。当前为 5 个图片与 8 个视频工作流；后续音频工作流通过同一目录发现。

## 最小冒烟

通过 Gateway 提交 Qwen T2I：

```bash
curl --noproxy '*' -X POST http://127.0.0.1:8799/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{
    "workflowId":"qwen-image-2512-t2i",
    "capability":"image",
    "operation":"text_to_image",
    "prompt":"电影感人物定妆照，无文字、无水印",
    "width":1024,
    "height":1024,
    "seed":20261123
  }'
```

轮询：

```bash
curl --noproxy '*' http://127.0.0.1:8799/v1/tasks/<taskId>
```

成功响应应包含：

```json
{
  "status": "succeeded",
  "outputs": [
    {
      "kind": "image",
      "url": "/view?filename=...",
      "mimeType": "image/png"
    }
  ]
}
```

H3 视频验收：

```bash
ffprobe -v error \
  -show_entries stream=codec_type,codec_name,width,height,r_frame_rate \
  -show_entries format=duration \
  -of json result.mp4
```

应同时存在 video/H.264 与 audio/AAC；24 fps、约 5.167 秒。

## 参考素材规则

- Qwen Edit 单图：一个 role `reference_image`，order 0。
- Qwen Edit 双图：两个 role `reference_image`，order 0、1。
- H3 I2V：一个 role `first_frame`。
- H3 R2V：两个 role `reference_image`，order 0 对应 `<Picture 1>`，order 1 对应 `<Picture 2>`。
- H3 首尾帧：`h3-i2v-first-last`，一个 `first_frame` 和一个 `last_frame`。
- H3 参考音色：`h3-r2v-audio`，图片使用 `reference_image`，音频使用 `reference_audio`。
- H3 多模态：`h3-r2v-multimodal`，同时使用 `reference_image`、`reference_video` 和 `reference_audio`。

通过影策协议接入时，图片以 Data URL 送入 Gateway，再上传到 ComfyUI input，不依赖公网素材地址。

多模态工作流内部：

```text
LoadVideo -> GetVideoComponents.images
          -> MiniMaxH3ReferenceToVideo.ref_videos.ref_video_0

LoadVideo -> GetVideoComponents.audio
          -> MiniMaxH3ReferenceToVideo.ref_video_audios.ref_video_audio_0

LoadAudio -> MiniMaxH3ReferenceToVideo.ref_audios.ref_audio_0
```

正文应明确引用 `<Picture 1>`、`<Video 1>` 和 `<Audio 1>`。Gateway 只接受 `output` 历史媒体，忽略 `LoadVideo` 等输入预览，避免把 `type=input` 文件误判为成片。

## 输出与磁盘

- Qwen 图片写入 ComfyUI `output`。
- H3 视频写入 `output/video`。
- Gateway 返回相对 `/view` 地址，影策后端下载后写入资源存储。
- 定期清理 ComfyUI output 和 input 临时文件，但不能删除影策已持久化的资源。

## 排障

### `Value not in list`

模型路径不在加载器枚举中。检查模型目录、软链接权限和 `/object_info` 实际值。

### `invalid_origin`

请求 Origin/Referer 与 ComfyUI 地址不一致。不要绕过，修正 Gateway Base URL。

### 401/403

Cookie 缺失或过期。重新登录 ComfyUI，更新 Cookie 文件。

### CUDA OOM

降低图片像素、视频时长或 batch；确认没有同时驻留 Qwen 和 H3 大模型。不要把多个高显存工作流并发到同一 GPU。

### 视频历史解析失败

确认 Gateway 已包含新版历史输出解析：ComfyUI 会在 `outputs` 旁附带 `animated: [true]` 等非文件标记。

如果成功结果里出现 `type=input` 的参考视频或音频，说明 Gateway 版本过旧。正式版本只收集 `type=output` 的结果。

### 大型参考视频返回 unexpected EOF

影策通过 Data URL 提交参考视频时，Gateway 请求体上限必须覆盖模型能力中声明的参考视频大小。当前 Native JSON 上限为 256 MiB，单段参考视频能力上限为 200 MiB。旧版 2 MiB 上限会截断约 1.5 MiB 以上的原始视频。
