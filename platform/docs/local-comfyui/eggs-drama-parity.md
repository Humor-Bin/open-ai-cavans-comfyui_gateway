# eggs 短剧能力与影策架构对照

本文基于 eggs AI Canvas 2.2.7 安装包、其中提取的画布节点、工作流、Bridge
配置及本轮真实 ComfyUI 验证，说明 eggs 的短剧界面能力、影策当前实现、可吸收
部分和不应照搬的边界。

## 结论

eggs 是“无限画布驱动的创作与生成工作台”，短剧能力主要来自画布节点、首尾帧
绑定、工作流预设和 H3 提示词 Skill。影策是“服务端短剧流水线 + 画布精修台”：
分集、剧本、资产、审批、任务、计费、版本、尾帧抽取和成片导出由服务端保存为
事实源。

因此不应把影策替换成 eggs 画布，也不应把 eggs 桌面运行时复制进影策。正确方向
是让独立 ComfyUI Gateway 提供 eggs 已验证的生成能力，影策吸收其资产编号、
稳定声音身份、首尾帧绑定和六字段分镜表达。

## eggs 画布能力

eggs 2.2.7 的画布至少包含以下节点和关系：

| 能力 | eggs 表现 |
| --- | --- |
| 通用媒体 | 文本、图片、视频、音频节点 |
| 分镜 | 分镜脚本节点、可分行的镜头表 |
| 角色与风格 | 角色定义、风格板、参考图节点 |
| 视频衔接 | 视频节点元数据绑定首帧和尾帧节点 |
| 连续镜头 | H3 latent 尾帧续写，可组织约 30 段 |
| 成片 | 最终成片节点和画布内时间线结果 |
| 资产引用 | 全局 `图N`、`(Sx)` 声音身份、`<Picture N>`、`<Subject N>`、`<Audio N>` |

典型链路：

```text
故事输入
→ 风格与角色设定
→ 分镜脚本
→ 镜头图片 / 参考资产
→ 视频节点
→ 最终成片
```

分镜行可以绑定图片和视频节点。首帧、尾帧是显式语义，不应依赖图片数组下标；
多个镜头需要保持一致角色和声音时，提示词通过全局编号引用资产。

## eggs H3 Skill

`H3 + eggs Drama Studio 5.0` 是文本 Skill，并非应用内置的独立短剧后台。它负责：

- 中文可表演剧本。
- 人物、场景、声音资产卡。
- H3 六字段全参考分镜。
- 全局资产编号和稳定声音身份。
- 单 TXT 导入稿、跨段状态和检查点。

这些能力在影策中应落到提示词编译器、资产编号和数据合同，而不是要求用户必须
在画布手工连线。

## 影策当前能力

影策已有专用短剧流水线：

- 小说或剧本导入、分集、剧本、角色、场景、道具、分镜和剧情段。
- 图片、视频、音频任务队列及失败重试。
- 自动审批、人工放行、预算、积分、并发和计费。
- 角色造型、声音样本和参考音频自动选择。
- 段视频版本、结果采用、过期传播和引用保护。
- 服务端 FFmpeg 尾帧抽取、时间线和成片合成。
- 剪映草稿与媒体包导出。
- 画布用于精修和采用，不替代短剧服务端事实源。

当前短剧模型目录与免费画布目录共享渠道能力，但短剧会额外检查：

- 图片模型能否按短剧要求的画幅出图。
- 视频模型能给出的画幅、最长时长、原生音轨和参考素材数量。
- 严格尾帧续接是否真正支持 `image_to_video`。
- R2V 工作流是否有可核对的编号参考图合同。

## 能力对照

| 能力 | eggs | 影策 | 判断 |
| --- | --- | --- | --- |
| 故事到分镜 | 画布与 Skill 驱动 | 服务端分集、剧本和镜头流水线 | 影策保留主链路 |
| 画布精修 | 核心操作面 | 已有媒体节点和短剧采用 | 继续吸收 eggs 交互 |
| 角色一致性 | 风格板、角色节点、全局编号 | 角色资产、造型版本、角色参考图 | 补齐全局编号展示 |
| 声音身份 | `(Sx)`、Audio 资产引用 | 声音库、角色绑定、自动参考音频 | 影策更强，需统一编号 |
| 首尾帧绑定 | 节点级显式绑定 | 字段级 role、服务端尾帧抽取 | 语义已一致 |
| 连续镜头 | H3 latent 尾帧续写 | I2V 尾帧续接，按集顺序调度 | 模型侧继续对齐 H3 |
| 多参考视频 | H3 R2V / 多模态工作流 | R2V、参考音频和多模态合同 | 已具备候选能力 |
| 分辨率与后处理 | 工作流与画布组合 | 渠道规格、独立放大/补帧候选 | 本轮已补齐 |
| 分集调度 | 无同等服务端控制面 | 队列、配额、暂停、重试、游标 | 影策保留 |
| 审批与计费 | 无同等规模后台 | 审批、预算、积分、账单 | 影策保留 |
| 版本与引用保护 | 以画布节点为主 | 服务端版本和资源引用 | 影策保留 |
| 成片交付 | 画布时间线 | 服务端 FFmpeg、剪映导出 | 影策保留 |

