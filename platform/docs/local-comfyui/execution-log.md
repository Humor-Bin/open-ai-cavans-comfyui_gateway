# 执行记录

## 2026-11-27：20 步 H3 编号参考图热修复

- 现象：新增 7 个 H3 20 步候选在创作状态中提示“未声明可编号的参考图”。
- 根因：渠道能力合同正确，但生产内置 `autodl-comfyui` 仍为 2.5.1，
  `videoReferences.models` 未声明新的 `quality20` 模型 ID。
- 修复：发布 `autodl-comfyui@2.6.3`，为 I2V、首尾帧、R2V、音色、多模态和
  Cinematic 20 步档补齐参考容量；`h3-i2v-quality20` 标记为严格首帧续接。
- 后端本地 H3 图片角色归一化同步覆盖全部 20 步模型，避免 reference_image
  与 first_frame/last_frame 错位。
- 回归测试覆盖插件源清单、打包产物和本地 ComfyUI 图片角色。

## 2026-11-26：H3 20 步质量档与创作提交提示修复

- 保留原 4/8 步快档，新增 7 个关闭 Turbo 的 H3 20 步候选。
- Cinematic 20 步质量档改用基础模型 + 电影感 LoRA + `BasicScheduler(20)`；
  原 10 区间 `ManualSigmas` 配方保留为独立对照。
- Gateway 41/41 工作流预检通过，7 个质量档已导入影策本地 GPU 渠道。
- 创作页提交判定提取为纯函数，单图 I2V、两图 R2V、图+视频多模态和空提示
  分别显示明确原因，不再把模型缺素材统一显示为“输入创作想法后即可生成”。

## 2026-11-26：工作流采样步数与 LoRA 分支审计

- 直接从 Gateway API Graph 读取 `KSampler.steps`、`BasicScheduler.steps`、
  `KSamplerAdvanced` 和 `ManualSigmas`，不按模型名称推断。
- `h3-t2v-hq`、`h3-i2v-hq` 实际都是 H3 FL2V Turbo 8-step；HQ 与普通模型的差异
  主要是输出分辨率，不是增加步数。
- `h3-r2v`、`h3-r2v-audio`、`h3-r2v-multimodal` 为 REF2V Turbo 4-step。
- `h3-r2v-cinematic` 和 upscaled 使用与 eggs `Original_01` 相同的手动 Sigma，
  共 10 个采样区间；LoRA 文件名中的 `8step` 不是实际调度器步数。
- 当前 Cinematic 实际接 REF2V Turbo 4-step LoRA 1.0；eggs `Original_01`
  接 REF2V Turbo 8-step 768p LoRA 0.75。两者 sigma 相同，但加速 LoRA 配方不同。
- eggs `Original_03` Qwen 2.1 为 25 步；Krea2 CharacterCard 为主采样 10 步 +
  细化 5 步；均已按原步骤迁移。
- `qwen-image-2512-realism-lora` 实际使用基础 Qwen 50-step、CFG 4 分支和
  写实 LoRA 0.65，Lightning 开关关闭。此前文档写成“Lightning + LoRA”不准确，
  已修正。
- 当前 sidecar 不暴露 steps/cfg/sampler/scheduler，用户不能直接选择步数。
  对比更高步数时应新建候选 workflow，并使用同一 prompt、尺寸和 seed。
- 完整矩阵见 [模型步数与采样合同](model-step-contract.md)。

## 2026-11-23：egg AI Canvas 2.2.7 基线审计

审计对象：

```text
D:\ShortDrama\App\eggs AI Canvas
```

已确认：

- ComfyUI `0.42.5`
- Python `3.13.12`
- Torch `2.12.0+cu130`
- 前端 `1.55.18`
- 工作流模板 `0.11.96`
- `/object_info` 注册 1897 个节点类
- 模型目录无权重

已提取到本地审计副本：

- `data/engine/workflows/custom` 的 API 工作流和 config
- `comfy-bridge/workflows` 的 2 个 TTS 工作流
- `runtime/engine/static/original-workflows/source` 的 4 个 UI 工作流
- `open_ai_canvas.db`
- `local-model-config.json`
- `plugin_registry.json`
- 后端和 ComfyUI OpenAPI/节点信息

节点检查结论：

- Krea2、Local H3、Original 01 API 版、Original 06、TTS 工作流节点完整。
- `Local_Qwen21_*`、`Original_03` 缺 `UnetLoaderGGUF`。
- `Z-Image` 缺 rgthree 和 Inspire 节点。
- `Original_05` 依赖 Windows-only TE_MAN 和 TE-Speed `.pyd`。

运行协议结论：

- eggs 后端监听 `3000`。
- ComfyUI 监听 `8188`。
- 本地媒体适配器监听 `8311`。
- RunningHub-compatible Bridge 监听 `8799`。
- Bridge 已通过 `/health`、`/api/openapi/getJsonApiFormat` 和错误响应验证。

清理：

- 临时启动的 eggs、ComfyUI、media-adapter、comfy-bridge 已停止。
- 临时计划任务和远程临时文件已删除。
- 未修改 `D:\ShortDrama` 中的业务数据。

## 2026-11-23：方案与任务拆分

已创建：

- `README.md`
- `architecture.md`
- `workflow-compatibility.md`
- `model-mapping.md`
- `gateway-contract.md`
- `tasks.md`
- `execution-log.md`

当次任务状态：

- `LC-001` 完成。
- `LC-002` 完成。
- `LC-003` 至 `LC-005` 完成。
- `LC-006` 进行中。
- `LC-007` 完成 RunningHub-compatible 核心端点离线实现，等待任务恢复/取消后正式关闭。
- 当时 `LC-009` 至 `LC-012` 等待优云 GPU 镜像；后续真实联调结果见本文件末节。

## 2026-11-23：Gateway 离线第一批实现

新增：

- `backend/internal/comfygateway/types.go`
- `backend/internal/comfygateway/registry.go`
- `backend/internal/comfygateway/bind.go`
- `backend/internal/comfygateway/comfy_client.go`
- `backend/internal/comfygateway/server.go`
- `backend/cmd/comfyui-gateway/main.go`

已实现：

- API Graph 工作流发现和 `.config.json` sidecar。
- UI Graph、无输出节点、重复 ID 和非法字段拒绝。
- 工作流 SHA-256 和字段映射。
- prompt、图片/视频/音频 role、mask、尺寸、时长、FPS、数量和种子的节点绑定。
- ComfyUI `/upload/image`、`/prompt`、`/history/{id}`、`/queue` 和 `/view` 客户端。
- history 图片、视频和音频输出归类。
- RunningHub-compatible：
  - `GET /health`
  - `GET /`
  - `POST /api/openapi/getJsonApiFormat`
  - `POST /task/openapi/upload`
  - `POST /task/openapi/create`
  - `POST /task/openapi/outputs`
  - `GET /view`
- Gateway 命令行配置和环境变量。
- ComfyUI 定向取消：
  - 排队任务从 `/queue` 精确删除。
  - 运行任务通过带 `prompt_id` 的 `/interrupt` 取消。
- Native API：
  - `POST /v1/tasks`
  - `GET /v1/tasks/{id}`
  - `DELETE /v1/tasks/{id}`
  - 媒体 URL 下载、上传、role 绑定和任务查询。

验证：

```bash
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.25-alpine \
  go test ./internal/comfygateway ./cmd/comfyui-gateway -count=1
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.25-alpine \
  go build -o /tmp/comfyui-gateway ./cmd/comfyui-gateway
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.25-alpine \
  go vet ./internal/comfygateway ./cmd/comfyui-gateway
```

结果：

```text
ok yingce/backend/internal/comfygateway
ok yingce/backend/cmd/comfyui-gateway
build passed
go vet passed
```

未覆盖：

- 真实优云 ComfyUI 请求。
- Gateway 重启后的任务恢复。
- Native API 的非法首尾帧混合和能力不匹配测试。
- 真实图片、H3 和 TTS 工作流。

## 2026-11-23：优云 ComfyUI 真实联调

环境：

```text
ComfyUI 0.43.0
Python 3.10.15
PyTorch 2.10.0+cu130
NVIDIA GeForce RTX 5090 / 32 GB VRAM
RAM 94 GB
节点类 1060 个
```

网关增强：

- 支持从 Netscape cookie 文件加载 ComfyUI 会话，不记录或回传 cookie 值。
- 对 ComfyUI 请求自动发送与 Base URL 一致的 `Origin` 和 `Referer`，通过启用了来源校验的实例。
- `/view` 代理与 API 请求共用同一鉴权 HTTP 客户端。
- 工作流配置增加 `operations`，Native API 校验工作流能力、操作、媒体角色和比例。
- 新增 `9:16` 等请求比例到 `ResolutionSelector` 完整选项的规范化。
- 修复 ComfyUI 0.43 视频历史中 `animated: [true]` 被误解析成文件对象的问题。
- 新增按 `prompt_id` 从 ComfyUI history/queue 恢复任务；恢复任务不能取消。

