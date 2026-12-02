# 影策模型、工作流与参数合同矩阵

本文件记录当前生产环境的维护合同。权威事实源按以下顺序划分：

1. 影策只保存公开模型、渠道、价格、启停状态和能力参数。
2. 独立插件包只负责把影策统一请求转换为 ComfyUI Gateway 协议。
3. ComfyUI Gateway 的 workflow JSON、`.config.json` sidecar、节点预检和结果事件负责实际生成。
4. ComfyUI 只负责执行节点图，不保存项目、角色、分镜、计费或业务权限。

## 当前基线

| 项目 | 当前值 |
| --- | --- |
| 影策模型目录 | 45 个可用媒体模型：图片 15、视频 24、音频 6 |
| Gateway 工作流 | 46 个，全部 `compatible=true` |
| Gateway 候选未导入 | `indextts2-voice-clone` 1 个 |
| 自动合同审计 | 45 个可用媒体模型均通过目录和能力合同读取 |
| 参考视频 | `h3-r2v-multimodal` 已通过真实影策 E2E |
| 参考视频输出 | 480×864、24 fps、5.166688 秒、H.264 + AAC、785,075 字节 |
| 参考视频资源 | `443dd8bc6abfdd264973cf497087b8d5` |

## 传输架构

当前生产采用：

```text
官方 Open-AI-Canvas
        |
        +-- 通用渠道 / 模型能力 / 任务 / 资源 / 计费
        |
        +-- yingce-comfyui-gateway.yingce-plugin
                |
                +-- POST /v1/tasks
                +-- GET  /v1/tasks/{taskId}
                +-- DELETE /v1/tasks/{taskId}
                        |
                ComfyUI Gateway
                        |
                workflows/{id}.json
                workflows/{id}.config.json
                        |
                     ComfyUI
```

插件包：

```text
仓库：comfyui-gateway/integrations/yingce-comfyui-gateway
插件 ID：yingce-comfyui-gateway
版本：1.0.2
安装摘要：d5e25b97d7ef4733bfa335fbcc0999a9b295ed169286b3491839f83f80c57c66
Provider：local-comfyui-video
```

插件不包含工作流、模型权重、LoRA 或节点拓扑。新增或调整工作流时，只需更新 Gateway sidecar 和影策渠道模型能力；只有 Gateway 原生任务 API 变化时才升级插件。

## 参考输入合同

| 能力 | 平台字段 | Gateway 字段 | 规则 |
| --- | --- | --- | --- |
| 图片 | `referenceImages` | `images` | 保留 `role`、`order`、`mimeType`，不按数组位置猜首尾帧 |
| 视频 | `referenceVideos` | `videos` | 独立数组，禁止伪装成图片 |
| 音频 | `referenceAudios` | `audios` | 独立数组，用于参考音色或视频参考音频 |
| 蒙版 | `mask` | `mask` | 仅模型能力显式声明 `maskSupported=true` 时可用 |
| 画幅 | `size` | `aspectRatio` | 必须是 sidecar 的 `aspect_ratio` 枚举 |
| 清晰度 | `vquality` | `resolution` | 必须由 sidecar 的 resolution 字段支持 |
| 帧率 | `videoFPS` | `fps` | H3 为 24，Wan 2.1/2.2 为 16；补帧模型保持并倍增源帧率 |
| 时长 | `videoSeconds` | `duration` | 必须是模型能力声明的范围或枚举 |
| 结果 | 资源持久化 URL | `outputs[]` | 临时签名 URL 由影策立即下载并保存为资源 |

### 为什么参考入口不能只靠渠道配置恢复

创作页在没有素材时如果只读取当前默认 T2V 模型的 `maxImages=0`，会隐藏“添加参考内容”；隐藏后用户无法添加素材，也就无法触发 I2V/R2V 模型切换。把所有 T2V 都错误声明为可接收参考图会绕过真实工作流合同。

因此保留了一处与具体模型无关的前端修复：

- 未添加素材时，参考入口使用当前渠道内全部模型的最大引用能力。
- 添加素材后，再按目标模型的真实 operation、最小/最大引用数和素材类型解释。
- 不把 Qwen、H3、Wan 或其他工作流专有参数写进前端。

## 图片合同

