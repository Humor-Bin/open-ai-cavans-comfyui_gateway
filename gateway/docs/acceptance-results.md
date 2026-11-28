# 本次部署验收记录

> 最新状态（2026-11-26）：Gateway 34/34 compatible，默认 production 25 个；
> 影策公开 33 个媒体模型。`h3-r2v-multimodal` 已由独立插件
> `yingce-comfyui-gateway@1.0.1` 接入，平台任务
> `b84b627f548bcc3cb60639afc7c688b6` 持久化资源
> `443dd8bc6abfdd264973cf497087b8d5`，输出 480×864、24 fps、
> 5.166688 秒、H.264+AAC。以下小节保留历史验收数据。

## 2026-11-25 首轮服务状态

- `dt-net1`：backend、web、PostgreSQL、Redis、yingce-agent 均 healthy。
- readiness：`ready=true`，schema `110`，database/runtime/schema 均可用。
- ComfyUI、Gateway、Gateway 每日备份由 Supervisor 托管并自动重启。
- Gateway `/v1/catalog`：当时为 26 个工作流，全部 `compatible=true`，无缺失节点或模型。
- Gateway 默认 `/models`：当时为 24 个生产模型；另有 2 个候选工作流只在 catalog 中可见。
- 影策公开模型目录：1 个系统渠道、24 个模型，24 个 `available=true`。
- 影策后台已配置 25 条模型记录：24 条启用、1 条候选禁用、未分类为 0。

当前 Gateway 与服务状态是本记录末尾最终验证命令的输出，不以历史构建代替。

## 图片平台任务

统一以英文提示词和 1024×1024 输出进行速度与质量对比。

| 模型 | 影策任务 ID | 结果资源 | 耗时 |
| --- | --- | --- | ---: |
| `qwen-image-2512-t2i` | `61a6090e2f0460e19b201f8e207f7b2f` | `c81307e1874eced138d4678e5247a136` | 基线 |
| `qwen-image-edit-2511` | `ad0776fc2781d1b07641e85a47dbf38a` | `4962495e2a017eee6683a6696f230703` | 基线 |
| `qwen-image-edit-2511-multi` | `d5263b80c2c0275a3aecebeaa46891cb` | `b3e885c97892a763ec35c5d2742e9f45` | 基线 |
| `sdxl-base-t2i` | `d31e636c2ca9ef4d1d75d27f4f80d5ad` | `5411d357327c8722ed699d7ccf756f13` | 20.216 s |
| `sdxl-juggernaut-t2i` | `1e1a57742e09ce37ce8bbb1a348484f8` | `46a1601a79a6c8dda2819b70093e2e0c` | 20.231 s |
| `flux1-schnell-t2i` | `3bd84065212dab3f44fdf29d523c6213` | `30ee0743e93b807277fd530551a1d5a6` | 30.311 s |
| `flux1-dev-t2i` | `170bef8196b541178044f522f1c59fa4` | `76590bd2ed1539762b841921ec656edb` | 35.378 s |
| `z-image-turbo-t2i` | `576e1a99b7ce9a3850980c5de985ef92` | `43bf2ce789a5a5b3d4a8793471523543` | 25.274 s |
| `z-image-turbo-photoreal-lora` | `73e7ea14cf3e31a01711694f85e95c11` | `29a0fdd966975b45ac7fb72f50086c5f` | 10.115 s |
| `krea2-turbo-t2i` | `88b6e06205d02e0a9cef274ef728ec5b` | `d79fc5e15c19eeeff8ce3833879b5fac` | 30.325 s |
| `qwen-image-2512-lightning-4step` | `d7dd90ef77057c711cd6879f0cb93617` | `3aac191f028a991a1a32576cd09ef1b0` | 40.465 s |
| `qwen-image-2512-realism-lora` | `b0d8179b1555b158aa3d271f939c7156` | `aae7ce3f16430b025f2f3de5609b5e2a` | 65.717 s |

图片结果均为 PNG。批次内单次模型加载、提示词编码和采样耗时受 ComfyUI 模型缓存
状态影响，因此这些数据用于同一轮部署的相对比较，不作为 SLA。

## 视频平台任务