工作流：

- `qwen-image-2512-t2i`
- `qwen-image-edit-2511`
- `qwen-image-edit-2511-multi`
- `h3-t2v`
- `h3-i2v`
- `h3-r2v`

实测结果：

| 能力 | 输出 | 执行耗时 |
| --- | --- | --- |
| Qwen 2512 T2I | 1024×1024 PNG | 66.5 秒 |
| Qwen Edit 2511 单图 | 1024×1024 PNG | 104.8 秒 |
| Qwen Edit 2511 双图 | 1024×1024 PNG | 159.9 秒 |
| RunningHub-compatible Qwen T2I | 512×512 PNG | 49.2 秒 |
| H3 T2V | 480×864 / 24 fps / 5.167 秒 / H.264+AAC | 68.9 秒 |
| H3 I2V | 480×864 / 24 fps / 5.167 秒 / H.264+AAC | 35.0 秒 |
| H3 R2V 双参考 | 480×864 / 24 fps / 5.167 秒 / H.264+AAC | 43.5 秒 |

接口验证：

- RunningHub-compatible 上传、提交、`804` 处理中、成功结果和 `/view` 下载全部成功。
- Native API 创建、轮询、结果下载全部成功。
- 重启 Gateway 后，Native GET 能恢复重启前 H3 T2V 任务及其 `/view` 输出。
- 能力不匹配、未支持 operation 和不支持比例均返回明确 `400`。

验证命令：

```bash
docker run --rm -v "$PWD:/workspace" -w /workspace/backend golang:1.25-alpine \
  sh -c 'gofmt -w internal/comfygateway/*.go cmd/comfyui-gateway/*.go &&
         go test ./internal/comfygateway ./cmd/comfyui-gateway -count=1 &&
         go vet ./internal/comfygateway ./cmd/comfyui-gateway &&
         go build ./cmd/comfyui-gateway'
```

结果：

```text
ok yingce/backend/internal/comfygateway
ok yingce/backend/cmd/comfyui-gateway
go vet passed
go build passed
```

未覆盖：

- SSH 审计授权未完成，无法读取软链接目标、文件大小、权重 SHA-256 或峰值显存。
- 当前镜像没有 Qwen3-TTS 和 IndexTTS2 节点，LC-012 阻塞。
- H3 首尾帧联合生成和参考音频增强转入 LC-011A。
- 本地机器迁移和影策原生 `local-comfyui` Provider 尚未实施。

## 2026-11-23：影策本机平台端到端验收

新增平台协议：

- `local-comfyui-image`
- `local-comfyui-video`
- `local-comfyui-audio`

协议模型键直接映射 Gateway 工作流 ID。图片参考素材使用 Data URL 发给 Gateway，结果相对 `/view` 地址由影策后端解析、下载并持久化到本地资源库。

本机配置：

- 系统渠道：`Local ComfyUI Gateway`
- Key 分组：`Local GPU`
- Base URL：Compose 内 `http://comfyui-gateway:8799`
- 6 个正式模型均已启用，测试售价为 1 积分/次

平台真实结果：

| 模式 | 模型 | 结果 | 平台状态 |
| --- | --- | --- | --- |
| 图片 | `qwen-image-2512-t2i` | 1024×1024 PNG，1,413,199 字节 | 生成并保存成功 |
| 视频 | `h3-t2v` | 480×864、24 fps、6.583 秒、H.264+AAC，2,363,564 字节 | 生成并保存成功 |

本地验收产物：

```text
.local/cache/local-comfyui-audit/platform-qwen2512.png
.local/cache/local-comfyui-audit/platform-h3-t2v.mp4
```

联调中修复：

- 本地协议元数据缺少 `Execution=declarative`，导致平台误走 OpenAI Images 路径并请求 `/v1/images/generations`。
- 媒体保存层未将相对 `/view` 结果按渠道 Base URL 解析，导致下载 URL 变成空协议。
- Gateway 增加 `/models` 和 `/v1/models`，影策“读取模型”可以直接发现 6 个工作流。
- Compose secret 改为 `/run/secrets/comfy_cookies`；Gateway 容器以独立 root 用户读取只读 secret。

验证：

```bash
go test ./internal/protocol -count=1
go test ./internal/app -run 'TestLocalComfyUI|TestPluginProviderCatalogIncludesLocal' -count=1
go test ./internal/comfygateway ./cmd/comfyui-gateway -count=1
go vet ./internal/protocol ./internal/comfygateway ./cmd/comfyui-gateway
go build ./cmd/server
go build ./cmd/comfyui-gateway
```

结果全部通过。后端镜像、Gateway 二进制和 Web 容器均已重新构建。平台积分从 10 依次扣除 1 积分图片和 1 积分视频，最终余额 8。

未覆盖：

- 平台 UI 尚未重新执行单图/双图编辑；相应协议和 Gateway 工作流已通过直接实测。
- 音频仍因 ComfyUI 节点缺失阻塞。
- 本地 GPU 机器上的最终复现属于 LC-016。

## 2026-11-23：音频合同、H3 多模态参考与平台模型扩充

### H3 多模态

新增正式工作流：

- `h3-i2v-first-last`
- `h3-r2v-audio`
- `h3-r2v-multimodal`

原生 API 实测输入：

- 一条 `reference_image`
- 一条 `reference_video`
- 一条 `reference_audio`

真实输出：

```text
480×864
24 fps
5.167 秒
H.264 + AAC
1,828,959 字节
```

产物：

```text
.local/cache/local-comfyui-audit/h3-r2v-multimodal.mp4
.local/cache/local-comfyui-audit/h3-reference-voice.wav
```

ComfyUI 官方 `MiniMaxH3ReferenceToVideo` 槽位已通过 `/object_info` 确认：

```text
ref_images：9
ref_videos：3
ref_video_audios：3
ref_audios：3
```

### Gateway 修复

- Native JSON 请求体上限从 2 MiB 提升到 256 MiB；旧上限会截断大于约 1.5 MiB 的视频 Data URL。
- 历史结果只收集 `type=output`，忽略 `LoadVideo` 等 `type=input` 预览。
- 带参考视频或音频的本地视频请求统一使用 `reference_to_video`，避免旧 `image_to_video` operation 被错误提交。
- 本地协议不再把影策素材展示名作为 `NativeMedia.name`。`name` 只表示已上传到 ComfyUI 的文件名，展示标题来自 Data URL 时必须未命名并由 Gateway 实际解码上传。
- 音频工作流支持 `instructions`、`language`、`speed`、`emotion` 字段绑定。
- `speed` 字段声明 `type: number` 时按浮点数写入节点。

### 影策接入

平台渠道 `Local ComfyUI Gateway` 已从 6 个模型扩展到 9 个，新增：

- `h3-i2v-first-last`
- `h3-r2v-audio`
- `h3-r2v-multimodal`

三个模型均使用 `local-comfyui-video`，售价 1 积分/次并启用。

能力配置修正：

- 多模态模型：9 图片、3 视频、3 音频，视频 200 MB / 15 秒，音频 15 MB / 15 秒。
- 支持模式增加“全模态参考”，默认模式设为全模态参考。
- 参考音色模型：3 音频、15 MB、15 秒，支持独立音频输入。

### 音频节点包定位

ComfyUI Manager 当前实例已确认可安装：

```text
Qwen3-TTS - Voice Synthesis & Cloning
flybirdxx/ComfyUI-Qwen-TTS@1.0.7
Apache-2.0

ComfyUI-Easy-IndexTTS2
yolain/ComfyUI-Easy-IndexTTS2@1.0.1
```

Qwen3-TTS 包声明 9 类节点和 Python 依赖；IndexTTS2 包声明 8 类节点。远程软件安装和模型下载尚未执行，等待动作前确认。

### 验证

```bash
go test ./internal/protocol -run TestLocalComfyUI -count=1
go test ./internal/comfygateway -run 'TestBind|TestComfyClientHistory|TestNativeAPIAcceptsVideoSizedDataURLMedia|TestRepositoryComfyWorkflows' -count=1
go test ./internal/app -run TestLocalComfyUICapabilityDefaultsMatchValidatedWorkflows -count=1
go vet ./internal/protocol ./internal/comfygateway ./cmd/comfyui-gateway
go build ./cmd/server
go build ./cmd/comfyui-gateway
```

结果：

```text
protocol tests passed
gateway tests passed
app capability tests passed
go vet passed
build passed
```

### 平台页面级三参考验收

首次页面提交暴露展示名被当成 ComfyUI 文件名的问题，ComfyUI 因此返回 `Invalid image file` / `Invalid video file`。修复后重新从 `http://localhost:3000/` 提交三参考：

| 项目 | 结果 |
| --- | --- |
| 模型 | `h3-r2v-multimodal` |
| 输入 | 角色图、带音轨 H3 视频、WAV 音色 |
| 平台任务 | succeeded |
| 资源 | `3dc31dea50a64e1cd66890b1c6f299be` |
| 视频 | 480×864、24 fps、6.583 秒、H.264+AAC |
| 大小 | 2,233,078 字节 |

