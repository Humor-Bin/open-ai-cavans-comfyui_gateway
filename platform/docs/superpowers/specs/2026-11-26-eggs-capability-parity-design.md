# eggs 生成能力对齐与短剧衔接修复设计

## 目标

在不把 ComfyUI 执行代码并入影策的前提下，新增一组可独立验收的高质量候选模型：

- 对齐 eggs 的高质量 H3、Qwen Image 2.1 和 Krea2 两阶段生图链路。
- 保留现有 24 个生产工作流，候选流验证通过前不替换默认生产参数。
- 增加 480p、720p、1080p 的统一清晰度映射和独立放大、补帧工作流。
- 修正短剧“尾帧续接”能力语义，严格续接只接受 `image_to_video`。
- 记录 eggs 无限画布/短剧能力与影策专用短剧流水线的差异。

## 边界

- Gateway 继续独立维护工作流、模型预检、队列和结果签名。
- ComfyUI 仍是纯推理底座；影策负责项目、分集、镜头、资产、计费、资源和成片。
- 模型权重只从只读 `/model` 建立软链接，不复制到系统盘。
- 不修改生产数据库 schema。
- 新工作流标记为 `candidate`，接入现有 ComfyUI 渠道后由用户先做质量对比。

## 候选工作流

### H3 视频

| ID | 输入 | 参数 |
| --- | --- | --- |
| `h3-r2v-cinematic` | 2–9 张参考图 | Cobijada H3、Ref2V 8-step 768p LoRA 0.75、电影感 H3 LoRA 1.0、`er_sde`、eggs 手动 sigma |
| `h3-r2v-cinematic-upscaled` | 2–9 张参考图 | 在上述基础上接入 MiniMax H3 latent upscaler，再解码输出 |
| `h3-t2v-hq` | 文本 | 官方 H3 FL2VA 8-step、720p 默认、480p–1080p 可选 |
| `h3-i2v-hq` | 首帧 + 文本 | 官方 H3 FL2VA 8-step、720p 默认、480p–1080p 可选 |

所有 H3 流保持 24fps、5–15 秒、原生音轨和现有 8 档画幅。

### 图片

| ID | 来源 | 参数 |
| --- | --- | --- |
| `qwen-image-21-t2i-25step` | eggs `Original_03_Qwen21_T2I` | Qwen Image 2.1 int8、Qwen3VL 8B int8、2.1 VAE、25 步、CFG 1、1MP |
| `krea2-charactercard-two-pass` | eggs `Krea2_CharacterCard` | 已验证同 SHA 的 MoodyAmateur Krea2、10 步 + 1.5x latent + 5 步细化 |
| `image-upscale-omnisr` | 官方后处理蓝图 | OmniSR x4 图片超分 |

### 视频后处理

| ID | 参数 |
| --- | --- |
| `video-frame-interpolation-2x` | eggs 官方 FILM/RIFE 模板，使用 `film_net_fp16.safetensors`，2x 补帧 |

后处理工作流独立于生成流，便于同一条原始结果做“原生 / 放大 / 补帧”对照测试。
`gimmvfi_*` 虽存在于模型仓库，但当前 ComfyUI 核心 `FrameInterpolationModelLoader`
只接受 FILM/RIFE，GIMM 候选已在真实任务失败后退役。

## 分辨率合同

Gateway 统一将短剧分辨率标签映射为 `ResolutionSelector.megapixels`：

- `480p`：0.4 MP，已生产实测。
- `720p`：0.9 MP，候选实测。
- `1080p`：2.0 MP，候选实测；未通过显存与音画稳定验收前保持候选。

`workflowCatalogDefaults` 必须返回 sidecar 声明的完整分辨率选项，而不是只返回默认档。

## 严格尾帧与并行出片

- `tailFrameChain=true` 仅表示模型支持 `image_to_video`，上一段真实尾帧会作为本段 `first_frame`。
- 纯 `reference_to_video` 模型只支持并行/参考生成，不得在 UI 上显示为可严格尾帧续接。
- 历史作品若保存了 R2V + tail-frame，调度仍可安全降级为参考图生成并保留提示，不能导致整部作品停摆。
- 新建和设置保存时，严格尾帧必须选择 I2V 模型；用户切到 R2V 时 UI 应自动改选兼容的 I2V 模型或切到并行出片。

## 渠道发布

- 先部署 Gateway 二进制、软链接和候选 sidecar。
- `/v1/catalog` 必须全部 `compatible=true`。
- 从现有“本地 ComfyUI Gateway”读取新工作流；候选模型仅用于测试对比，不替换现有默认视频模型。
- 明确记录新增模型 ID、来源、SHA、默认参数和回滚方式。

## eggs 界面对照

eggs 2.2.7 的应用事实源是无限画布，而不是影策这种独立短剧后台：

- 画布节点体系包含文本、图片、视频、音频、分镜脚本、分镜行、角色定义和最终成片节点。
- 短剧工作流按“故事输入 → 风格/角色 → 分镜脚本 → 镜头/视频 → 最终成片”组织，支持分镜行绑定图片和视频节点。
- 视频元数据可绑定首帧节点和尾帧节点；H3 另支持 latent 尾帧续写与最多 30 段。
- 资产以全局 `图N`、`S` 声音身份和 `<Picture N>/<Subject N>/<Audio N>` 引用贯穿各段。
- eggs 的 H3 Skill 支持人物、场景、声音资产卡、六字段全参考分镜、跨段状态与检查点，但这些主要是文本导入和数据组织能力。
- eggs 不提供影策同等规模的分集调度、任务计费、服务端审批、版本级采用、资产引用保护和剪映导出后台。

影策应保留专用短剧流水线，同时吸收 eggs 的全局资产编号、固定声音身份、首尾帧绑定和 H3 六字段表达。

## 验收

- Gateway 单元测试覆盖 720p/1080p 绑定与完整目录选项。
- 后端测试覆盖严格尾帧只接受 I2V、R2V 不再伪装为尾帧模型。
- 候选工作流全部通过 `/v1/catalog` 节点和模型预检。
- H3 Cinematic、latent 2x、HQ T2V 1080p、HQ I2V 720p、Qwen 2.1、Krea2
  两阶段、OmniSR 和 FILM 2x 均完成 Gateway 原生真实生成。
- 影策渠道读取到新模型，现有模型和历史任务不丢失。
- 更新架构与执行记录文档。

更完整的 eggs 画布、影策流水线和缓存链路对照见
`docs/local-comfyui/eggs-drama-parity.md`。
