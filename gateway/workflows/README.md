# 工作流目录

该目录用于放置 Gateway 可执行的 ComfyUI API Graph 及配置 sidecar。

命名规则：

```text
<workflow-id>.json
<workflow-id>.config.json
```

主文件必须是 API Graph，不能放入 ComfyUI UI 工作流。配置文件至少声明：

```json
{
  "id": "example-t2i",
  "title": "示例文生图",
  "capability": "image",
  "operations": ["text_to_image"],
  "pool": "image",
  "fields": [
    {
      "id": "prompt",
      "source": "prompt",
      "node": "1",
      "input": "text",
      "name": "提示词",
      "type": "textarea",
      "required": true
    }
  ]
}
```

`operations` 可省略；声明后 Gateway 会拒绝不匹配的 Native API 操作。

当前工作流：

| ID | 状态 | 能力 | 实测 |
| --- | --- | --- | --- |
| `qwen-image-2512-t2i` | production | 图片 | 影策 E2E |
| `qwen-image-edit-2511` | production | 图片 | 影策 E2E |
| `qwen-image-edit-2511-multi` | production | 图片 | 影策 E2E |
| `qwen-image-2512-lightning-4step` | production | 图片/LoRA 预设 | 影策 E2E |
| `qwen-image-2512-realism-lora` | production | 图片/LoRA 预设 | 影策 E2E |
| `flux1-schnell-t2i` | production | 图片 | 影策 E2E |
| `flux1-dev-t2i` | production | 图片 | 影策 E2E |
| `sdxl-base-t2i` | production | 图片 | 影策 E2E |
| `sdxl-juggernaut-t2i` | production | 图片 | 影策 E2E |
| `z-image-turbo-t2i` | production | 图片 | 影策 E2E |
| `z-image-turbo-photoreal-lora` | production | 图片/LoRA 预设 | 影策 E2E |
| `krea2-turbo-t2i` | production | 图片 | 影策 E2E |
| `h3-t2v` | production | 视频 | 影策 E2E |
| `h3-i2v` | production | 视频 | 影策 E2E |
| `h3-i2v-first-last` | production | 视频 | 影策 E2E |
| `h3-r2v` | production | 视频 | 影策 E2E |
| `h3-r2v-audio` | production | 视频 | 影策 E2E |
| `wan21-t2v` | production | 视频 | 影策 E2E |
| `wan21-i2v` | production | 视频 | 影策 E2E |
| `wan22-t2v` | production | 视频 | 影策 E2E |
| `wan22-i2v` | production | 视频 | 影策 E2E |
| `qwen3-tts-voice-design` | production | 音频 | 影策 E2E |
| `qwen3-tts-serena` | production | 音频 | 影策 E2E |
| `qwen3-tts-ryan` | production | 音频 | 影策 E2E |
| `ace-step-1.5-turbo` | production | 歌曲 | 影策 E2E |
| `ace-step-1.5-turbo-voice-ref` | production | 歌曲/参考音色 | 影策 E2E |
| `minimax-music3` | production | 歌曲 | 影策 E2E |
| `h3-r2v-multimodal` | candidate | 视频 | Gateway 原生成功 |
| `indextts2-voice-clone` | candidate | 音频 | Gateway 原生成功 |
| `h3-t2v-hq` | candidate | 视频 | 1080p 真实成功 |
| `h3-i2v-hq` | candidate | 视频 | 720p 真实成功 |
| `h3-r2v-cinematic` | candidate | 视频 | 720p 真实成功 |
| `h3-r2v-cinematic-upscaled` | candidate | 视频 | Latent 2x 真实成功 |
| `h3-r2v-audio-cinematic-upscaled` | candidate | 视频/音色/电影感 | 1 图、9 图与平台 E2E 均真实成功 |
| `h3-r2v-audio-cinematic-upscaled-source-audio` | candidate | 视频/音色/电影感/原声保留 | 源音频既驱动 H3，也作为最终音轨；待 GPU 验收 |
| `h3-first-frame-audio-cinematic-tail-chain` | candidate | 视频/首帧/歌曲原声/电影感/尾帧链 | 当前镜首帧 + 当前镜音频；待画布与 GPU 验收 |
| `h3-t2v-quality20` | candidate | 视频 | 20 步基础模型 |
| `h3-i2v-quality20` | candidate | 视频 | 20 步基础模型 |
| `h3-i2v-first-last-quality20` | candidate | 视频 | 20 步基础模型 |
| `h3-r2v-quality20` | candidate | 视频 | 20 步基础模型 |
| `h3-r2v-audio-quality20` | candidate | 视频 | 20 步基础模型 |
| `h3-r2v-multimodal-quality20` | candidate | 视频 | 20 步基础模型 |
| `h3-r2v-cinematic-quality20` | candidate | 视频 | 20 步 + 电影感 LoRA |
| `mv-lipsync-wan22-s2v` | production | 视频/角色/控制视频/音频 | 5 秒平台 E2E；480×864、16 fps、H.264+AAC |
| `qwen-image-21-t2i-25step` | candidate | 图片 | 25-step 真实成功 |
| `krea2-charactercard-two-pass` | candidate | 图片 | 两阶段真实成功 |
| `image-upscale-omnisr` | candidate | 图片 | x4 真实成功 |
| `video-frame-interpolation-2x` | candidate | 视频 | FILM 2x 真实成功 |