平台产物：

```text
.local/cache/local-comfyui-audit/platform-h3-r2v-multimodal.mp4
.local/cache/local-comfyui-audit/platform-h3-r2v-multimodal.jpg
```

平台页面任务成功，资源下载和 `ffprobe` 校验通过。本次多模态视频扣除 1 积分。

### 渠道与模型中文展示

平台管理端已设置：

```text
API 网站：本地 ComfyUI
Key 分组：本地 GPU
模型一级目录：本地 ComfyUI

H3 图生视频
H3 双参考图生视频
H3 文生视频
H3 首尾帧生视频
H3 参考音色生视频
H3 多模态参考生视频
通义千问图像 2512 文生图
通义千问图像编辑 2511
通义千问图像编辑 2511 多图
```

创作端模型菜单已实际显示中文名。

### dt-net1 部署

部署包：

```text
镜像包：363 MB
后端数据包：480 MB
SQLite 一致性快照：141 MB
```

已上传至 `/opt/open-ai-canvas` 并通过：

```text
images/open-ai-canvas-images.tar.gz: OK
data/backend-data.tar.gz: OK
data/open_ai_canvas.db: OK
```

远端容器均 healthy：

- backend 恢复数据并返回 `ready=true`
- Gateway 连接优云 ComfyUI，最新发布后发现 13 个工作流
- web 在 3000 端口正常
- ComfyUI `/` 返回 302，网络可达
- 远端数据库保留中文渠道名和 13 个中文模型名

最初安全组只允许 SSH；后续开放 3000 后，公网入口 `http://39.97.254.223:3000` 首页与 API 均返回 HTTP 200。SSH 本地转发 `3399 -> 127.0.0.1:3000` 继续可用。

### 音频节点源码准备

已在 `dt-net1` 下载并固定源码：

```text
ComfyUI-Qwen-TTS
f8f029fab458f7ef09142edd23a6c678856b4850

ComfyUI-Easy-IndexTTS2
e82998572e0604be9c64f9b91f38dd611f79e4b5
```

目录：

```text
/opt/open-ai-canvas/comfy-node-sources/
```

安装未完成。ComfyUI Manager UI 两次尝试安装 Easy-IndexTTS2 均返回 `failed`；Manager 后端路由不存在，无法执行队列安装。优云 SSH 仍返回 `Permission denied (publickey,password)`，因此需要追加审计公钥后才能完成 `custom_nodes`、Python 依赖、模型下载和重启。

### 公网 CORS 修正

`dt-net1` 开放 3000 后出现“不允许的跨域来源”。原因是部署环境为 SSH 隧道设置了：

```text
CANVAS_CORS_ORIGINS=http://localhost:3399
```

镜像本身无需重建。远端 `.env` 已更新为：

```text
CANVAS_CORS_ORIGINS=http://39.97.254.223:3000,http://localhost:3399,http://127.0.0.1:3399
CANVAS_PUBLIC_BASE_URL=http://39.97.254.223:3000
```

重建 backend 和 web 后，`Origin: http://39.97.254.223:3000` 的响应包含正确的 `Access-Control-Allow-Origin`。

### 扩展图片和视频模型

新增并注册：

```text
sdxl-base-t2i
flux1-schnell-t2i
wan21-t2v
wan21-i2v
```

真实生成结果：

| 工作流 | 结果 | 执行耗时 |
| --- | --- | --- |
| SDXL Base 1.0 | 1024×1024 PNG | 22.967 秒 |
| FLUX.1 Schnell | 1024×1024 PNG | 21.049 秒 |
| Wan 2.1 T2V 1.3B | 480×864 / 16 fps / 5.0625 秒 / H.264 | 108.267 秒 |
| Wan 2.1 I2V 14B | 480×864 / 16 fps / 5.0625 秒 / H.264 | 379.004 秒 |

视频协议修正：

- 不再把所有本地视频请求硬编码为 24 fps。
- H3 工作流继续使用图内默认 24 fps。
- Wan 2.1 工作流保留 16 fps。
- 只有请求显式提供 `output.fps` 时才覆盖工作流默认值。

产物：

```text
.local/cache/local-comfyui-audit/sdxl-base-t2i.png
.local/cache/local-comfyui-audit/flux1-schnell-t2i.png
.local/cache/local-comfyui-audit/wan21-t2v.mp4
.local/cache/local-comfyui-audit/wan21-i2v.mp4
```

未覆盖：

- 首尾帧和独立参考音频工作流尚未各执行一次独立 GPU 生成。
- Qwen3-TTS 与 IndexTTS2 尚未安装和下载模型。
- 本地 GPU 机器迁移与最终复现仍属于 LC-016。

### 13 模型发布与平台验收

已把最新后端镜像、四个新增工作流和对应 SQLite 模型定义同步到 `dt-net1`：

- Gateway `/models` 返回 13 个模型。
- 图片模型 5 个，视频模型 8 个，均使用中文展示名和 1 积分默认价格档。
- Wan 文生视频只开放 `text_to_video`；Wan 图生视频只开放 `image_to_video` 且固定一张首帧。
- 两个 Wan 模型均声明 480P、16 fps、无原生音轨。
- IP Origin 的响应包含 `Access-Control-Allow-Origin: http://39.97.254.223:3000`。
- backend 重建后同时重建 web，刷新 nginx 上游解析，消除临时 502。
- `localhost:3000` 使用 `sdxl-base-t2i` 完成 1024×1024 PNG 平台生成，任务成功并持久化为影策资源。
- `localhost:3000` 使用 `wan21-t2v` 完成 6 秒平台视频生成；成片为 480×864、H.264、16 fps、6.0625 秒、2,868,065 字节，且无音轨。
- `localhost:3000` 使用 `flux1-schnell-t2i` 分别提交中文和英文提示词。中文首轮产生无关场景；英文提示词准确生成雨夜旧城、黑色风衣、透明雨伞和红蓝霓虹的女侦探画面，确认提示词传递正常，模型侧应使用英文提示词或先做提示词编译。

本机部署首次平台生成曾被 SSRF 防护拒绝。已在 Git 忽略的根 `.env` 精确配置：

```text
CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS=comfyui-gateway
CANVAS_PUBLIC_BASE_URL=http://localhost:3000
```

没有开启“允许全部私网”。重建 backend 后同一工作流成功。

### 短剧文本任务空输出排障

远端短剧项目 `0faf79635d1842b432e09e6926db9c75` 的 3 个剧本分镜作业曾同时失败，界面显示“画布 Agent 接口没有返回内容”。

诊断结果：

- 不是 Agent 服务离线，也不是前端 SSE 断开。
- 3 个失败请求均从 DeepSeek 返回 HTTP 200，持续 67–84 秒，原始 SSE 约 5 MB，但可见正文与工具调用为空。
- `deepseek-flash` 原能力配置没有声明思考方式，`auto` 档会采用上游默认思考。
- 长剧本要求输出严格 JSON 时，推理内容耗尽可见输出预算，最终没有正文。

已修复：

- 给本机和 `dt-net1` 的 `deepseek-flash` 增加 DeepSeek 思考声明，支持 `off/low/high/max`，默认 `off`。
- 请求关闭时向上游发送 `thinking.type=disabled`。
- 重排同一项目的 3 个失败剧本作业，全部成功，单任务耗时约 52–77 秒。
- 项目已继续生成视频提示词与后续制作队列。
- 本机 `localhost:3000` 使用同一配置完成 Canvas Agent 冒烟，返回“你好，我是影策，可以接收画布 Agent 请求。”
- 批量短剧写入曾两次触发 `database is locked`；本机和远端 SQLite DSN 已从默认 5 秒提高到 30 秒 `_busy_timeout`，重跑后不再出现新的锁失败。

后续新增思考模型的渠道时，应为长结构化 JSON 任务显式配置可关闭思考，并优先使用 `off` 或较低档位；不要依赖未声明的上游默认值。

### PostgreSQL 切换与角色图 502 排障

- 角色参考图 502 的实际上游错误是 `POST http://117.50.226.69:8188/prompt: i/o timeout`；影策 Gateway 和 PostgreSQL 均正常，ComfyUI 主机当前不可达。
- SQLite 在高并发短剧写入中重复出现 `database is locked`，提高 busy timeout 仍无法消除 WAL 快照升级冲突。
- 本机通过 `docker-compose.server.yml` 构建 `open-ai-canvas-backend:server` 和 `open-ai-canvas-web:server`。
- `dt-net1` 使用 PostgreSQL 15 + Redis 7，并保留 ComfyUI Gateway、素材卷和工作流。
- 修复 SQLite → PostgreSQL 迁移器的 schema seed 冲突，随后完成 155 张表、84,861 行逐字段迁移与核对。
- schema v106 将持久化错误字段升级为 `text`，完整保留超过 1000 字符的上游错误。
- 切换后 backend、Gateway、web、PostgreSQL、Redis 均 healthy，日志未再出现 `database is locked`。