| 模型 | 影策任务 ID | 结果资源 | 耗时 | 已验证规格 |
| --- | --- | --- | ---: | --- |
| `h3-t2v` | `55cb871cc57cb09bb2962209e66ed36e` | `ef04ed87e2129be1b9b978463f6cf735` | 基线 | 480×864、24 fps、5.167 s、H.264+AAC |
| `h3-i2v` | `25413807e88d13d639c75f2c49fd4b1c` | `614f6ed0e9a60c4ed6cf391582468d85` | 基线 | 480×864、24 fps、5.167 s、H.264+AAC |
| `h3-i2v-first-last` | `8479025173cc5aeca736279b2a7d92c2` | `28f8c0d028c43defdfa120fe6975bf29` | 基线 | 480×864、24 fps、5.167 s、H.264+AAC |
| `h3-r2v` | `7cea300b6f94dbc654ae096b99e16629` | `40a66f7750250928751c72aee82f001b` | 基线 | 480×864、24 fps、5.167 s、H.264+AAC |
| `h3-r2v-audio` | `9160eb52ce4797c02bf7853a4b615a87` | `69dc8e46bfd19c9236bb91dcdb2140f6` | 基线 | 480×864、24 fps、5.167 s、H.264+AAC |
| `wan21-t2v` | `12da807c37e6c76d50b68a2d09c4d1c3` | `5092a27d758fc77b49969304e400913a` | 151.417 s | 480×864、16 fps、5.0625 s、H.264 |
| `wan22-t2v` | `80505e82e1910ae0d0c4d4ea5a210f69` | `6ca45a79c57db5da39e0e4effc9d0eb5` | 91.037 s | 480×864、16 fps、5.0625 s、H.264 |
| `wan21-i2v` | `a60b4bfc7497fc3dc3fa57563df52b38` | `807e1ec23974389c162ca2dff7e34632` | 485.067 s | 480×864、16 fps、5.0625 s、H.264 |
| `wan22-i2v` | `c28b4481b2025260e1ec316b464b372b` | `5769b66a99b0a8049f5ddc3e562cbb91` | 96.022 s | 480×864、16 fps、5.0625 s、H.264 |

Wan 2.2 横屏验证：

| 任务 ID | 结果资源 | 规格 |
| --- | --- | --- |
| `bc03d1ad4a501f66faf81ceb582a61ec` | `8892cb2d9340ad052a8af07c9daaf2f4` | 864×480、16 fps、5.0625 s、H.264、无音轨 |

## 音频平台任务

| 模型 | 影策任务 ID | 结果资源 | 已验证规格 |
| --- | --- | --- | --- |
| `qwen3-tts-voice-design` | `ceb5dff2dfb19f3ef49ef1797686a2f2` | `1f8712bbb2a9c63f627443d6dc1c4765` | FLAC、24 kHz、单声道、12.137 s |
| `qwen3-tts-serena` | `960b061872f25b3ca955cbde47468b05` | `03769af141e4961d7a1e3a234107df31` | FLAC、24 kHz、单声道、12.217 s |
| `qwen3-tts-ryan` | `67dea91c0e1566837e154c51d6286958` | `02a8d6397d577ea681a0c39ceb0b9acd` | FLAC、24 kHz、单声道、18.457 s |

IP 白名单与 Supervisor 启用后再次提交
`48635c1ad7796249c0cf7c238bc3ee57`，TTS 成功并保存资源
`5113de364271db3ac3ec240fdcb525de`。

## 候选原生验收

`indextts2-voice-clone` 通过 Gateway 原生接口完成参考音色克隆：

```text
Workflow: indextts2-voice-clone
Task: 9c4e5669-c779-4eed-8f4e-ff52ab94fe33
输出: MP3、22.05 kHz、单声道
```

`h3-r2v-multimodal` 已通过 Gateway 原生参考图 + 参考视频 + 参考音色任务。两者均
不进入影策普通模型选择器，因为当前影策插件没有对应媒体输入合同。

## 对比产物

英文统一提示词图片对比：

```text
/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main/.local/cache/local-comfyui-audit/comparison-en/image-comparison-contact-sheet.jpg
```

中文提示词图片对比：

```text
/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main/.local/cache/local-comfyui-audit/candidates/image-comparison-contact-sheet.jpg
```

视频首帧对比：

```text
/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main/.local/cache/local-comfyui-audit/candidates/video-comparison-contact-sheet.jpg
```

平台新增视频样本：

```text
/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main/.local/cache/local-comfyui-audit/platform-expansion/
```

速度结论：

