# 影策接入

本方案不修改影策 `v1.8.7.2` 核心代码。Gateway 复用影策已有的声明式协议，
工作流、模型文件、能力目录和兼容性预检都由独立 Gateway 维护。

## 图片渠道

```text
渠道：本地 ComfyUI Gateway
协议：openai-image
Base URL：http://117.50.85.34:8188
API Key：YINGCE_COMFY_GATEWAY_TOKEN
```

生产启用模型：

| 分组 | 模型 |
| --- | --- |
| Qwen 基线 | `qwen-image-2512-t2i`、`qwen-image-edit-2511`、`qwen-image-edit-2511-multi` |
| Qwen 加速/LoRA | `qwen-image-2512-lightning-4step`、`qwen-image-2512-realism-lora` |
| FLUX | `flux1-schnell-t2i`、`flux1-dev-t2i` |
| SDXL | `sdxl-base-t2i`、`sdxl-juggernaut-t2i` |
| Z-Image | `z-image-turbo-t2i`、`z-image-turbo-photoreal-lora` |
| Krea2 | `krea2-turbo-t2i` |

图片渠道接受提示词、尺寸、数量和随机种子。模型质量对比应优先使用同一英文提示词、
同一尺寸和同一 seed；中文提示词会引入不同文本编码器的语义差异。

## 视频渠道

完整参考媒体使用独立插件：

```text
插件：yingce-comfyui-gateway@1.0.1
Provider：local-comfyui-video
Create：POST /v1/tasks
Poll：GET /v1/tasks/{taskId}
Cancel：DELETE /v1/tasks/{taskId}
```

AutoDL 兼容传输继续服务暂未迁移的生产模型：

```text
协议：autodl-comfyui
Base URL：http://117.50.85.34:8188
Authorization：YINGCE_COMFY_GATEWAY_TOKEN
```

生产启用模型：

| 分组 | 模型 |
| --- | --- |
| MiniMax H3 | `h3-t2v`、`h3-i2v`、`h3-i2v-first-last`、`h3-r2v`、`h3-r2v-audio` |
| Wan 2.1 | `wan21-t2v`、`wan21-i2v` |
| Wan 2.2 Lightning | `wan22-t2v`、`wan22-i2v` |

首尾帧、普通参考图和参考音频按 AutoDL 插件定义的 role/order 发送。Gateway
会把 `v1.8.7.2` 通用 `ref_image_N` 按目标工作流的声明槽位归一化，再绑定到真实
节点。

已验证档位：

- H3：480×864、24 fps、约 5.17 秒、H.264+AAC。
- Wan 2.1/2.2：480×864、16 fps、5.0625 秒、H.264；Wan 2.2 另验证 864×480。

AutoDL 渠道应只启用 Gateway 真实支持的画幅和时长，避免 UI 暴露不可执行规格。

`h3-r2v-multimodal` 已使用原生插件进入普通模型选择器，合同为图片 1–9、
参考视频 1、参考音色 0–1。图片、视频、音频分别发送，不把参考视频伪装成图片。

## 音频渠道

```text
协议：async-audio
Base URL：http://117.50.85.34:8188
API Key：YINGCE_COMFY_GATEWAY_TOKEN
```

生产启用模型：

- `qwen3-tts-voice-design`：自由音色设计。
- `qwen3-tts-serena`：固定中文女声。
- `qwen3-tts-ryan`：固定中文男声。

`indextts2-voice-clone` 保持在候选目录。Gateway 原生任务已生成有效 MP3，但影策
async-audio 插件没有参考音频输入字段；开放给普通用户会得到不可执行的模型。

## 运行环境

`dt-net1` 需要允许访问 ComfyUI Gateway 的公网 8188 端口。ComfyUI 需要能够访问
影策签出的公网参考素材 URL。

Gateway 的 `YINGCE_COMFY_ALLOWED_IPS` 应至少包含 `dt-net1` 出口地址和回环地址。
云安全组是外层边界，应用白名单不能替代安全组维护。

当前生产模型统一设为 `fixed_request`、单价 `0`、`priceConfigured=true`，
用于内网试运行；正式计费前应改为按实际运营策略定价。

建议：

```text
CANVAS_PUBLIC_BASE_URL=http://39.97.254.223:3000
CANVAS_CORS_ORIGINS=http://39.97.254.223:3000
```

如增加域名或反向代理，只修改这两个值，不修改 Gateway 工作流。

## 模型目录同步

1. Gateway `/v1/catalog` 中生产工作流必须全部兼容。
2. 影策后台通过“读取模型”同步默认 `/models`，不会导入候选工作流。
3. 新模型的协议、能力、描述和默认参数来自 sidecar。
4. 名称、标签、价格和启用状态由影策保留；再次同步不会清空运营配置。
5. 新模型先做 Gateway 原生生成，再从影策任务入口做真实 E2E，通过后才允许用户选择。

## 升级边界

- 工作流、LoRA 预设、参数和能力由 Gateway 独立发布。
- 影策插件只负责把自身统一请求转换为 Gateway 合同。
- 通用原生插件源码与发布包跟随 Gateway 仓库维护；影策只安装发布包并绑定模型。
- 如果新增能力无法由现有插件表达，再发布独立兼容插件；不要重新把 Gateway
  执行代码并入影策核心。