### ComfyUI 新实例恢复验收

- ComfyUI 新实例根入口恢复为 HTTP 302 登录页，旧 Cookie 因实例重启失效并返回 401。
- 从 `dt-net1` 出口 IP 重新登录后，Cookie 已同步到 `config/secrets/comfy.cookies`，Gateway 重启后连接正常。
- `/object_info` 验证 SDXL、FLUX、Qwen 2512/Edit 2511、Wan 2.1、H3 加载器、参考媒体和视频节点均存在。
- ComfyUI 自带 workflows 目录只有 4 个官方模板；影策 Gateway 的 13 个工作流仍来自自身只读挂载目录，不需要重新导入 ComfyUI。
- Gateway 直连 `sdxl-base-t2i` 真实生成成功，输出 PNG。
- 之前因 ComfyUI 离线失败的角色参考图“李乾宸”已重放到 PostgreSQL 调度链路，任务成功，角色状态 `ready`，资源 `c33146a888e3f742f424f76e9c9e0e2a`。
- 本机 Gateway 使用本机出口 IP 单独登录并真实生成 SDXL，确认本机与 `dt-net1` 需要各自独立的 ComfyUI Cookie。

### H3 多参考图视频修复

短剧第 1 集第 1 段最初提示“参考图1–4 未附图”，随后在图片已传入后提示 `local-comfyui-video` 缺少参考图编号规则。

根因与修复：

- 影策短剧协议校验器未登记本地 ComfyUI `images[]` 布局。现已按媒体 ID、角色和 `order` 核验逻辑编号。
- H3 参考音色和多模态工作流原来只声明 1 张图，双参考工作流只声明 2 张图。现已扩展为 9 张，新增槽位默认可选。
- Gateway 现在会从提交图中裁剪未绑定的可选 LoadImage 节点及其连线。
- H3 参考音色工作流不再强制参考音频；没有声音样本时保留 H3 原生音频生成，有样本时继续绑定 `ref_audios.ref_audio_0`。

平台验收：

- 第 1 集第 1 段传入 4 张已生成角色/场景参考图。
- 未提供独立参考音频。
- `h3-r2v-audio` 任务成功。
- 结果资源 `c649b168348f954a2e21f8b20a7783f1` 为 480×864、24 fps、10.125 秒、H.264+AAC，文件 3,729,162 字节。

### 视频工作流能力与画面参数收敛

进一步审计 8 个视频工作流后确认，此前仍有两个共用契约问题：

- `local-comfyui-video` 的模型能力曾全部继承“最多 9 图、3 视频、3 音频、三种 operation”，与各 sidecar 不一致。
- sidecar 声明了 `fps`，但平台请求没有能力字段和默认值，只是碰巧依赖图内 24/16 fps；`ResolutionSelector.megapixels` 也没有显式绑定。

本轮修改：

- T2V、I2V、首尾帧、R2V、参考音色和多模态 R2V 分别声明真实 operation、最少/最多媒体槽位和原生音轨能力。
- H3 显式发送 24 fps，Wan 2.1 显式发送 16 fps；不支持的帧率在任务准入阶段拒绝。
- `480p` 显式绑定 `ResolutionSelector.megapixels=0.4`，比例沿用 8 档官方枚举。
- `h3-r2v-audio` 与 `h3-r2v-multimodal` 的独立参考音频均为可选；多模态工作流要求至少 1 个参考视频。
- 历史 R2V-only 模型不再被强制改成 I2V；无法尾帧续接时按本段参考图生成并在预演提示。

专项验证：

```text
go test ./internal/comfygateway
go test ./internal/app -run 'TestLocalComfyUIVideo|TestValidateVideoTaskRequiresMultimodal|TestDramaReferenceOnlyContinuationDoesNotForceFirstFrame|TestDramaCatalogAcceptsRequiredReference|TestDramaPipelineRunsNovelToFinalCutWithSampleGate'
cd web && bun test test/model-capabilities.test.ts test/video-generation-options.test.ts test/workbench-video-submission.test.ts
cd web && bun run typecheck
```

当前只对外暴露已实测的 480p。新增更高画质前必须做真实 GPU 验收，不能用 `ResolutionSelector` 的节点上限代替模型能力验证。

### 运行任务错误审计与修复

远端 PostgreSQL 最近失败任务中还有两类可直接归因的问题：

- `h3-i2v` 的画布图片只连线、未设置 role，任务准入只检查图片数量，实际到 Gateway 后才报“工作流未声明 reference_image 的图片槽位”。
- `qwen-image-2512-t2i` 继承了通用本地图片默认能力，允许附带参考图，提交后才报“工作流不支持 image_to_image”。

修复：

- `h3-i2v`、`wan21-i2v` 的单图自动归一为 `first_frame`；首尾帧按 order 归一；H3 R2V 系列统一为 `reference_image`。
- 本地图片能力按工作流收敛：Qwen 2512、SDXL、FLUX 为纯文生图，Qwen Edit 单图为 1 张参考图，双图为 2 张；编辑工作流固定单张输出。
- 远端 5 个本地图片模型和 8 个视频模型的 PostgreSQL 能力 JSON 已同步，不再依赖旧通用默认值。

更新 Gateway 后的真实生成：

| 工作流 | 输入 | 结果 |
| --- | --- | --- |
| `h3-r2v-audio` | 4 张参考图、无独立参考音频、9:16、480p、24 fps | 480×864、5.167 秒、H.264+AAC |
| `h3-t2v` | 2:3、480p、24 fps | 544×800、5.167 秒、H.264+AAC |
| `h3-i2v` | 单张首帧、9:16、480p、24 fps | 480×864、5.167 秒、H.264+AAC |

远端 backend、Gateway、web 已重建并 healthy，Gateway 仍返回 13 个模型。历史失败任务不会自动重放；部署后新提交任务应通过预检或正常生成。

本机 `open-ai-canvas-backend:local`、`open-ai-canvas-web:local` 及 Gateway 已同步重建；本机 SQLite 的 5 个图片模型和 8 个视频模型能力 JSON 已按同一合同更新。本机 Gateway 返回 13 个模型，backend readiness 与数据库检查通过。

本轮真实产物：

```text
.local/cache/local-comfyui-audit/video-contract-h3-r2v-audio-no-audio-ref.mp4
.local/cache/local-comfyui-audit/video-contract-h3-t2v-2x3-480p.mp4
.local/cache/local-comfyui-audit/video-contract-h3-i2v-first-frame.mp4
```

### 生成成功但结果读取缓慢

运行任务审计确认后端结果正常：短剧 `4159de0f…` 与 `2530a4c7…` 均成功，分别落盘 4,556,009 和 2,928,730 字节的 H.264/AAC MP4，资源状态为 `ready`。问题发生在前端结果读取：

- Nginx 对视频 Range 请求使用临时文件缓冲，实测 3.55 MB 视频首次读取约 9 秒。
- 前端资源访问描述失败时没有回退到任务结果中已有的稳定 `/api/resources/{id}/file` 地址。

已修改：

- `/api/resources/{id}/file` 与 `/api/public/resources/{id}/file` 关闭 Nginx 响应缓冲和缓存，Range 请求直接流式回传。
- 图片和音视频地址解析失败时回退到结果 JSON 中的稳定资源地址，不再把地址刷新失败误报成结果不存在。

实测修后视频 Range `bytes=0-1023`：HTTP 206，`Content-Range: bytes 0-1023/4556009`，95–112 ms 返回。

## 2026-11-24：阶段一、阶段三收敛到 Gateway

本轮目标是把工作流能力、兼容性预检、排队位置和任务事件都收敛到 ComfyUI Gateway，影策只消费统一合同。

实现：

- `/models` 和 `/v1/models` 从 workflow sidecar 自动生成中文展示名、`local-comfyui-*` 协议、operation、图片/视频/音频槽位上下限、比例、时长、分辨率和 fps。
- `/v1/catalog` 读取 ComfyUI `/object_info`，检查节点类和模型文件；13 个正式工作流的 `compatible` 结果可直接作为部署健康检查。
- `/v1/tasks`、`/v1/queue` 返回 `stage`、`queueAhead`、`position`；`/v1/events` 提供 2 秒 SSE 快照，`?once=1` 供验收。
- 管理端读取本地 Gateway 目录时，新模型直接带正确协议和能力；已有模型会刷新执行合同，并替换“未分类”“本地 ComfyUI”等占位展示名，保留管理员自定义名称、标签、价格和启用状态。
- 用户渠道同目录读取可直接生成正确的视频/音频参考槽位和 fps 能力。
- 超过 30 秒后 history 和 queue 都找不到的 prompt 会明确标记失败，避免 ComfyUI 重启后任务永久停在“上游排队中”。

验证：

