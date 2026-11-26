# 模型合同

完整权威矩阵见：

```text
platform/docs/local-comfyui/model-workflow-contract-matrix.md
```

本文件给出维护时必须同时检查的摘要。

## 图片

- 文生图模型不接受参考图。
- Qwen Edit 2511 单图必须且只能 1 张源图。
- Qwen Edit 2511 双图必须且只能 2 张源图。
- Qwen 2512 文生图支持 1K/2K/4K；FLUX、SDXL、Z-Image、Krea2 为各自工作流档位。
- 当前所有工作流均不支持蒙版。

## 视频

- T2V：不接收图片、视频、音频。
- I2V：单首帧，恰好 1 张图。
- 首尾帧：首帧和尾帧，恰好 2 张图。
- 普通 R2V：按工作流限制 1–9 或 2–9 张参考图。
- 参考音色：在 R2V 基础上允许 0–1 个音频。
- 多模态参考：1–9 张图、恰好 1 个视频、0–1 个音频。
- 视频补帧：恰好 1 个源视频，无图片和音频。

H3 生产模型当前在影策目录暴露 `9:16 / 16:9`；Wan 暴露 8 档；
`h3-r2v-multimodal` 暴露 8 档。更宽的上游能力不代表业务目录自动开放，必须在渠道
模型和价格档中明确配置并验证。

## 音频

- Qwen3-TTS VoiceDesign、Serena、Ryan 均为文生音频，无参考音频。
- IndexTTS2 仍是 Gateway candidate，等待支持参考音频的影策插件。

## LoRA

LoRA 采用“预设即模型”：

- `qwen-image-2512-lightning-4step`
- `qwen-image-2512-realism-lora`
- `z-image-turbo-photoreal-lora`

普通请求不能提交任意 LoRA 文件路径或强度。新增档位必须新建 workflow sidecar。

实际步数、CFG、采样器和 LoRA 分支见
[模型步数与采样合同](model-step-contract.md)。
