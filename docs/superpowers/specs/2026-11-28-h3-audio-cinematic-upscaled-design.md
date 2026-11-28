# H3 音频电影级镜头设计

## 目标

新增本地 ComfyUI 视频模型 `h3-r2v-audio-cinematic-upscaled`，让用户在人物图、
场景图和参考音频条件下生成 5–15 秒电影级 MV 镜头。模型复用 eggs 已验证的
电影感 H3 LoRA 和 H3 latent 2x 链路，并接入现有 `CHANNEL_000001` 渠道、短剧
分镜、任务中心、进度和取消能力。

该模型是单镜头生成器，不在一次请求中生成完整歌曲 MV。完整 MV 仍由歌曲切段、
逐镜生成和时间线拼接完成。

## 范围

### 本期实现

- 新增 Gateway 工作流 `h3-r2v-audio-cinematic-upscaled`。
- 新增对应 `.config.json` 字段合同。
- 扩展本地 Gateway 集成插件和管理员渠道模型。
- 使用真实平台任务完成生成、资源落库、进度和取消验收。
- 与 `h3-r2v-cinematic-upscaled` 做同人物、同场景、同提示词和同种子的画质对照。

### 本期不包含

- 任意 LoRA 上传、LoRA 选择器或任意 LoRA 强度。
- 20 步电影级音频高档。
- HuMo、InfiniteTalk、WanDancer 或整首歌口型驱动。
- 整首歌曲自动切镜、拼接和成片编排。
- 对 eggs 输出承诺逐像素一致。

## 模型合同

| 项目 | 合同 |
| --- | --- |
| 模型 ID | `h3-r2v-audio-cinematic-upscaled` |
| 展示名 | MiniMax H3 音色电影级 + Latent 2x |
| Provider | `local-comfyui-video` |
| 能力 | `video` |
| 操作 | `reference_to_video` |
| 参考图 | 1–9 张，角色、服装和场景图 |
| 参考音频 | 0–1 段 |
| 参考视频 | 0 段 |
| 蒙版 | 不支持 |
| 时长 | 5–15 秒 |
| 帧率 | 24 fps |
| 画幅 | 1:1、2:3、3:2、3:4、4:3、9:16、16:9、21:9 |
| 基础采样档 | 480p、720p、1080p，最终输出经 latent 2x |

参考音频是可选的音色和听觉条件输入，不承诺原样保留整首歌或提供逐帧口型同步。
最终 MV 应使用原歌曲音轨与生成镜头在时间线中组合。

## 工作流设计

工作流以 `h3-r2v-audio` 的 `MiniMaxH3ReferenceToVideo` 输入合同为基础，并复用
`h3-r2v-cinematic-upscaled` 的质量链路：

1. 加载 H3 REF2VA 基础模型、H3 视频 VAE、H3 音频 VAE 和文本编码器。
2. 将最多 9 张参考图写入 `ref_images.ref_image_0…8`。
3. 将可选参考音频写入 `ref_audios.ref_audio_0`。
4. 使用 eggs 对齐的 10 段 `ManualSigmas`。
5. 使用 REF2V Turbo LoRA，保持 eggs 候选的开关和强度合同。
6. 叠加 `电影感H3-loraV1.0正式版`，强度 1.0。
7. 从放大前的 H3 samples 解码原始生成音频。
8. 将 H3 samples 经 `MiniMaxH3LatentUpscaleWithModel` 做 2x。
9. 只从放大后的 samples 解码视频画面。
10. 将 2x 视频画面与放大前音频重新封装为 H.264/AAC MP4。

音轨必须在 latent 放大前单独解码，避免放大模型改变音频 latent 或破坏音轨。
如果 2x 放大失败，整个任务失败，不静默回退到未放大视频。

音频工作流使用 REF2VA 基础模型，而 eggs 电影档使用 REF2V 基础模型。虽然两者
同属 H3 且现有电影感 LoRA 面向 H3，但仍必须在首个真实生成中确认 LoRA 加载、
samples 形状和 latent 放大兼容。不能仅凭文件名假定兼容；如果真实生成失败，
任务必须明确失败并回到设计评审，不能静默换成无声视频或不带电影感 LoRA 的模型。

## 配置与传输

新增 sidecar 使用 `local-comfyui-video` 协议，字段包括：

- `prompt`
- `reference_image_1…9`
- `reference_audio`
- `aspect_ratio`
- `resolution`
- `duration`
- `fps`
- `seed`

镜像和模型保持固定在工作流中，浏览器不能提交任意节点路径、LoRA 文件或强度。
Gateway 集成插件的 `videoReferences.models` 为这个模型声明最多 9 张参考图。

## 错误处理

- 参考图数量超出 1–9 时在平台和 Gateway 准入层拒绝。
- 参考音频超过 1 段或媒体类型不符时拒绝。
- 缺少必需的工作流节点、UNet、VAE、LoRA 或放大模型时，工作流预检失败。
- ComfyUI 执行错误、结果下载失败或资源持久化失败时，任务返回真实失败。
- 用户取消继续使用现有本地 ComfyUI 取消协议。
- 不因音频链路失败而生成无声视频冒充成功。

## 测试

### 自动测试

- Registry 测试确认新工作流被加载，操作和协议正确。
- 工作流仓库测试确认 1 张和 9 张参考图均可绑定，第 10 张被拒绝。
- 字段合同测试确认 0/1 段参考音频、8 种画幅、分辨率和时长范围。
- JSON 预检确认 `ManualSigmas`、Turbo LoRA、电影感 LoRA、音频解码和 latent 2x
  的连接路径完整。

### 真实生成

- 在远程 ComfyUI 直接执行一个 5 秒候选，确认任务成功且结果可下载。
- 使用 `ffprobe` 确认 H.264 视频流和 AAC 音频流同时存在。
- 使用 9 张参考图和一个参考音频完成一次上限合同测试。
- 用相同人物图、场景图、提示词和种子生成
  `h3-r2v-cinematic-upscaled` 对照镜头。
- 输出完整视频和并排抽帧，交由用户确认电影感和画面一致性。

### 平台 E2E

- `CHANNEL_000001` 中出现新模型且 `available=true`。
- 从创作页提交真实任务，进度可见，任务成功后资源可在平台访问。
- 提交一个可取消任务，确认停止入口和 ComfyUI 队列清理正常。
- 完成后活动任务数和 ComfyUI 队列恢复为 0。

## 部署与回滚

部署前确认当前 Gateway、ComfyUI 和平台活动任务为空，保留现有 Gateway 二进制、
工作流和插件包回滚副本。部署顺序为：

1. 写入并预检新工作流。
2. 构建和安装 Gateway 及集成插件。
3. 重启 Gateway，验证全部工作流兼容。
4. 在渠道中新增并启用模型。
5. 执行真实生成和平台 E2E。

如果画质、音轨或平台 E2E 任一失败，禁用新模型并恢复上一份 Gateway 二进制和
插件包，不影响现有模型。

## 验收标准

- 新模型可从平台画布选择并接收人物、场景参考图和参考音频。
- 输出为 24 fps MP4，包含 H.264 视频和 AAC 音频。
- 输出分辨率符合基础采样档的 latent 2x。
- 画质链路包含 eggs 电影感 LoRA 和 latent 2x，不静默降级。
- 同 source 对照中无明显分辨率、色彩、动态范围或清晰度缺损；最终电影感由用户
  审片确认。
- 现有 H3、音乐、Wan 模型和队列控制无回归。