```text
go test ./internal/comfygateway ./internal/protocol -count=1
go test ./internal/app -run 'Test(CatalogModelCapabilityConfigUsesGatewayMediaSlots|ChannelModelFromGatewayCatalogCarriesDisplayProtocolAndCapability|CatalogProtocolOnlyAcceptsMatchingLocalComfyCapability|ReadCatalogSyncKeepsNameAndPricingButRefreshesGatewayContract)$' -count=1
cd web && ./node_modules/.bin/tsc --noEmit
```

结果：全部通过；Web 生产构建通过。

真实环境：

- 更新 ComfyUI 登录 Cookie 后，优云队列恢复可达。
- 远端 `/v1/catalog` 返回 13 个工作流，缺失节点和缺失模型均为 0。
- 两个 H3 短剧任务实际显示“排队中 · 前面 1 项”和“正在生成”，随后均成功下载并登记视频资源。
- 最终 Gateway 原生 SDXL 冒烟：提交后经历 4 次 processing，约 24 秒进入 `succeeded`，输出 512×512 PNG；本地文件 `.local/cache/local-comfyui-audit/gateway-stage1-sdxl.png`。
- 本机 `localhost:3000`、本机 Gateway、`dt-net1` backend/Gateway/Web 均已更新并 healthy。

镜像：

```text
open-ai-canvas-backend:server / local  sha256:e488039c6822926f16e19531ef59822928a1984a92f8a15e05de90cd44878276
open-ai-canvas-web:server / local      sha256:45132dd198dcbec273870edd545b7530a06b7dbf313bb8f228c9f771d7127b73
```

未覆盖：

- Qwen3-TTS / IndexTTS2 节点和权重仍未安装，音频独立生成与声音克隆未做真实生成验收。
- 管理端实际点击“读取模型”后的页面显示需在登录态浏览器确认；服务层合同和能力刷新已由自动化测试覆盖。
- ComfyUI UI 工作流导入、模型文件 SHA-256 清点和本地 GPU 迁移仍属于后续任务。

## 2026-11-25：模型目录清理、扩展与 LoRA 预设

本轮保持 Gateway 独立维护，没有把 ComfyUI 执行代码并入影策。

目录与配置：

- Gateway sidecar 增加 `catalog_status`；`candidate` 只进入 `/v1/catalog` 和
  `/models?include_candidates=1`，`production` 才进入影策默认目录。
- 清理后台未分类占位后，数据库保留 25 条模型记录：24 条启用、1 条候选禁用，
  未分类为 0。
- 影策公开目录为 1 个渠道、24 个模型，全部 `available=true`。

新增生产模型：

- 图片 12 个：Qwen 五个（含两个 LoRA 预设）、FLUX 两个、SDXL 两个、Z-Image 两个
  （含写实 LoRA）、Krea2 一个。
- 视频 9 个：H3 五个、Wan 2.1/2.2 的 T2V/I2V 四个。
- 音频 3 个：Qwen3-TTS VoiceDesign、Serena、Ryan。

候选原生能力：

- `h3-r2v-multimodal` 完成图片、视频、音色三类参考生成，但影策 AutoDL 插件没有
  参考视频输入字段。
- `indextts2-voice-clone` 完成参考音色克隆，输出 MP3，但影策 async-audio 插件没有
  参考音频输入字段。

LoRA：

- `qwen-image-2512-lightning-4step`
- `qwen-image-2512-realism-lora`
- `z-image-turbo-photoreal-lora`

首版使用固定底座、固定文件、固定强度的独立工作流。动态 `loras[]` 需要后续
Gateway allowlist 和影策选择器，当前不接受任意服务器路径。

本轮 Task/Resource ID、输出规格、耗时、对比图和失败修复记录见独立 Gateway 仓库：

```text
/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/docs/acceptance-results.md
```

## 2026-11-26：短剧视频合同、重试与固定画幅修复

生产故障来自四层合同不一致，并非 ComfyUI 推理服务离线：

- AutoDL 兼容插件 `2.5.1` 只登记 `minimax_h3_*` 的编号参考图容量，本地
  `h3-r2v` / `h3-r2v-audio` 被短剧预检判为不可用。
- 平台目录只检查模型能力 JSON，仍把上述模型列为可选，形成“可选但提交失败”。
- 固定画幅在预检选择 `480p横` 后，任务准入的单分辨率收口再次把它改回
  `480p`，Gateway 随后使用工作流默认竖屏。
- 未提交的准备阶段失败被统一当作提交结果未知；重复点击“全部重试”持续新建
  DramaJob，造成 62 个剧情段累计 1,548 条失败记录。

修复后的统一链路：

```text
作品画幅 16:9
→ 短剧预检选择 480p横
→ 能力规格与任务准入保留 480p横
→ AutoDL 插件发送 resolution=480p横 + aspect_ratio=16:9
→ Gateway 绑定 H3 工作流
→ 输出 864×480
```

其他处理：

- AutoDL 插件升级到 `2.6.1`，本地三个 H3 参考视频工作流均声明 9 图合同。
- 模型切换和“全部重试”共用提示词、参考图、时长预检。
- 重试事务按剧情段归并历史失败行，只重排队最新一条；项目重试增加 15 秒冷却。
- 图片编辑模型新增最少源图约束。
- 准备阶段未提交失败允许安全重试；真正可能已提交的执行失败仍需对账。
- 生产 1,548 条失败记录归并为 62 条，1,486 条旧记录标记为 canceled。

真实验收：

- Provider 请求：`resolution=480p横`、`aspect_ratio=16:9`。
- 资源 `18cf6fded00aef42df7f47aa862dd24a`：864×480、14.375 秒、
  H.264 MP4、5,449,432 字节。
- 平台任务、资源登记和文件下载均为成功。

## 2026-11-26：eggs 生成能力、尾帧合同与后处理复验

本轮继续保持 Gateway 独立维护，没有把 ComfyUI 执行代码并入
`open-ai-canvas`。生产数据库沿用 schema 110。

### 根因与合同修复

短剧无法选择严格尾帧或部分模型不可用的根因是渠道模型绑定了旧协议发行摘要：

- 既有模型仍绑定 `2.6.1` 摘要 `0c7dc033...`。
- 新导入候选仍绑定 `2.5.1` 摘要 `bb64d5a6...`。
- 实际安装包已经是 `2.6.2`，摘要
  `b2faf177afde6890c0061add5722ca3d2d0d19028ef423fb072fced39b7da4fd`。

后端按绑定的历史摘要读取能力合同，因此看不到 `dramaTailFrameByModel` 和新增
`h3-r2v-cinematic` 的 9 图容量。先只重绑 `h3-i2v` 验证，`tailFrameChain`
立即从 false 变为 true，随后将渠道全部 ComfyUI 模型重绑到 2.6.2。

修复后短剧模型目录：

- `h3-i2v`、`h3-i2v-hq`、`wan21-i2v`、`wan22-i2v`：严格尾帧续接可用。
- `h3-r2v`、`h3-r2v-audio`、`h3-r2v-cinematic` 等 R2V：只用于并行/参考生成。
- 视频选项 13 个；FILM 补帧作为纯视频处理模型在 `unavailable.video` 中明确说明
  “只能用于画布后处理”，不能误选为剧情段生成模型。
- 图片选项 13 个，候选 Qwen 2.1、Krea2 两阶段和 OmniSR 可选。

这不是模型推理故障或渠道断网。R2V 不能充当“上一段真实尾帧作为下一段首帧”的
严格续接，只能保留并行能力。

### 真实生成

| 工作流 | Gateway Task | 输出 |
| --- | --- | --- |
| `image-upscale-omnisr` | `64f34bc8-abab-4bc2-a232-b8ebe11af7cb` | PNG 7296×4096 |
| `h3-t2v-hq` 1080p | `6d2fc756-861d-4036-8054-b6a50182e47c` | 1920×1088、24 fps、5.167 秒、H.264+AAC |
| `h3-i2v-hq` 720p | `c7a954d0-159e-4950-9779-12e1c0f722e7` | 1280×736、24 fps、5.167 秒、H.264+AAC |
| `h3-r2v-cinematic-upscaled` | `bf8e380f-678a-4201-b4e7-35cdb187b1c3` | 1728×960、24 fps、5.167 秒、H.264+AAC |
| `video-frame-interpolation-2x` | `5bddaed6-a41c-4657-b56b-9c4319b7372d` | 1728×960、48 fps、5.143 秒、H.264+AAC |

此前窗口内 `h3-r2v-cinematic` 720p 已成功，输出 1280×736、24 fps、
5.167 秒。Qwen Image 2.1 25-step 和 Krea2 两阶段也已真实成功。

### 补帧工作流修复

第一次 GIMM 候选连续暴露三个问题：

- `ComfyMathExpression` 的 2x 帧率连接了 INT 输出，而 `CreateVideo.fps`
  要求 FLOAT。
- `gimmvfi_*` 权重不是当前核心 `FrameInterpolationModelLoader` 支持的
  FILM/RIFE 格式。
- Deforum 的 `.pt` FILM 是 TorchScript 归档，不兼容当前
  `weights_only=True` 加载路径。

