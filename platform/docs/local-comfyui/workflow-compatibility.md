# 工作流兼容性矩阵

本矩阵来自 eggs AI Canvas 2.2.7 实际安装目录和 ComfyUI `/object_info` 审计。

## 总体结论

- eggs 主程序中的工作流可以直接作为编译后 API Graph 使用。
- 当前安装没有模型权重，因此“节点完整”不等于“可以生成”。
- `Local_Qwen21_*` 和 `Original_03` 使用 `UnetLoaderGGUF`，但当前 `/object_info` 没有该节点。
- `Original_05` 依赖 TE_MAN 和 TE-Speed Windows `.pyd`，不能直接迁入 Linux。
- 推荐从 ComfyUI 官方 Qwen 2512 / Edit 2511 和 MiniMax H3 模板重建正式工作流。

## 已迁移并实测

以下工作流已放入正式目录，节点全部存在于优云 `/object_info`，且已通过 Gateway 真实生成：

| 工作流 ID | 来源 | 模型 | 结果 |
| --- | --- | --- | --- |
| `qwen-image-2512-t2i` | ComfyUI 官方 2512 模板 | Qwen Image 2512 FP8 | 1024×1024 PNG |
| `qwen-image-edit-2511` | ComfyUI 官方 2511 模板裁剪 | Qwen Image Edit 2511 FP8 Mixed | 1024×1024 PNG |
| `qwen-image-edit-2511-multi` | ComfyUI 官方 2511 双图模板 | Qwen Image Edit 2511 FP8 Mixed | 1024×1024 PNG |
| `h3-t2v` | ComfyUI 官方 H3 T2V | H3 FL2VA + 8-step Turbo | 480×864、24 fps、含音轨 |
| `h3-i2v` | ComfyUI 官方 H3 I2V | H3 FL2VA + 8-step Turbo | 480×864、24 fps、含音轨 |
| `h3-r2v` | ComfyUI 官方 H3 R2V | H3 REF2VA + 4-step Turbo | 480×864、24 fps、含音轨 |
| `h3-i2v-first-last` | ComfyUI H3 I2V 官方输入扩展 | H3 FL2VA + 8-step Turbo | 合同测试通过，待独立 GPU 实跑 |
| `h3-r2v-audio` | ComfyUI H3 R2V + 可选 `LoadAudio` | H3 REF2VA + 4-step Turbo | 4 张参考图、无参考音频：480×864、24 fps、10.125 秒、H.264+AAC |
| `h3-r2v-multimodal` | ComfyUI H3 R2V + `LoadVideo` / `GetVideoComponents` / `LoadAudio` | H3 REF2VA + 4-step Turbo | 多模态参考：480×864、24 fps、5.167 秒、H.264+AAC；已通过影策独立插件正式渠道 E2E |
| `sdxl-base-t2i` | ComfyUI `CheckpointLoaderSimple` 标准文生图 | SDXL Base 1.0 | 1024×1024 PNG，约 23 秒 |
| `flux1-schnell-t2i` | ComfyUI FLUX 标准节点 | FLUX.1 Schnell FP8 | 1024×1024 PNG，约 21 秒 |
| `wan21-t2v` | ComfyUI Wan 2.1 核心节点 | Wan 2.1 T2V 1.3B FP16 | 480×864、16 fps、5.06 秒 |
| `wan21-i2v` | ComfyUI `WanImageToVideo` | Wan 2.1 I2V 14B FP8 | 480×864、16 fps、5.06 秒 |

所有作者示例素材路径已从正式 API Graph 清空。模型全路径来自优云 `/object_info` 加载器枚举。

## eggs 对齐候选

以下工作流以 `candidate` 状态进入 Gateway `/v1/catalog`，并已导入现有
ComfyUI 渠道供质量对比；它们不替换默认生产模型。

| 工作流 | 来源 | 真实结果 |
| --- | --- | --- |
| `h3-t2v-hq` | 官方 H3 FL2VA 8-step | 1920×1088、24 fps、5.167 秒、H.264+AAC |
| `h3-i2v-hq` | 官方 H3 FL2VA 8-step | 1280×736、24 fps、5.167 秒、H.264+AAC |
| `h3-r2v-cinematic` | Cobijada + Ref2V Turbo 4-step 1.0 + 电影感 LoRA + ManualSigmas 10 区间 | 1280×736、24 fps、5.167 秒、H.264+AAC |
| `h3-r2v-cinematic-upscaled` | Cinematic + H3 latent 2x | 1728×960、24 fps、5.167 秒、H.264+AAC |
| `qwen-image-21-t2i-25step` | eggs `Original_03` | 25 步、CFG 1，真实 PNG |
| `krea2-charactercard-two-pass` | eggs CharacterCard | 纯文生图两阶段 latent 放大，真实 PNG；不接受参考图 |
| `image-upscale-omnisr` | ComfyUI 官方后处理 | 7296×4096 PNG |
| `video-frame-interpolation-2x` | eggs 官方 FILM 模板 | 1728×960、48 fps、5.143 秒、保留音轨 |

