# 模型步数与采样合同

本文以 `gateway/workflows/*.json` 的实际执行节点为准，不根据文件名或“高质量”标签推断。

## 当前新增 / eggs 对齐工作流

| 模型 / 工作流 | 当前实际采样 | eggs 原始工作流 | 对比 |
| --- | --- | --- | --- |
| `h3-t2v-hq` | 8 步，24 fps；Turbo LoRA 开启 | 官方 H3 T2V | 与普通 H3 T2V 同为 8 步，HQ 主要提高分辨率 |
| `h3-i2v-hq` | 8 步，24 fps；Turbo LoRA 开启 | 官方 H3 I2V | 与普通 H3 I2V 同为 8 步，HQ 主要提高分辨率 |
| `h3-r2v-cinematic` | `ManualSigmas` 10 个采样区间；REF2V Turbo 4-step LoRA 1.0 | `Original_01` 为同一组 10 区间；REF2V Turbo 8-step 768p LoRA 0.75 | sigma 区间一致；基础/加速 LoRA 档位不同 |
| `h3-r2v-cinematic-upscaled` | 先完成上述 10 区间采样，再做 latent 2x | `Original_01` + 后处理 | sigma 区间一致；放大阶段不增加采样步 |
| `h3-r2v-audio-cinematic-upscaled` | 音频档 10 区间采样、电影感 LoRA，再做 video latent 2x | `Original_01` 画质后处理 + H3 REF2VA 音频条件 | 音轨在放大前解码；基础模型为 REF2VA |
| `h3-r2v-audio-cinematic-upscaled-source-audio` | 与上一行相同，但最终视频音轨使用 `LoadAudio` 源片段 | 电影级图像质量 + 源歌曲保留 | 不使用 H3 生成音轨 |
| `h3-first-frame-audio-cinematic-tail-chain` | 首帧 FL2VA 条件 + 同段音频 Guide；10 区间采样、电影感 LoRA；video latent 2x | 电影级图像质量 + 源歌曲驱动与保留 | 无固定尾帧；画布用真实尾帧串联下一镜 |
| `qwen-image-21-t2i-25step` | 25 步，CFG 1 | `Original_03_Qwen21_T2I` 25 步，CFG 1 | 一致 |
| `krea2-charactercard-two-pass` | 主采样 10 步 + 细化 5 步，共 15 次采样 | `Krea2_CharacterCard` 10 + 5 | 一致 |
| `image-upscale-omnisr` | 无扩散采样 | 无 | 纯模型放大 |
| `video-frame-interpolation-2x` | 无扩散采样 | eggs FILM 模板 | 纯插帧，输出帧率为源片 ×2 |

`h3-r2v-cinematic*` 的实际采样量由 `ManualSigmas` 的 11 个 sigma 边界决定，
即 10 个采样区间。当前工作流接的是 `REF2V Turbo 4-step` LoRA 1.0；eggs
`Original_01` 接的是 `REF2V Turbo 8-step 768p` LoRA 0.75。文件名和 LoRA
档位都不能代替实际调度器计数，也不应把两个配方称为完全一致。

## 全量图片工作流

| 模型 | 实际步数 | CFG / 分支 | 说明 |
| --- | ---: | --- | --- |
| `flux1-schnell-t2i` | 4 | CFG 1 | Schnell 蒸馏模型 |
| `flux1-dev-t2i` | 20 | CFG 1 | FLUX Dev |
| `sdxl-base-t2i` | 30 | CFG 7 | `dpmpp_2m + karras` |
| `sdxl-juggernaut-t2i` | 30 | CFG 7 | `dpmpp_2m + karras` |
| `z-image-turbo-t2i` | 8 | CFG 1 | `res_multistep` |
| `z-image-turbo-photoreal-lora` | 8 | CFG 1 | 固定真实皮肤 LoRA 0.65 |
| `krea2-turbo-t2i` | 10 | CFG 1 | `euler + beta` |
| `qwen-image-2512-t2i` | 50 | CFG 4 | Lightning 开关关闭 |
| `qwen-image-2512-lightning-4step` | 4 | CFG 1 | Lightning 开关开启 |
| `qwen-image-2512-realism-lora` | 50 | CFG 4 | 基础 Qwen + 写实 LoRA 0.65；Lightning 开关关闭 |
| `qwen-image-edit-2511` | 40 | CFG 4 | 4-step Edit LoRA 开关关闭 |
| `qwen-image-edit-2511-multi` | 40 | CFG 4 | 双图编辑，4-step LoRA 开关关闭 |
| `qwen-image-21-t2i-25step` | 25 | CFG 1 | eggs Qwen 2.1 |
| `krea2-charactercard-two-pass` | 10 + 5 | CFG 1 / 1 | 两次 KSampler |
| `image-upscale-omnisr` | 0 | — | 无采样 |

## 全量视频工作流