最终修复：

- 帧率改接 `ComfyMathExpression` 的 FLOAT 输出索引 0，并增加回归测试。
- 下载 eggs 官方 `film_net_fp16.safetensors`。
- 工作流与渠道模型统一命名为 `video-frame-interpolation-2x`，不再用 GIMM
  伪装实际 FILM 能力。
- 旧候选文件移入 Gateway `backups/gimm-candidate-retired-20261126/`。

### 渠道与运维

- H3 HQ/Cinematic 真实输出都带 AAC 音轨，因此四条候选能力配置的
  `generateAudio` 已同步为 true。
- Gateway catalog 为 34/34 compatible；默认 production 仍为 24 个。
- 检查发现 Supervisor 中 Gateway 曾为 FATAL，8188 实际由手工进程占用。已停止
  该手工进程并让 Supervisor 拉起，当前 ComfyUI、Gateway 和每日备份均为 RUNNING。
- 修改 sidecar 后必须重启 Gateway；只覆盖 JSON 不会刷新内存注册表。

生产 backend 最终补丁镜像：

```text
tag: open-ai-canvas-backend:eggs-parity-20261126-v5
image: sha256:3dd9e9866374ded0aefce6a2fae00cb68034a056a9deebe3d9afe33160af0406
binary sha256: be41c37b8a1ffc4288477be4f3f807d6b43134a8d522e640c4b8275f66edda19
rollback tag: open-ai-canvas-backend:server-v1872-pre-v5-20261126
```

部署后 `/api/dramas/models`：图片 13 个可选，视频 13 个可选；FILM 补帧明确
进入不可用原因，避免被误选为剧情段模型。backend readiness、PostgreSQL、
schema 110 和 Agent runtime 均正常。

更完整的 eggs 画布、影策流水线和结果缓存对照见
`docs/local-comfyui/eggs-drama-parity.md`。

## 2026-11-26：资产读取延迟与浏览器缓存修复

检查确认生产资产已经全部落在影策本地磁盘，不从 ComfyUI 或 Gateway 临时拉取：

```text
resources: 214
image: 125 个，145,139,147 字节
video: 85 个，311,597,828 字节
audio: 4 个，1,269,226 字节
provider: local
```

同一组资源的分层测量：

| 层级 | 105 KB 图片 | 2.5 MB 视频 |
| --- | ---: | ---: |
| 本机磁盘/HTTP | 约 1–5 ms | 约 12–17 ms |
| 公网 HTTP | 0.08–0.11 秒 | 5.6–10.9 秒 |

结论：磁盘读取和 Go 资源流不是瓶颈，当前主要瓶颈是服务器公网出口和客户端之间
的实际吞吐。图片小文件还可接受，多个视频或完整原图在低带宽链路上会被放大。

同时发现缓存合同错误：

- Nginx 全局 `Cache-Control: no-cache, must-revalidate` 覆盖了资源响应。
- 后端公网资源又返回 `public, max-age=0, must-revalidate`。
- 两个重复头导致浏览器每次打开都重新验证并重新下载正文。
- `variant=thumbnail` 尚未实际生成缩略图，仍回退原始图片或视频。

已修复：

- 已签名 `/api/public/resources/.../file` 在 URL 有效窗口内使用
  `private, max-age=3600, must-revalidate`，浏览器可在一小时内直接复用。
- `playback`、`thumbnail` 使用 300 秒较短新鲜期，给后续生成变体留更新空间。
- 登录态 `/api/resources/.../file` 保持 `private, no-cache, must-revalidate`，
  退出或切换账号仍需重新鉴权；可用 Last-Modified 做无正文 304。
- Nginx 分别覆盖公开资源和登录态资源缓存头，不再受全站 `add_header` 污染。

部署后响应：

```text
public Range: 206
Cache-Control: private, max-age=3600, must-revalidate
Content-Range: bytes 0-1023/2502506

If-Modified-Since: 304
Cache-Control: private, max-age=3600, must-revalidate
```

Web 镜像：

```text
tag: open-ai-canvas-web:eggs-parity-cache-20261126
image: sha256:4805c3c1a6b8ec4ee8e133308266d4b5226036430223881b4e02f4dc4831ff33
rollback tag: open-ai-canvas-web:server-v1872-pre-cache-20261126
```

仍需注意：浏览器缓存只解决重复访问；第一次读取大视频仍受公网带宽限制。要显著
降低素材库首屏流量，下一步应为本地图片和视频生成持久化缩略图/首帧封面，而不是
在卡片中回退完整原文件。

## 2026-11-26：首页与创作面板参考生视频入口修复

首页 `/` 与 `/create` 共用 `CreationComposer`。审计确认渠道模型能力完整，问题在
前端形成的能力死锁：

- 默认视频模型是 T2V，`maxReferences=0`，因此“参考内容”按钮不渲染。
- 模型选择器又按“当前没有任何图片/视频/音频”推导出 `text_to_video`，把
  I2V、R2V 等模型置灰。
- 用户既无法先上传图片，也无法选择需要图片的模型。

修复：

- 尚未添加素材时，视频模型选择不再按 media operation 过滤；I2V、首尾帧、
  R2V、参考音色、Cinematic 等均可选择。
- 视频入口的参考容量取当前渠道全部视频模型的最大能力，因此默认 T2V 时也能
  先添加图片、视频或音频。
- 素材添加后按目标模型自己的 operations 解释：对 I2V 是一图首帧，对纯 R2V
  是参考图；不再统一按数组长度推导成 `image_to_video`。
- 选择缺少必需素材的模型时，发送按钮明确显示“至少需要 N 张参考图片/视频/音频”。
- 图片模式使用同一原则：默认 T2I 时也显示参考内容入口，添加图片后可自动匹配
  Qwen Edit 等参考生图模型。

真实浏览器验证：

- 视频模式直接显示“添加更多参考内容”。
- 模型下拉包含 H3 I2V、首尾帧、双参考、参考音色、Wan I2V、H3 HQ/Cinematic
  等；`h3-i2v` 和 `h3-r2v` 均不再置灰。
- 选择 `h3-r2v` 后提示“至少需要 2 张参考图片，还需添加 2 张”。
- 切到图片模式后，即使默认模型是纯文生图，也仍显示参考内容入口。

Web 镜像：

```text
tag: open-ai-canvas-web:video-reference-entry-20261126-v3
image: sha256:a994ff8c203b2a502f4bb9b8493212ea29b91f9f295bb98a4e1d0573848747bf
rollback tag: open-ai-canvas-web:server-v1872-pre-video-entry-v3-20261126
```

## 2026-11-26：参考视频独立插件与全量模型合同审计

问题现象：

- 创作页重新出现“没有参考入口”的观感；实际同时存在前端入口死锁和参考视频渠道缺失。
- `h3-r2v-multimodal` 在数据库中停用，且原 `autodl-comfyui` 插件只声明图片和音频参数，没有参考视频字段。

根因与处理：

- 保留一处与工作流无关的前端修复：无素材时先展示渠道最大引用能力，有素材后按目标模型 operations 校验。
- 新增独立插件 `yingce-comfyui-gateway@1.0.1`，Provider 为 `local-comfyui-video`，直连 Gateway `/v1/tasks`。
- 插件显式发送图片、视频、音频数组，不把参考视频伪装成图片。
- 插件投影媒体时移除平台原文件名，避免 Gateway 跳过内容上传。
- Gateway Native 结果改为使用 `YINGCE_COMFY_PUBLIC_BASE_URL` 返回绝对签名 URL，任务恢复保存不再依赖丢失的相对地址上下文。
- `h3-r2v-multimodal` 重新启用，合同为图片 1–9、视频 1、音频 0–1、8 档画幅、480p、24 fps、5–15 秒。

验证：

- 插件契约测试 2/2 通过。
- Gateway 相关单测通过；新二进制摘要 `ae1dba01fa508b9ec2a53a259762f4fbea74615ce7e33e44a439ef71d9478e29`。
- Gateway 34/34 工作流 compatible。
- 影策公开目录 33 个媒体模型：图片 15、视频 15、音频 3。
- 自动审计 operation、图片/视频/音频引用、蒙版、画幅和清晰度，差异为 0。
- 真实任务 `b84b627f548bcc3cb60639afc7c688b6` 成功；输出资源
  `443dd8bc6abfdd264973cf497087b8d5` 为 480×864、24 fps、5.166688 秒、
  H.264+AAC。

回滚：

- 插件包：`comfyui-gateway/dist/yingce-comfyui-gateway.yingce-plugin`。
- Gateway 旧二进制与 sidecar：
  `/shortdrama/backups/gateway-absolute-output-20261126/`。
- 数据库：`/shortdrama/backups/reference-video-native-20261126/channel-models.sql`。

## 2026-11-26：视频画幅、分辨率与 720p 兼容层修复

用户反馈 MiniMax 高质量模型选择 720P 时返回“当前工作流只验证了 480p”，同时部分
视频模型不显示画幅或清晰度。审计确认这是三个独立问题：