补帧必须使用 `film_net_fp16.safetensors`。`gimmvfi_*` 权重虽然存在于模型仓库，
但当前核心加载器只接受 FILM/RIFE，不能作为可用工作流发布。视频帧率来自
`ComfyMathExpression` 的 FLOAT 输出；连接 INT 输出会被 ComfyUI prompt 校验拒绝。

## 工作流矩阵

| 工作流 | 能力 | 节点状态 | 跨平台风险 | 迁移建议 |
| --- | --- | --- | --- | --- |
| `Krea2_CharacterCard` | 图片 | 完整 | 低 | 保留参数映射，替换官方模型 |
| `Krea2_Dual` | 图片 | 完整 | 低 | 保留参数映射，替换官方模型 |
| `Local_H3_4070Ti` | 视频 | 完整 | 低 | 作为低显存参考，正式使用官方 H3 模板 |
| `Original_01_H3_Multitrack_SinglePass` | 视频 | API 版完整 | 中，GPL 节点 | 保留多轨思路，不复制 UI |
| `Original_03_Qwen21_T2I` | 图片 | 缺 `UnetLoaderGGUF` | 中 | 改用当前可用的 Qwen Image 2512 T2I |
| `Original_05_Qwen21_Unified` | 图片 | Windows 节点完整 | 高，私有 `.pyd` | 不直接迁移，重写为官方 Qwen 编辑流 |
| `Original_06_Qwen21_HighResInpaint` | 图片 | 完整 | 中，GPL 节点 | 保留为可选局部重绘 |
| `Local_Qwen21_1img` | 图片 | 缺 `UnetLoaderGGUF` | 中 | 改用 Qwen Image Edit 2511 单图模板 |
| `Local_Qwen21_2img` | 图片 | 缺 `UnetLoaderGGUF` | 中 | 使用官方 Qwen 多图编辑模板 |
| `Local_Qwen21_3img` | 图片 | 缺 `UnetLoaderGGUF` | 中 | 使用官方 Qwen 多图编辑模板 |
| `Local_Qwen21_4img` | 图片 | 缺 `UnetLoaderGGUF` | 中 | 使用官方 Qwen 多图编辑模板 |
| `Local_Qwen21_5img` | 图片 | 缺 `UnetLoaderGGUF` | 中 | 使用官方 Qwen 多图编辑模板 |
| `Z-Image` | 图片 | 缺 rgthree、Inspire | 中 | 用 ComfyUI 官方 Z-Image 模板替代 |
| `Qwen3-TTS 音色生成` | 音频 | eggs 节点完整；优云待安装 | 低 | 安装 `flybirdxx/ComfyUI-Qwen-TTS@1.0.7` 后按新 schema 建正式图 |
| `IndexTTS2 声音克隆` | 音频 | eggs 节点完整；优云待安装 | 中，模型许可需审查 | 安装 `yolain/ComfyUI-Easy-IndexTTS2@1.0.1` 并裁成单音色正式图 |
| `original-1.json` | 视频 UI | 缺 `MiniMaxH3HybridLoader` | 高 | 仅作行为参考 |
| `original-2.json` | 图片 UI | 缺 Qwen3_VQA、GGUF、pysssss | 高 | 不迁移 |
| `original-3.json` | 图片 UI | 缺 `UnetLoaderGGUF` | 中 | 改用官方 Qwen 模板 |
| `original-4.json` | 图片 UI | 缺 GGUF 和子图节点 | 中 | 改用官方 Qwen 编辑模板 |

## 视频参数与媒体契约

本地 ComfyUI 视频模型共用 `local-comfyui-video` 协议，但工作流不是同一套输入。平台能力、Gateway sidecar 和实际 API Graph 必须同时满足下表；只修其中一层会造成“页面可选、提交后 400/422”的假可用状态。