| 模型 / 工作流 | sidecar 状态 | 平台传输协议 | Gateway 默认协议 | 生成方式 | 图片引用 | 视频引用 | 音频引用 | 蒙版 | 画幅 | 清晰度 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `flux1-dev-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |
| `flux1-schnell-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |
| `image-upscale-omnisr` | candidate | `openai-image` | `local-comfyui-image` | `image_to_image` | 1–1 | 0–0 | 0–0 | 否 | 源图 | OmniSR ×4 |
| `krea2-charactercard-two-pass` | candidate | `openai-image` | `local-comfyui-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 工作流预设 |
| `krea2-turbo-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |
| `qwen-image-21-t2i-25step` | candidate | `openai-image` | `local-comfyui-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 工作流预设 |
| `qwen-image-2512-lightning-4step` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K / 2K / 4K |
| `qwen-image-2512-realism-lora` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K / 2K / 4K |
| `qwen-image-2512-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K / 2K / 4K |
| `qwen-image-edit-2511` | production | `openai-image` | `openai-image` | `image_to_image` | 1–1 | 0–0 | 0–0 | 否 | 源图 | 源图 |
| `qwen-image-edit-2511-multi` | production | `openai-image` | `openai-image` | `image_to_image` | 2–2 | 0–0 | 0–0 | 否 | 源图 | 源图 |
| `sdxl-base-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |
| `sdxl-juggernaut-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |
| `z-image-turbo-photoreal-lora` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |
| `z-image-turbo-t2i` | production | `openai-image` | `openai-image` | `text_to_image` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 1K |

图片“8 档”为：`1:1 / 2:3 / 3:2 / 3:4 / 4:3 / 9:16 / 16:9 / 21:9`。Qwen Edit 的尺寸由源图和工作流决定，平台不注入独立画幅或分辨率。

## 视频合同

| 模型 / 工作流 | sidecar 状态 | 平台传输协议 | Gateway 默认协议 | 生成方式 | 图片引用 | 视频引用 | 音频引用 | 蒙版 | 画幅 | 清晰度 | FPS | 时长 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `h3-i2v` | production | `autodl-comfyui` | `autodl-comfyui` | `image_to_video` | 1–1 首帧 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p | 24 | 5–15 秒 |
| `h3-i2v-first-last` | production | `autodl-comfyui` | `autodl-comfyui` | `image_to_video` | 2–2 首帧+尾帧 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p | 24 | 5–15 秒 |
| `h3-i2v-hq` | candidate | `autodl-comfyui` | `local-comfyui-video` | `image_to_video` | 1–1 首帧 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-i2v-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `image_to_video` | 1–1 首帧 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-i2v-first-last-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `image_to_video` | 2–2 首帧+尾帧 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-r2v` | production | `autodl-comfyui` | `autodl-comfyui` | `reference_to_video` | 2–9 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p | 24 | 5–15 秒 |
| `h3-r2v-audio` | production | `autodl-comfyui` | `autodl-comfyui` | `reference_to_video` | 1–9 | 0–0 | 0–1 | 否 | 9:16 / 16:9 | 480p | 24 | 5–15 秒 |
| `h3-r2v-audio-cinematic-upscaled` | candidate | `local-comfyui-video` | `local-comfyui-video` | `reference_to_video` | 1–9 | 0–0 | 0–1 | 否 | 8 档 | 480p / 720p / 1080p，最终 latent 2x | 24 | 5–15 秒 |
| `mv-lipsync-wan22-s2v` | production | `local-comfyui-video` | `local-comfyui-video` | `reference_to_video` | 1–1 | 1–1 | 1–1 | 否 | 8 档 | 480p | 16 | 5–8 秒 |
| `h3-r2v-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `reference_to_video` | 2–9 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-r2v-audio-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `reference_to_video` | 1–9 | 0–0 | 0–1 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-r2v-multimodal-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `reference_to_video` | 1–9 | 1–1 | 0–1 | 否 | 8 档 | 480p | 24 | 5–15 秒 |
| `h3-r2v-cinematic` | candidate | `autodl-comfyui` | `local-comfyui-video` | `reference_to_video` | 2–9 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-r2v-cinematic-upscaled` | candidate | `autodl-comfyui` | `local-comfyui-video` | `reference_to_video` | 2–9 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-r2v-cinematic-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `reference_to_video` | 2–9 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-r2v-multimodal` | production | `local-comfyui-video` | workflow 默认 | `reference_to_video` | 1–9 | 1–1 | 0–1 | 否 | 8 档 | 480p | 24 | 5–15 秒 |
| `h3-t2v` | production | `autodl-comfyui` | `autodl-comfyui` | `text_to_video` | 0–0 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p | 24 | 5–15 秒 |
| `h3-t2v-hq` | candidate | `autodl-comfyui` | `local-comfyui-video` | `text_to_video` | 0–0 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `h3-t2v-quality20` | candidate | `autodl-comfyui` | `local-comfyui-video` | `text_to_video` | 0–0 | 0–0 | 0–0 | 否 | 9:16 / 16:9 | 480p / 720p / 1080p | 24 | 5–15 秒 |
| `video-frame-interpolation-2x` | candidate | `autodl-comfyui` | `local-comfyui-video` | `video_to_video` | 0–0 | 1–1 | 0–0 | 否 | 继承源视频 | 继承源视频 | 源片 ×2 | 1–15 秒 |
| `wan21-i2v` | production | `autodl-comfyui` | `autodl-comfyui` | `image_to_video` | 1–1 首帧 | 0–0 | 0–0 | 否 | 8 档 | 480p | 16 | 5–15 秒 |
| `wan21-t2v` | production | `autodl-comfyui` | `autodl-comfyui` | `text_to_video` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 480p | 16 | 5–15 秒 |
| `wan22-i2v` | production | `autodl-comfyui` | `autodl-comfyui` | `image_to_video` | 1–1 首帧 | 0–0 | 0–0 | 否 | 8 档 | 480p | 16 | 5 秒 |
| `wan22-t2v` | production | `autodl-comfyui` | `autodl-comfyui` | `text_to_video` | 0–0 | 0–0 | 0–0 | 否 | 8 档 | 480p | 16 | 5 秒 |