1. Gateway 的 AutoDL 兼容层把非 480p 请求直接拒绝，并将所有合法请求改写成 480p。
2. AutoDL `fixedScreenSpec` 的能力归一化固定返回空 `ratios`，但任务准入又清空
   `size`，导致前端没有画幅菜单。
3. Wan 的 `480p 9:16` 复合分辨率只能通过画幅检查，不能转换为
   `ResolutionSelector.megapixels`。

修复：

- 兼容层保留用户请求的 `480p/720p/1080p`；具体合法性由所选工作流字段和 Gateway
  `Bind` 校验，不再维护协议级 480p 白名单。
- 从 `768p竖`、`768p(1:1)`、`480p 16:9` 等标签推导画幅；后台、创作页、画布和
  短剧共用同一能力层。
- 独立清晰度与画幅并存时同时发送 `size` 和 `vquality`；只有 `vquality` 自身带方向
  时才改选同档方向标签，避免选横屏却提交竖屏标签。
- Gateway 支持从复合分辨率提取清晰度，`480p 9:16 -> 0.4 MP`、
  `720p 16:9 -> 0.9 MP`、`1080p 1:1 -> 2.0 MP`。

验证：

- Gateway `go test ./...`、`go vet ./...` 通过。
- 影策前端 56 个视频设置/模型切换/画布专项测试通过，TypeScript 与生产构建通过。
- 生产 `/api/model-catalog` 中 14 个视频模型均同时返回非空画幅与清晰度。
- 浏览器确认 `h3-t2v-hq` 显示 `9:16/16:9` 与
  `480P/720P/1080P`，切换到 `16:9 · 1080P` 后摘要同步更新。
- 通过 Gateway AutoDL 兼容端点真实提交 `h3-i2v-hq`、720p、16:9：
  Task `cdf6bb3f-31c2-4e6b-a1a1-53f9e57c1e93` 成功，输出
  1280×736、24 fps，不再出现 480p 限制。

部署：

- Gateway 二进制：`sha256:b99f93388be6942913ff01f10828e46fc5cc6ed3ed026bc8ebd60c115baec104`。
- backend 镜像：`open-ai-canvas-backend:20261126-video-resolution-fix-schema110`。
- Web 镜像：`open-ai-canvas-web:20261126-video-resolution-fix-fixed`。
- 回滚：Gateway 备份位于
  `comfyui-gateway/backups/comfyui-gateway-before-compound-resolution-fix-20261126`；
  backend/web 回滚标签均为 `pre-20261126-video-resolution-fix`。

## 2026-11-27：长成片 FFmpeg PID 与内存修复

问题现象：

- 30 段、约 259 秒的短剧成片在渲染阶段失败，报
  `pthread_create() failed: Resource temporarily unavailable`。
- 初次限制线程后错误变为 FFmpeg 被 cgroup OOM 静默杀掉，旧任务错误只保留最后
  400 字节，页面看不到真实原因。

根因：

1. 旧实现为每个视频片段同时打开“视频输入”和“音频输入”两次同一文件，30 段形成
   60 个输入；FFmpeg 自动线程数与容器 `pids_limit=160` 冲突。
2. 即使改成单输入，一次性在复杂滤镜图中解码 30 个 1472×2560 镜头，仍会把 640 MiB
   容器内存推到上限。内核 `memory.events` 明确记录 `oom_kill=1`。

修复：

- 一个视频只开一个输入，画面和音轨复用；输入、滤镜和编码线程均固定为 1。
- 时间线按最多 4 段分批归一化，批次完成后释放解码器。
- 最终通过 concat 清单复制视频流，独立音频轨在最终低内存阶段混音。
- FFmpeg 使用 `-hide_banner -loglevel error`，任务错误保留 stderr 首尾各 1000 字节。
- 任务进度增加“正在渲染分段 n/m”和“正在拼接成片”。

真实回归：

- 原失败 Task `471b5e4ad250926feee86b98c31eb806` 重试成功，最终状态
  `succeeded / 渲染完成 / 100%`。
- 成片资源 `c8dad339051d18a535c19307a7549bf2`，88,874,738 字节。
- `ffprobe`：1080×1920、H.264 + AAC、44.1 kHz 双声道、259.223 秒。
- 对成片执行完整解码到 null sink，退出码为 0。
- 渲染期间后端内存峰值低于 640 MiB，任务结束时约 280 MiB；当前容器的
  `memory.events` 为 `oom_kill 0`。

部署：

- backend 镜像：
  `open-ai-canvas-backend:ffmpeg-chunk4-render-schema110-20261127`。
- schema：程序支持 110，数据库当前 110。
- 插件：`autodl-comfyui@2.6.3`，插件目录与插件包摘要保持现网源一致。
- 数据库备份：
  `/shortdrama/backups/orchestration-db-20261127-120044.sql.gz`。
- 回滚镜像：`open-ai-canvas-backend:server-v1872`；回滚 Compose 环境备份为
  `/shortdrama/deploy/.env.before-ffmpeg-thread-fix-20261127`。

## 2026-11-27：资产打包 CORS 来源回归修复

问题现象：

- 短剧资产打包 POST 在数毫秒内返回 403 和“不允许的跨域来源”，请求未进入业务层。
- 当前生产 `.env` 只有 `http://39.97.254.223:3000`，但部署文档要求同时支持公网 IP、
  SSH 隧道和本地前端来源。

修复：

- 恢复明确的受信 Origin 列表：
  `http://39.97.254.223:3000`、`localhost/127.0.0.1` 的 `3000`、`3399` 和 `5173` 端口。
- 保留其他来源的 403 拒绝，不启用通配符 CORS。
- 配置前备份 `.env` 为 `.env.before-cors-asset-package-20261127`。

验证：

- 七个受信 Origin 对资产打包接口均通过 CORS；未登录响应为 401，并返回对应
  `Access-Control-Allow-Origin`。
- `http://evil.example` 仍返回 403。
- 以 `Origin: http://localhost:5173` 和真实登录会话调用资产打包：
  返回 200、`Content-Type: application/zip`、正确 ZIP 下载文件名。
- backend 健康检查通过，数据库 schema 110 不变。
- 多用户公网访问不应依赖逐个枚举用户本地 Origin；正式入口应保持前端与 `/api`
  同源，本地开发/隧道地址只作为受控例外，不能使用带 Cookie 的任意来源 CORS。
- CORS 拒绝日志现记录 method、path、Origin、Host、Forwarded Host 和 request_id，
  不记录 Cookie、请求正文或密钥。
- 复测确认用户浏览器发送的是 `Origin: null`，来源是不透明沙箱/嵌入式页面。普通
  Origin 白名单无法匹配该值。
- 资产包和剪映草稿两个表单下载 POST 现在允许 `null` 进入登录校验，但不返回
  `Access-Control-Allow-Origin: null` 或 `Access-Control-Allow-Credentials`；其他
  接口的 `null` 来源仍固定返回 403。
- 验证：真实登录态 + `Origin: null` 的资产包请求返回 200 ZIP；未登录为 401；
  `/api/tasks` 的 `null` 来源仍为 403。

## 2026-11-29：H3 音色电影级 Latent 2x 上线

新增 `h3-r2v-audio-cinematic-upscaled`，以 H3 REF2VA 音频基础模型接收
1–9 张参考图和 0–1 段参考音频，并复用 eggs 对齐的 10 段 `ManualSigmas`、
REF2V Turbo 分支、`电影感H3-loraV1.0正式版` 和 H3 latent 2x。

音轨保护：

- 生成音频从 latent 放大前的节点 `125` 单独解码。
- 视频从放大后的节点 `903` 解码。
- `CreateVideo` 使用放大后画面和放大前音轨重新封装。
- 放大失败不会回退为未放大视频。

发布：

- Gateway 工作流数 `45`，`compatible=45`。
- Gateway 镜像：
  `open-ai-canvas-comfyui-gateway:audio-cinematic-20261129`。
- Gateway 二进制 SHA256：
  `7aadd3c7deb5721ecfe43303945e2df3da785a86535d8337885f2048f61004b5`。
- 插件：`yingce-comfyui-gateway@1.0.2`。
- 插件 SHA256：
  `d5e25b97d7ef4733bfa335fbcc0999a9b295ed169286b3491839f83f80c57c66`。
- 渠道模型：
  `CHANNEL_000001 / MODEL_000090 / h3-r2v-audio-cinematic-upscaled`。

真实生成：

| 入口 | Task | 输入 | 结果 |
| --- | --- | --- | --- |
| Gateway | `fb4bd912-c62c-4d1b-9d6b-9ac2a65a0db3` | 1 图 + 1 音色 | 1728×960、24 fps、5.167 秒、H.264+AAC |
| Gateway | `cf0b393f-e4d0-4646-b3df-9d6757d140fb` | 9 图 + 1 音色 | 1728×960、24 fps、5.167 秒、H.264+AAC |
| 平台 | `f49c4a8cfcfbbb3e0a779a558f27b233` | 1 图 + 1 音色 | 成功落库资源 `49cfc48f1cceac375a8f23b96968e9c3` |