| 工作流 | operation | 图片槽位 | 参考视频 | 参考音频 | 比例 | 画质 | 帧率 | 时长 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `h3-t2v` | `text_to_video` | 0 | 0 | 0 | 8 档 | 0.4 MP / 480p | 24 fps | 5–15 秒 |
| `h3-i2v` | `image_to_video` | 首帧 1 | 0 | 0 | 8 档 | 0.4 MP / 480p | 24 fps | 5–15 秒 |
| `h3-i2v-first-last` | `image_to_video` | 首帧 + 尾帧 = 2 | 0 | 0 | 8 档 | 0.4 MP / 480p | 24 fps | 5–15 秒 |
| `h3-r2v` | `reference_to_video` | 2–9 | 0 | 0 | 8 档 | 0.4 MP / 480p | 24 fps | 5–15 秒 |
| `h3-r2v-audio` | `reference_to_video` | 1–9 | 0 | 0–1 | 8 档 | 0.4 MP / 480p | 24 fps | 5–15 秒 |
| `h3-r2v-multimodal` | `reference_to_video` | 1–9 | 1 | 0–1 | 8 档 | 0.4 MP / 480p | 24 fps | 5–15 秒 |
| `wan21-t2v` | `text_to_video` | 0 | 0 | 0 | 8 档 | 0.4 MP / 480p | 16 fps | 5–15 秒 |
| `wan21-i2v` | `image_to_video` | 首帧 1 | 0 | 0 | 8 档 | 0.4 MP / 480p | 16 fps | 5–15 秒 |

比例档位来自两台 ComfyUI 自带 `ResolutionSelector` 的实际枚举：

```text
1:1, 2:3, 3:2, 3:4, 4:3, 9:16, 16:9, 21:9
```

短剧作品仍只开放产品定义的 `9:16 / 16:9 / 1:1 / 3:4 / 4:3`；`2:3` 与 `3:2` 只供自由画布使用，不能据此假设自动短剧支持全部 8 档。

`resolution=480p` 会确定性写成 `ResolutionSelector.megapixels=0.4`；
`720p` 对应 0.9 MP，`1080p` 对应 2.0 MP。Wan 的 `480p 9:16` 等复合标签会先
提取清晰度档位，再由标签里的画幅设置 `aspect_ratio`，不再因标签含比例而绑定失败。
生产默认 H3/Wan 仍使用已验证的 480p；H3 HQ 候选已真实验证 720p 和 1080p。
其余模型扩展到更高档前仍需逐项验证输出尺寸、耗时、显存和音画稳定性。

### 本轮共性缺陷

1. 8 个视频工作流曾共用 9 图、3 视频、3 音频和三种 operation 的协议级默认值，导致模型能力与 sidecar 不一致。现已按工作流 ID 逐项收敛。
2. sidecar 已声明 `fps`，但视频能力没有帧率字段，实际只能依赖图内默认值。现已增加 `videoFPS` 能力参数和请求传递；H3 显式发送 24 fps，Wan 显式发送 16 fps。
3. sidecar 没有映射 `ResolutionSelector.megapixels`，`vquality` 只能通过“恰好相同”的工作流默认值生效。现已增加 `resolution -> megapixels` 绑定和 480p 换算。
4. `h3-r2v-audio` 曾强制独立参考音频。现已改为可选；没有声音样本时仍保留 H3 原生音轨。
5. `h3-r2v-multimodal` 的独立参考音频也改为可选；参考视频仍是该工作流的必要输入，能力合同新增 `minVideos=1`，避免只带图片时通过预检后卡在 Gateway。
6. 历史作品若从支持 I2V 的模型换成只支持 R2V 的模型，原逻辑仍强制把上一段尾帧作为首帧。现改为继续使用本段参考图独立生成并给出降级提示；严格尾帧连续仍要求选择支持 `image_to_video` 的模型。
7. 插件文件升级后，渠道模型仍可能显式绑定旧发行摘要。短剧能力按绑定摘要读取，
   因此升级插件后必须确认每条模型的 `protocolRelease`，不能只看插件中心版本。
8. R2V 目录预检必须核对编号参考图合同；I2V 严格尾帧必须由逐模型
   `dramaTailFrameByModel` 覆盖，而不是把协议默认值统一设为可续接。

## 节点包

实际安装的节点包：

```text
ComfyUI_essentials
ComfyUI_UltimateSDUpscale
ComfyUI-Apt_Preset
ComfyUI-Easy-IndexTTS2
ComfyUI-Easy-Media
ComfyUI-Inpaint-CropAndStitch
ComfyUI-KJNodes
ComfyUI-qwenmultiangle
ComfyUI-Qwen-TTS-eggs
ComfyUI-VideoHelperSuite
eggs_engine_recovery
eggs_memory_policy
TE_MAN
TE-Speed-QwenImage21
TE-Speed-VOSR2
```

## 不建议迁移

- `TE_MAN`：许可证明确禁止复制、修改和衍生发布。
- `TE-Speed-QwenImage21` 和 `TE-Speed-VOSR2`：当前交付为 Windows `.pyd`。
- eggs 的 Python 运行时、主程序、SQLite 数据库和 WebView 数据。
- 需要 `UnetLoaderGGUF` 但未随包安装该节点的旧工作流。
- eggs TTS Bridge 中包含多个空参考音频槽和并行输出的整图；迁移时只保留实际需要的单语音路径。