- Z-Image 写实 LoRA 是当前最快且可重复的图片测试项。
- SDXL Base/Juggernaut 稳定在约 20 秒。
- Qwen Lightning 比原始 Qwen 有所加速，但仍有显著模型加载成本。
- FLUX Dev 约 35 秒，适合质量优先而非速度优先。
- Wan 2.2 Lightning 明显快于 Wan 2.1 14B I2V；Wan 2.1 I2V 首轮耗时约 485 秒。

## 历史失败与修复

- 首次 `h3-i2v` 平台测试任务 `85ac75013465702527daed232fc2613f` 在 Gateway
  角色归一修复前失败，错误为“工作流未声明 reference_image 的图片槽位”。
- 修复后新任务成功；历史失败任务没有重放。
- 早期“导入全部模型”产生了协议、能力为空的未分类记录。清理时保留被任务引用的
  记录并逐条配置，未引用占位删除，最终未分类为 0。

## 安全与运维

- 非白名单公网来源访问 `/v1/catalog` 返回 HTTP 403 `forbidden_client`。
- `dt-net1` 出口 IP 可通过白名单访问 `/v1/catalog`，返回 HTTP 200。
- Gateway 被手动终止后由 Supervisor 以新 PID 自动拉起。
- PostgreSQL 备份恢复到临时库成功，演练后临时库已删除。
- `dt-net1` 已安装每日 03:20 的数据库备份 cron。
- Gateway 二进制本地和远端 SHA-256 必须一致，并由源码包和发布校验值复核。

## 未完成的外部操作

云安全组属于云控制台配置，服务器内无法证明其最终规则。仍需在控制台确认 8188
仅允许 `dt-net1` 出口 IP；应用层白名单已先行阻断非授权调用。

## 最终发布验证

本轮最终二进制：

```text
size: stripped static linux/amd64 ELF
sha256: ea7410489d542e69115a6bab5790a12615de8e426c04096c001b8baabbf46542
```

验证结果：

```text
gofmt: clean
go test ./... -count=1: PASS
go vet ./...: PASS
deploy/*.sh bash -n: PASS
Gateway /v1/catalog: 26 workflows, compatible=26
Gateway /models: production=24
Gateway /models?include_candidates=1: all=26
Gateway /v1/queue: pending=0, running=0
Supervisor: ComfyUI RUNNING, Gateway RUNNING, backup RUNNING
外部非白名单 /v1/catalog: HTTP 403 forbidden_client
dt-net1 到公网 Gateway /v1/catalog: HTTP 200, compatible=26/26
影策公开模型目录: channels=1, models=24, available=24
影策 channel_models: total=25, enabled=24, disabled=1, uncategorized=0, unconfigured=0
```

源码发布包：

```text
comfyui-gateway-production-20261125.tar.gz
comfyui-gateway-production-20261125.tar.gz.sha256
```

同一源码包已保存在本机缓存、`comfyui:/shortdrama/backups/` 和
`dt-net1:/shortdrama/backups/`，三处 SHA-256 一致。升级前 Gateway 备份位于：

```text
comfyui:/shortdrama/backups/comfyui-gateway-20261125-105225.tar.gz
```

## 2026-11-26：eggs 候选与尾帧合同复验

Gateway 目录共有 34 个工作流，`/v1/catalog` 返回 `compatible=34/34`，无缺失节点
或模型。默认 `/models` 仍为 24 个生产工作流，include-candidates 为 34 个。

本轮真实任务：

| 工作流 | Gateway Task | 输出 |
| --- | --- | --- |
| `image-upscale-omnisr` | `64f34bc8-abab-4bc2-a232-b8ebe11af7cb` | PNG 7296×4096 |
| `h3-t2v-hq` 1080p | `6d2fc756-861d-4036-8054-b6a50182e47c` | 1920×1088、24 fps、5.167 秒、H.264+AAC |
| `h3-i2v-hq` 720p | `c7a954d0-159e-4950-9779-12e1c0f722e7` | 1280×736、24 fps、5.167 秒、H.264+AAC |
| `h3-r2v-cinematic-upscaled` | `bf8e380f-678a-4201-b4e7-35cdb187b1c3` | 1728×960、24 fps、5.167 秒、H.264+AAC |
| `video-frame-interpolation-2x` | `5bddaed6-a41c-4657-b56b-9c4319b7372d` | 1728×960、48 fps、5.143 秒、H.264+AAC |