## 音频合同

| 模型 / 工作流 | sidecar 状态 | 平台传输协议 | 生成方式 | 参考音频 | 输出 |
| --- | --- | --- | --- | --- | --- |
| `qwen3-tts-voice-design` | production | `async-audio` | `text_to_speech` | 0–0 | FLAC |
| `qwen3-tts-serena` | production | `async-audio` | `text_to_speech` | 0–0 | FLAC，24 kHz 单声道 |
| `qwen3-tts-ryan` | production | `async-audio` | `text_to_speech` | 0–0 | FLAC，24 kHz 单声道 |
| `indextts2-voice-clone` | candidate | 未导入 | `voice_clone` | 0–1 | MP3，22.05 kHz 单声道 |

`indextts2-voice-clone` 的参考音频输入尚未导入影策音频渠道，因此保持候选，不能只把工作流设为 production 就认为用户端可用。

## 兼容传输差异

以下模型的工作流本身使用 Gateway sidecar 原生命名，但影策当前通过兼容协议调用：

| 模型 | 影策传输 | 工作流默认协议 | 说明 |
| --- | --- | --- | --- |
| `image-upscale-omnisr` | `openai-image` | `local-comfyui-image` | Gateway 提供 OpenAI Images 兼容面 |
| `krea2-charactercard-two-pass` | `openai-image` | `local-comfyui-image` | 同上 |
| `qwen-image-21-t2i-25step` | `openai-image` | `local-comfyui-image` | 同上 |
| `h3-i2v-hq` | `autodl-comfyui` | `local-comfyui-video` | Gateway 提供 AutoDL 兼容面 |
| `h3-r2v-cinematic` | `autodl-comfyui` | `local-comfyui-video` | 同上 |
| `h3-r2v-cinematic-upscaled` | `autodl-comfyui` | `local-comfyui-video` | 同上 |
| `h3-t2v-hq` | `autodl-comfyui` | `local-comfyui-video` | 同上 |
| `video-frame-interpolation-2x` | `autodl-comfyui` | `local-comfyui-video` | 同上 |

这些差异当前是受支持的兼容层，不是合同失败。长期建议分阶段迁移到原生插件：

1. 保留现有可用模型，不直接批量修改 `protocol` 字段。
2. 每次迁移一个模型，同时校准 `protocolRelease`、能力 JSON、operation、媒体数量和价格档。
3. 从影策任务入口完成真实生成和资源持久化。
4. 通过后才从 AutoDL/OpenAI 兼容传输切换为原生插件。

## LoRA 合同

当前采用“LoRA 预设即模型”，不开放浏览器提交任意 LoRA 文件或强度：

| 模型 | LoRA | 强度 |
| --- | --- | --- |
| `qwen-image-2512-lightning-4step` | `Qwen-Image-Lightning-4steps-V1.0.safetensors` | 1.0 |
| `qwen-image-2512-realism-lora` | Qwen 50-step 基础分支 + `Kook_Qwen_V3极致真实.safetensors`；Lightning 关闭 | 0.65 |
| `z-image-turbo-photoreal-lora` | Z-Image 真实皮肤 LoRA | 0.65 |

新增 LoRA 对比档位时创建新的 workflow sidecar，禁止直接修改影策数据库中的节点路径或任意强度。

## 维护检查

每次模型或工作流变更后执行：

```bash
# Gateway 节点、模型与 sidecar 预检
ssh comfyui /shortdrama/comfyui-gateway/deploy/healthcheck.sh

# 影策公开目录
curl -fsS http://39.97.254.223:3000/api/model-catalog

# 插件目录
curl -fsS -b .local/secrets/admin.cookies \
  'http://39.97.254.223:3000/api/plugins/catalog?scope=admin.system-channel&capability=video'
```

判定标准：

- Gateway 全部 workflow `compatible=true`。
- 每个公开模型的 operation 与 sidecar fields 一致。
- 图片、视频、音频的 `min/max` 引用数一致。
- 蒙版能力与 sidecar `mask` 字段一致。
- 平台画幅和清晰度必须是 Gateway 枚举的子集。
- 参考视频模型必须发送独立 `videos` 数组。
- 结果必须持久化为影策资源，不能长期依赖 Gateway 签名 URL。
- 插件版本或摘要变化后重新绑定模型 `protocolRelease`。