所有 `LoadImage` 默认作者素材已清空。API Graph 必须由 Gateway 在提交前绑定真实素材；
未通过预检和真实任务的 eggs 工作流不放入 production。

`h3-r2v-multimodal` 已使用图片、视频和音频三参考完成真实生成，输出 480×864、24 fps、5.167 秒、H.264+AAC。`h3-r2v` 系列已支持最多 9 张参考图，可选图片节点会按实际输入裁剪。`h3-r2v-audio` 首轮平台任务输出 10.125 秒，最终扩展验收输出 5.167 秒，均为 24 fps、H.264+AAC；有声音样本时仍可绑定参考音色。`h3-r2v-audio-cinematic-upscaled` 在放大前单独解码音频，视频经电影感 LoRA 与 latent 2x 后重新封装，已输出 1728×960、24 fps、5.167 秒、H.264+AAC。

候选目录现有 19 个工作流，Gateway 总计 48 个，全部通过 `/v1/catalog` 节点和模型
预检。`h3-t2v-hq` 已验证 1920×1088、24 fps、5.167 秒、H.264+AAC；
`h3-i2v-hq` 和 `h3-r2v-cinematic` 验证 720p；`h3-r2v-cinematic-upscaled`
在 480p 输入下经 latent 2x 输出 1728×960。

`h3-first-frame-audio-cinematic-tail-chain` 是单镜工作流。它只接收当前镜首帧和
当前镜歌曲片段，不连接固定尾帧；画布提取本镜真实尾帧后作为下一镜首帧，形成
尾帧链。H3 使用当前镜音频驱动唱演，最终 `CreateVideo` 仍封装同一源音频，
避免生成音轨替换歌曲音色。

`video-frame-interpolation-2x` 使用 eggs 官方 FILM 模板：

```text
model: film_net_fp16.safetensors
fps: ComfyMathExpression FLOAT output
output: 48 fps, audio preserved
```

歌曲工作流使用独立 `/v1/audio/music/tasks`：ACE 支持歌词、风格、文本音色，
参考音色版额外接收一段音频并连接 `ReferenceTimbreAudio`；MiniMax Music 3
支持歌词和文本音色，不支持参考音频。

`gimmvfi_*` 权重与当前核心 `FrameInterpolationModelLoader` 不兼容，已从可执行目录
退役。旧文件保存在 `backups/gimm-candidate-retired-20261126/`，不得重新作为
production 或 candidate 发布。