此前窗口内的 `h3-r2v-cinematic` 720p 任务为
`4ecf066a-4fbf-4e62-bab1-c013fb74bb26`，输出 1280×736、24 fps、5.167 秒。
Qwen Image 2.1 与 Krea2 两阶段也已真实成功。

补帧修复：

- 初次候选错误地从 `/model` 选择了 `gimmvfi_f_arb_lpips_fp32.safetensors`，
  核心加载器不支持该架构。
- `ComfyMathExpression` 的 2x 帧率曾错误连接 INT 输出，`CreateVideo.fps` 要求
  FLOAT；已改为输出索引 0 并增加回归测试。
- `.pt` TorchScript FILM 不兼容 `weights_only=True`。
- 最终改用 eggs 官方 `film_net_fp16.safetensors`，实际输出 48 fps 并保留音轨。

生产短剧合同：

- AutoDL 插件已安装 2.6.2，包摘要
  `b2faf177afde6890c0061add5722ca3d2d0d19028ef423fb072fced39b7da4fd`。
- `h3-i2v`、`h3-i2v-hq`、`wan21-i2v` 和 `wan22-i2v` 的
  `tailFrameChain=true`。
- `h3-r2v-cinematic`、`h3-r2v-cinematic-upscaled` 不再报编号图缺失，且保持
  `tailFrameChain=false`，只能并行/参考生成。
- 根因是渠道模型仍绑定 2.6.1 或 2.5.1 的协议摘要，而非 ComfyUI 推理或渠道断线。

运维：

- 发现 Gateway Supervisor 项为 FATAL、实际由手工进程占用 8188。已平滑替换为
  `shortdrama-comfyui-gateway RUNNING`，父进程为 Supervisor。
- Gateway 每次修改 sidecar 后必须重启，不能只替换 JSON 文件。

## 2026-11-29：H3 音频电影级与 Latent 2x

新增候选 `h3-r2v-audio-cinematic-upscaled`，使用 REF2VA 音频基础模型、
eggs 对齐的 10 段 `ManualSigmas`、REF2V Turbo 分支、
`电影感H3-loraV1.0正式版` 1.0 和 H3 latent 2x。生成音频在放大前从节点
`125` 解码，视频在放大后从节点 `903` 解码，随后重新封装。

Gateway 预检结果为 `compatible=true`，无缺失模型文件或节点类型。实际任务：

| 工作流 | Gateway Task | 输入 | 输出 |
| --- | --- | --- | --- |
| `h3-r2v-audio-cinematic-upscaled` | `fb4bd912-c62c-4d1b-9d6b-9ac2a65a0db3` | 1 图 + 1 音色 | 1728×960、24 fps、5.167 秒、H.264+AAC |
| `h3-r2v-audio-cinematic-upscaled` | `cf0b393f-e4d0-4646-b3df-9d6757d140fb` | 9 图 + 1 音色 | 1728×960、24 fps、5.167 秒、H.264+AAC |
| `h3-r2v-cinematic-upscaled` | `e4ea8b90-dec5-4498-b590-0fcd7b932e7e` | 2 图，同图同种子 | 1728×960、24 fps、5.167 秒、H.264+AAC |

文件摘要：

| 文件 | SHA256 |
| --- | --- |
| `eggs-baseline.mp4` | `4d00d6c0396c6be4799f52c493664cb958e7974c596cd13e2c8eb731067b3f3a` |
| `audio-cinematic.mp4` | `a58d87f085b7e5ee577c5e379b7da259c28ac3e2b0ba6545a08b00915f494f10` |
| `audio-cinematic-9ref.mp4` | `4fbe3104e7c85e2865e9a5d95faa7fe96c23d0c1278853bd2d2e2f3fb6d79787` |
| `contact-sheet.png` | `bf551dcc39d69d7a1c125a1bd230de5c86d9e9126aab722dcd3bb1123d6114c8` |

三帧对照图第一行为 eggs 基准，第二行为音频电影级模型。两者均为 1728×960、
24 fps 和 H.264+AAC，未出现分辨率塌缩、帧损坏、无音轨或严重色彩偏移。
音频模型使用 REF2VA 基础模型，而 eggs 电影档使用 REF2V 基础模型；两者共享
电影感和放大后处理链路，但不承诺逐像素一致。最终电影感由平台审片确认。
