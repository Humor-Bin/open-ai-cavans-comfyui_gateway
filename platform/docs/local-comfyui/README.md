# 本地 ComfyUI 短剧生成底座

本目录记录影策接入独立本地 ComfyUI 的方案、Agent 任务、验收口径和执行记录。

## 目标

在影策现有导演编排、短剧生产、画布、任务、资源和权限体系之上，增加一个可独立部署的本地产媒体执行层：

```text
影策 Web / Agent / 短剧调度
        |
        +-- 文本模型：vLLM / SGLang / Ollama
        |
        +-- local-comfyui Provider
                |
                +-- ComfyUI Gateway
                        |
                        +-- ComfyUI
                                +-- 图片工作流
                                +-- H3 视频工作流
                                +-- TTS / 声音克隆工作流

影策后端 -- FFmpeg / Whisper.cpp --> 尾帧、字幕、成片
```

目标不是移植 eggs AI Canvas 的完整桌面应用，而是移植经过验证的 ComfyUI 工作流、节点参数映射、本地模型能力和提示词规则。

## 边界

- 影策继续作为项目、画布、剧本、分镜、资产、任务、权限和计费等业务事实源。
- ComfyUI 只执行图片、视频和音频生成。
- 文本剧本、分镜和 Agent 工具调用不经过 ComfyUI，使用 OpenAI-compatible 文本模型渠道。
- ComfyUI 节点参数和上游请求由 Gateway 管理，影策业务代码不直接拼装 ComfyUI 节点图。
- Windows `python_embeded`、eggs 主程序和 eggs SQLite 数据库不进入正式部署。
- 优先使用 ComfyUI 官方模型和工作流；第三方或私有工作流只有在官方模板无法覆盖时才保留。

## 当前基线

生产环境已切换为“影策编排 + 独立 Gateway + ComfyUI”：

- `dt-net1`：影策 `v1.8.7.2`，PostgreSQL、Redis、独立 Agent。
- ComfyUI：Python `3.12.16`、PyTorch `2.9.1+cu130`、RTX 4090。
- Gateway 独立仓库：`/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway`。
- ComfyUI 原生 API 仅监听 `127.0.0.1:18188`，Gateway 监听 `0.0.0.0:8188`。
- Gateway 目录中的 34 个工作流全部通过节点和模型预检。
- Gateway 当前发布 25 个生产工作流和 9 个候选工作流。
- 影策公开目录当前有 33 个可用媒体模型：图片 15、视频 15、音频 3。
- 参考视频 `h3-r2v-multimodal` 已通过独立插件接入并完成真实平台 E2E。

eggs AI Canvas 2.2.7 安装包审计仍保留为工作流来源参考，但不再把其运行时、
协议实现或安装目录直接复制进影策。

## 关键决策

1. Gateway 作为独立仓库部署和维护，不依赖影策 Go module、数据库或任务系统。
2. 影策通过已有 `openai-image`、`autodl-comfyui` 和 `async-audio` 协议接入，不修改核心调度。
3. Gateway 负责工作流 sidecar、模型/节点预检、媒体角色归一化、队列状态和临时结果签名。
4. 图片提供 Qwen Image、FLUX、SDXL、Z-Image 和 Krea2 的横向对比模型。
5. 视频提供 MiniMax H3 和 Wan 2.1/2.2 的横向对比模型。
6. 音频提供 Qwen3-TTS VoiceDesign、Serena 和 Ryan。
7. LoRA 首版采用固定预设即模型，动态 `loras[]` 需要后续独立合同。
8. 参考视频通过 `yingce-comfyui-gateway` 插件直连 Gateway；IndexTTS2 音色克隆仍等待独立音频插件。

## 文档

- [总体架构](architecture.md)
- [Agent 任务与验收](tasks.md)
- [工作流兼容性](workflow-compatibility.md)
- [官方模型替换矩阵](model-mapping.md)
- [模型、工作流与参数合同矩阵](model-workflow-contract-matrix.md)
- [Gateway 接口合同](gateway-contract.md)
- [影策接入与字段映射](canvas-integration.md)
- [影策本地 ComfyUI 部署](deployment.md)
- [dt-net1 本地镜像部署](dt-net1-deployment.md)
- [PostgreSQL 数据迁移与短剧并发部署](postgresql-migration.md)
- [ComfyUI 部署与模型使用](comfyui-deployment.md)
- [音频模型与音色能力](audio-models.md)
- [eggs 短剧能力与影策架构对照](eggs-drama-parity.md)
- [执行记录](execution-log.md)

## 当前状态

| 项目 | 状态 |
| --- | --- |
| ComfyUI/Gateway 独立部署 | 已完成 |
| 节点与模型预检 | 34/34 compatible |
| 图片文生图 | Qwen、FLUX、SDXL、Z-Image、Krea2 已验证 |
| 图片编辑 | Qwen Edit 2511 单图、双图已验证 |
| 图片 LoRA | Qwen Lightning/写实、Z-Image 写实皮肤已验证 |
| 视频 | H3 五种模式、Wan 2.1/2.2 T2V/I2V 已验证 |
| 音频 | Qwen3-TTS VoiceDesign、Serena、Ryan 已验证 |
| 候选原生能力 | H3 HQ/Cinematic、Qwen 2.1、Krea2、OmniSR、FILM 2x 已验证 |
| 影策公开目录 | 33 个媒体模型 `available=true`（图片 15、视频 15、音频 3） |
| 参考视频 | `h3-r2v-multimodal` 单图 + 单参考视频真实 E2E 通过 |
| Supervisor 自动重启 | ComfyUI、Gateway、Gateway 备份循环已托管 |
| 数据库备份 | `dt-net1` 每日 03:20，恢复演练已通过 |
| 明文 IP 访问 | 已启用 Gateway 应用层 IP 白名单 |
| 云安全组复核 | 待运维在云控制台确认 |

完整架构、部署、验收和外部方案评估位于独立 Gateway 仓库：

```text
/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/docs/
├── architecture.md
├── deployment-plan.md
├── operations.md
├── production-baseline.md
├── lora.md
├── acceptance-results.md
└── alternatives.md
```