平台任务从 `上游排队中`、`正在生成`、采样百分比到 `任务完成` 均能读取。
15 秒 1080p 测试任务 `90177974934ebc28310bf81f825e480b` 在取得上游任务 ID
`8cbb4e44-560e-46a5-a59c-2acca440405e` 后停止，平台进入 `cancelled`，
ComfyUI 和平台活动队列均恢复到 0。

对照证据保存在 `.local/cache/audio-cinematic-acceptance/`：eggs 基准与音频电影级
模型均为 1728×960、24 fps、H.264+AAC，对照图无明显分辨率、色彩或细节塌缩。

自动化浏览器在包含 296 个素材的创作页加载参考音频时发生渲染进程崩溃；同一认证
会话通过平台任务 API 完成了模型准入、执行、资源落库和取消验收。后端、Gateway、
数据库和任务链路均未出现对应错误。

## 2026-11-29：画布图片 + 音频模型兼容修复

问题：

- 画布节点保留旧的 `videoEditOperation=image_to_video`，连接音频后仍优先提交
  该旧操作。
- `h3-r2v-audio-cinematic-upscaled`、`h3-r2v-audio` 和
  `h3-r2v-multimodal` 等只声明 `reference_to_video` 的模型因此被误判为
  “不支持当前生成模式”。

修复：

- 通用操作仅在目标模型明确支持时保留。
- 旧操作与目标模型 operations 不兼容时，按当前图片、视频、音频组合重新归一化。
- 画布最终提交元数据复用模型级操作归一化，避免只修复选择器而仍然提交旧操作。

验证：

- 新增 RED/GREEN 回归测试覆盖“图片 + 音频 + 陈旧图生视频操作”。
- 4 个相关测试文件共 56 项通过。
- ESLint、TypeScript 检查和 Vite 生产构建通过。
- 部署 Web 镜像 `open-ai-canvas-web:audio-input-fix-20261129`，
  内网与公网健康检查 ready，活动任务为 0。

## 2026-11-29：歌曲时长预设与自定义区间

歌曲设置新增：

- 预设：15、30、60、90、120、180、300 秒。
- 自定义输入：5–300 秒整数。
- 默认值：60 秒。
- MiniMax Music 3 将该值作为最大生成长度；ACE-Step 按指定时长生成。

参数链路：

- 节点/全局状态使用 `audioDurationSeconds` 持久化。
- 提交任务时写入
  `metadata.providerOptions.local-comfyui-music.durationSeconds`。
- 插件映射到 Gateway `/v1/audio/music/tasks.durationSeconds`。
- 画布音频设置摘要显示歌曲时长。
- 歌曲模型隐藏不适用的朗读/配音、音色 ID、格式和语速控件。

验证：

- 新增测试覆盖预设与自定义控件、5/300 秒边界、节点持久化和任务
  providerOptions。
- `audio-settings-panel` 9 项、画布模型策略 31 项通过。
- ESLint、TypeScript 和 Vite 生产构建通过。
- Web 镜像：`open-ai-canvas-web:music-duration-20261129`。
- 镜像 ID：
  `sha256:2e98ce79f700ac7ac380fcee42d7defbc63596bc2265625b0cb4a0b66c6c4350`。

## 2026-11-29：音色电影级模型 2 图 + 14 秒音频选择修复验收

问题：

- 画布 `B_B2LDc8L6DhI0lLnNEkH` 的视频节点连接 2 张参考图和 1 段
  `14,028ms` 音频后，`h3-r2v-audio-cinematic-upscaled` 仍显示
  “不支持图生视频”。
- 渠道配置为 `MODEL_000090`，只声明 `reference_to_video`，允许 1–9 张
  参考图、0–1 段参考音频，单个音频最长 15 秒；14 秒音频没有超过限制。
- 节点残留 `videoEditOperation=image_to_video`，旧操作覆盖了模型自己的
  `operations`，导致前端兼容性判断误拒绝。

修复与验证：

- 视频模型兼容判断和最终提交元数据统一按目标模型的 `operations` 解释
  当前素材；图片加音频归一化为 `reference_to_video`。
- 浏览器加载最终前端后，同一节点的 2 图 + 14 秒音频组合可选中
  `h3-r2v-audio-cinematic-upscaled`，不再显示“不支持图生视频”。
- 56 个模型策略相关测试通过；ESLint、TypeScript 和 Vite 生产构建通过。
- 内网 `http://10.0.20.36:3000` 与公网
  `http://39.97.254.223:3100` 健康检查 ready，活动任务为 0。

部署：

- Web：`open-ai-canvas-web:video-audio-reference-fix-20261129`
- 镜像 ID：
  `sha256:369901387f28b34c1458c17e73578b8f9573b56b8ec9cb1daf0165c993e2b572`

遗留状态：

- 验收时该视频节点仍保留旧 `loading` 状态，且最近任务中不存在对应任务记录；
  页面提示到任务中心核对结果。这是旧的悬挂节点状态，不是本次模型兼容性
  失败；正式出片前需在任务中心清除或重试该悬挂任务。

后续复验发现任务提交层仍使用通用素材推断，会把已经归一化的
`reference_to_video` 再次推回 `image_to_video`。最终修复让任务 payload 也按当前
模型自己的 `operations` 计算操作：

- 新增回归测试同时断言模型选择、提交 metadata 和顶层 `operation`。
- `canvas-model-policy`、`model-selection`、`model-picker-groups`、
  `model-capabilities` 和 `generation-task-audio-mode` 共 62 项测试通过。
- 部署 Web：`open-ai-canvas-web:video-audio-submit-fix-20261129`。
- 真实重试任务 `2bec534323e137ab113cb73ef9d34b2f` 以
  `reference_to_video`、2 图、1 音频提交成功。
- Gateway 任务 `94b78ed2-fa95-460e-9673-15993eff7615` 完成
  864×480、24 fps、15.083 秒、H.264+AAC 视频。
- 目标模型任务 `e9f6cdee761ef15786ae59305b0a887c` 以
  `h3-r2v-audio-cinematic-upscaled`、`reference_to_video`、2 图、1 音频、
  1080p、16:9、15 秒成功进入 Gateway 队列，审计结束时仍在正常生成。

## 2026-11-30：MV 唱歌口型重驱动模型上线

新增 ComfyUI 工作流：

- `mv-lipsync-wan22-s2v`
- Wan 2.2 S2V fp8 单模型，20 步、CFG 5、`uni_pc + simple`
- 输入：1 张角色参考图、1 段 H3 表演控制视频、1 段歌曲人声
- 输出：480×864、16 fps、5–8 秒、H.264+AAC

权重与节点：

- S2V 软链接：
  `/shortdrama/ComfyUI/models/diffusion_models/wan2.2/wan2.2_s2v_14B_fp8_scaled.safetensors`
  → `/model/HuggingFace/Kijai/WanVideo_comfy_fp8_scaled/S2V/Wan2_2-S2V-14B_fp8_e4m3fn_scaled_KJ.safetensors`
- 音频编码器：
  `/shortdrama/ComfyUI/models/audio_encoders/wav2vec2_large_english_fp16.safetensors`
  → Comfy-Org Wan 2.2 官方配套编码器
- VAE：`wan_2.1_vae.safetensors`
- 工作流实际使用 `WanSoundImageToVideo`，控制视频帧来自
  `LoadVideo -> GetVideoComponents`，音频经 `AudioEncoderEncode` 注入。

真实验收：

- ComfyUI 直连任务 `5881cfcf-2f51-4319-a288-b993a472cb8b` 成功，
  输出 480×864、16 fps、5.061 秒。
- 平台任务 `a83ae5cb54673992c57ac73721868de1` 成功，
  Gateway 任务 `b0c83b83-0faf-40b0-9bf8-1f93f8223b31`，
  资源 `5dda6a33c14038d8aa3709ceb662aae2`。
- 平台资源为 480×864、16 fps、5.061995 秒、H.264+AAC、1,140,564 字节。
- 生产画布模型选择器可见 `MV 唱歌口型重驱动（Wan 2.2 S2V）`，
  模型合同显示图片 1、视频 1、音频 1；设置仅开放 480P、5–8 秒。
- Gateway `/v1/catalog` 共 46 个工作流，46 个 `compatible=true`。
- 模型 `MODEL_000091` 已启用，默认 0 积分价格档 `PTIER_000096`。
- 内网与公网健康检查 ready，活动任务为 0。

边界：

- 该模型使用 Wan 官方英文 wav2vec2 音频编码器，中文歌曲可输入，但口型质量
  仍需用真实中文歌曲逐镜头验收。
- 每次只处理 5–8 秒镜头；30–40 秒 MV 仍需分镜生成、逐镜口型重驱动和
  服务端时间线统一母带。