| 模型 | 实际步数 | LoRA / 调度 | 说明 |
| --- | ---: | --- | --- |
| `h3-t2v` | 8 | H3 FL2V Turbo 8-step | 官方模板 Turbo 分支 |
| `h3-t2v-hq` | 8 | H3 FL2V Turbo 8-step | 更高输出分辨率，不增加步数 |
| `h3-i2v` | 8 | H3 FL2V Turbo 8-step | 单首帧 |
| `h3-i2v-first-last` | 8 | H3 FL2V Turbo 8-step | 首尾帧 |
| `h3-i2v-hq` | 8 | H3 FL2V Turbo 8-step | 更高输出分辨率，不增加步数 |
| `h3-r2v` | 4 | H3 REF2V Turbo 4-step | `h3-r2v` |
| `h3-r2v-audio` | 4 | H3 REF2V Turbo 4-step | 参考图 + 可选音色 |
| `h3-r2v-multimodal` | 4 | H3 REF2V Turbo 4-step | 图片 + 视频 + 可选音色 |
| `h3-r2v-cinematic` | 10 | REF2V Turbo 4-step 1.0 + 电影感 LoRA 1.0；`ManualSigmas` | sigma 对齐 eggs；加速 LoRA 不同 |
| `h3-r2v-cinematic-upscaled` | 10 | 同上，之后 latent 2x | sigma 对齐 eggs；加速 LoRA 不同 |
| `h3-r2v-audio-cinematic-upscaled` | 10 | REF2VA + REF2V Turbo + 电影感 LoRA 1.0；之后 video latent 2x | 音轨从放大前 samples 单独解码 |
| `h3-r2v-audio-cinematic-upscaled-source-audio` | 10 | 同上；CreateVideo 直接使用源音频节点 | 源音频驱动口型并原样封装 |
| `h3-first-frame-audio-cinematic-tail-chain` | 10 | FL2VA 首帧模型 + FL2V Turbo 8-step LoRA 0.75 + 电影感 LoRA 1.0；之后 video latent 2x | `MiniMaxH3AddGuide` 用当前镜音频；CreateVideo 直接使用同一源音频 |
| `mv-lipsync-wan22-s2v` | 20 | CFG 5，`uni_pc`，Wan 2.2 S2V | 角色图 + H3 控制视频 + 音频；16 fps，5–8 秒 |
| `wan21-t2v` | 30 | CFG 6，`uni_pc` | Wan 2.1 |
| `wan21-i2v` | 20 | CFG 6，`uni_pc` | Wan 2.1 |
| `wan22-t2v` | 4 | 高噪声 2 + 低噪声 2 | 两个 4-step LoRA 分阶段 |
| `wan22-i2v` | 4 | 高噪声 2 + 低噪声 2 | 两个 4-step LoRA 分阶段 |
| `video-frame-interpolation-2x` | 0 | FILM 插帧 | 无扩散采样 |

音频模型不使用扩散步数；图片放大和视频插帧也不使用扩散采样步数。

## 当前是否可由用户调整

当前 sidecar 没有声明 `steps`、`cfg`、`sampler` 或 `scheduler` 字段，因此：

- 影策前端不显示步数输入框。
- 渠道模型能力无法覆盖步数。
- 普通任务请求不能携带步数。
- 实际步数固定在工作流 JSON 中。

要调整，目前需要修改具体 workflow JSON，并重新执行预检和真实生成。

## 推荐调整方式

优先创建独立候选 workflow，不建议直接覆盖正在使用的生产工作流：

| 目标 | 推荐做法 |
| --- | --- |
| H3 T2V/I2V 真正高质量 | 关闭 Turbo 开关，使用官方 20 步基础分支，创建 `*-full20` 候选 |
| H3 R2V（普通、音频、多模态）高质量 | 关闭 Turbo，使用 20 步基础分支，创建 `h3-r2v-full20` 等候选 |
| Cinematic 更多步 | 新增 `ManualSigmas` 候选，例如 12/16 个区间；同 seed 对比 |
| Qwen 2.1 更多步 | 新建 30/40-step 候选，CFG 保持 1 |
| SDXL 微调 | 新建 35-step 候选，CFG 和 sampler 保持一致 |
| Wan 2.1 | 分别测试 T2V 30→35/40、I2V 20→25/30 |
| Lightning/Turbo/LightX2V | 通常不要盲目翻倍；这些 LoRA 为低步数训练，先测 1.25x/1.5x |

## H3 20 步质量预设

已新增固定质量档，全部关闭 Turbo LoRA 并使用 H3 基础模型 20 步，
不向前端开放任意步数：

| 工作流 | 输入合同 | 采样 |
| --- | --- | --- |
| `h3-t2v-quality20` | 文生视频 | 20 步基础模型 |
| `h3-i2v-quality20` | 1 张首帧 | 20 步基础模型 |
| `h3-i2v-first-last-quality20` | 2 张首尾帧 | 20 步基础模型 |
| `h3-r2v-quality20` | 2–9 张参考图 | 20 步基础模型 |
| `h3-r2v-audio-quality20` | 1–9 张参考图，0–1 音频 | 20 步基础模型 |
| `h3-r2v-multimodal-quality20` | 1–9 图，1 视频，0–1 音频 | 20 步基础模型 |
| `h3-r2v-cinematic-quality20` | 2–9 张参考图 | 20 步基础模型 + 电影感 LoRA |

Cinematic 质量档不再使用 10 段 `ManualSigmas`，而是切换基础模型并使用
`BasicScheduler(steps=20)`；原 10 区间 eggs 候选继续保留，用于配方对照。

## 增加步数选择器

如果希望用户直接选择步数，需要同时完成：

1. Gateway 增加 `steps`/`cfg` 参数绑定和安全范围。
2. workflow sidecar 声明字段。
3. 影策模型能力增加对应参数和价格档。
4. 前端展示并校验参数。

更推荐“步数预设即模型”：例如 `h3-t2v-hq20`、`h3-r2v-cinematic12`。
这样模型 ID 和任务历史能明确对应固定工作流，不引入任意参数组合。

`h3-r2v-cinematic*` 的 `BasicScheduler` 整数步数开关不在当前
`SamplerCustomAdvanced.sigmas` 的引用路径上。该工作流调整采样量必须替换
`ManualSigmas`；只切换 Turbo 模型分支只改变 LoRA，不改变 10 个区间。