## 严格尾帧语义

严格尾帧续接必须同时满足：

1. 视频模型支持 `image_to_video`。
2. 上一段视频已经持久化并成功抽取尾帧。
3. 上一段尾帧以 `first_frame` 角色提交给当前段。
4. 模型合同没有把工作流声明为 `parallel-only`。

纯 `reference_to_video` 模型可以并行生成，但不能显示 `tailFrameChain=true`。
本轮故障不是 ComfyUI 推理失败，也不是普通渠道断网，而是生产渠道模型仍绑定旧
插件发行摘要，导致后端按旧合同把 I2V 误判为不支持严格尾帧。

## eggs 工作流映射

| eggs 能力 | 当前 Gateway 工作流 | 状态 |
| --- | --- | --- |
| H3 高质量 T2V | `h3-t2v-hq` | 候选，1080p 实测 |
| H3 高质量 I2V | `h3-i2v-hq` | 候选，720p 实测 |
| H3 Cinematic R2V | `h3-r2v-cinematic` | 候选，720p 实测 |
| H3 Cinematic + latent 2x | `h3-r2v-cinematic-upscaled` | 候选，480p 输入实测 |
| Qwen Image 2.1 文生图 | `qwen-image-21-t2i-25step` | 候选，实测 |
| Krea2 角色卡两阶段 | `krea2-charactercard-two-pass` | 候选，实测 |
| 图片超分 | `image-upscale-omnisr` | 候选，x4 实测 |
| eggs 官方补帧模板 | `video-frame-interpolation-2x` | 候选，2x 实测 |

eggs 的补帧模板使用 ComfyUI 核心 FILM/RIFE 加载器，不使用
`gimmvfi_*` 权重。GIMM 文件虽然存在于模型仓库，但当前核心加载器不认识该格式；
本轮已将其退役并改用 eggs 官方 `film_net_fp16.safetensors`。

## 结果缓存与读取

当前链路不会在每次播放时重新运行模型，也不会每次从 ComfyUI 临时地址重拉：

```text
ComfyUI output
→ Gateway /view 临时签名地址
→ 影策任务成功时下载一次
→ 写入影策 Resource / 对象存储
→ 任务结果改为 resource:<id>
→ 后续读取 /api/resources/<id>/file
```

ComfyUI 自己的 `output` 是上游工作目录；Gateway 的 `/view` 是代理读取，不承担
长期素材库。影策落盘失败或人工恢复媒体时可能再次从 Gateway 下载，但不会重新
执行生成。

## 参考生图与角色多视图

当前模型能力需要按工作流区分，不能只看“角色卡”名称：

| 工作流 | 输入 | 能否参考生图 |
| --- | --- | --- |
| `krea2-charactercard-two-pass` | 文本提示词 | 否，纯文生图 |
| `qwen-image-edit-2511` | 1 张源图 + 编辑提示词 | 是，单图参考编辑 |
| `qwen-image-edit-2511-multi` | 2 张源图 + 编辑提示词 | 是，双图参考编辑 |
| `image-upscale-omnisr` | 1 张源图 | 是，但只做超分 |

因此可以组合出与 eggs 类似的角色资产链路：

```text
Krea2 两阶段文生图
→ 得到角色单人定妆图
→ Qwen Image Edit 2511 以该图为 reference_image
→ 一次生成正面、侧面、三分面和背面的角色转面图
```

本轮已用上述链路真实生成一张 752×1392 的 2×2 四视图角色板：

```text
Gateway Task: 1add8b05-2430-4d8d-8df6-e1e97535b443
Workflow: qwen-image-edit-2511
Input: yingce/krea2-charactercard_00001_.png
```

本次可复用的英文编辑提示词：

```text
Using the single person in the reference image, create a clean professional
character turnaround sheet. Show four full-body views arranged left to right:
front view, left profile, three-quarter view, and back view. Keep exactly the
same face, hairstyle, clothing, body proportions and colors. Neutral gray studio
background, orthographic presentation, even soft lighting, no text, no labels,
no extra people.
```

当前输出是一张总览图，不自动裁成四个独立素材。需要独立三视图/四视图时有两种
做法：

1. 用同一单人图分别调用三次或四次 Qwen Edit，每次只要求一个角度。
2. 新增图片网格裁切工作流，把角色板裁成独立资源，再绑定角色造型版本。

`qwen-image-edit-2511-multi` 可用于“单人主图 + 一张已确认侧视图”继续生成其他
角度，以提高跨角度一致性。

## 后续建议

1. 在短剧提示词编译器中正式支持 eggs 的全局资产编号和稳定声音身份。
2. 将 H3 六字段分镜作为提示词表达层，不改变影策服务端分镜数据模型。
3. 新建短剧保持严格尾帧只列 I2V；用户选择 R2V 时自动切并行出片。
4. 等候选模型完成质量对比后，再决定哪些改进进入 production 默认参数。
5. 动态 LoRA 继续通过 Gateway allowlist 维护，不接受浏览器传任意路径。
