# 本地 ComfyUI 总体架构

## 组件职责

| 组件 | 职责 |
| --- | --- |
| 影策 Web | 项目、画布、短剧制作台、Agent 对话和人工精修 |
| 影策后端 | 任务、资源、权限、预算、模型路由、短剧调度和成片渲染 |
| 文本模型 | 剧本、分集、资产提取、分镜、视频提示词和 Agent 工具调用 |
| ComfyUI Gateway | 工作流发现、能力目录、节点/模型预检、参数注入、素材上传、队列观测、事件流、任务提交和结果归类 |
| ComfyUI | Qwen Image 2512 / Edit 2511、MiniMax H3、Qwen3-TTS 和 IndexTTS2 推理 |
| Whisper.cpp | 时间线字幕转写 |
| FFmpeg | 尾帧、转码、视频拼接和成片 |

## 数据流

```text
1. 用户在影策提交生成请求
2. 影策后端解析逻辑模型、模型能力、参考素材和任务参数
3. 管理员在影策读取 Gateway `/models`；影策只保存 Gateway 提供的展示名、协议、参数和媒体槽位能力
4. local-comfyui Provider 将请求发送给 Gateway
5. Gateway 选择已登记工作流并复制 API Graph
6. Gateway 将 prompt、图片、视频、音频、语言、语速、情绪、尺寸、帧率和种子写入节点输入
7. Gateway 调用 ComfyUI `/prompt`
8. Gateway 通过 `/queue` 和 `/history/{prompt_id}` 同步排队位置、阶段和结果
9. Gateway `/v1/events` 提供每 2 秒的任务快照，影策分离式轮询按 `queueAhead` 调整回查间隔
10. Gateway 将 `/history` 输出转换为 `/view` URL
11. 影策后端下载结果并写入资源存储
12. 短剧调度继续尾帧、段视频和成片流程
```

## 成片渲染资源模型

成片由影策后端调用本机 FFmpeg 完成，不经过 ComfyUI。生产后端只分配 2 CPU、
640 MiB 内存和 160 个 PID，因此时间线渲染不能一次性打开整集全部 4K 镜头：

- 每个视频镜头只打开一个媒体输入，画面和音轨复用同一解复用器；无音轨或静音时由
  `anullsrc` 补静音。
- 时间线按最多 4 个视频片段分批归一化为同一输出画幅、帧率、H.264/AAC 参数。
- 每批完成后立即释放解码器，再用 concat 清单做视频流复制；独立音频轨只在最终
  低内存混音阶段输入。
- 输入解码、滤镜和输出编码均固定为 1 线程，避免 FFmpeg 在 2 核容器内自动放大线程。

这里必须同时约束输入数和线程数。只提高 `pids_limit` 会掩盖线程膨胀；只限制线程而
一次解码整集 4K 素材，仍会触发 640 MiB cgroup OOM。失败日志会保留 stderr 首尾，
任务阶段显示“正在渲染分段 n/m”和“正在拼接成片”。

## 两条接入路线

### 路线 A：RunningHub-compatible Gateway

用于第一阶段联调和手动画布生成。

```text
影策 runninghub-workflow-provider
    POST /task/openapi/upload
    POST /task/openapi/create
    POST /task/openapi/outputs
    GET  /view
        |
ComfyUI Gateway
        |
ComfyUI
```

优点：

- 影策已有工作流 Provider、设置页、字段编辑和任务轮询。
- 与 eggs `comfy-bridge` 的实际协议一致。
- 可以先验证图片、H3 视频和 TTS，不必修改核心调度。

限制：

- RunningHub 语义是云端工作流，自动短剧的参考图角色仍需要额外校验。
- 设置页文案和企业级上传 Key 提示不符合本地部署习惯。

### 路线 B：影策原生 `local-comfyui` Provider

作为正式目标。

```text
影策 local-comfyui Provider
    POST /v1/tasks
    GET  /v1/tasks/{id}
    DELETE /v1/tasks/{id}
        |
ComfyUI Gateway
        |
ComfyUI
```

优点：

- 请求直接表达 capability、operation、媒体 role、尺寸、时长和种子。
- 自动短剧可以精确校验参考图和首尾帧槽位。
- 与 RunningHub、AutoDL 等云端协议解耦。

首版不等待路线 B 完成；路线 A 的 Gateway 内部接口直接按路线 B 的能力模型设计，避免两套实现。

## Gateway 内部结构

```text
gateway
├── HTTP API              RunningHub-compatible 和 native API
├── Workflow Registry     扫描 API JSON 和 config sidecar
├── Model Catalog         从 sidecar 生成影策模型能力目录
├── Graph Binder          节点 ID + 输入名参数注入
├── Comfy Client          upload/prompt/queue/history/view
├── Task Tracker          提交 ID、排队位置、状态、结果、取消和恢复
├── Event Stream          队列和活动任务 SSE 快照
├── Output Collector      图片、视频和音频归类
└── Preflight             节点、模型、工作流摘要和能力校验
```

## 工作流登记规则

每个工作流由两个文件组成：

```text
workflows/qwen-image-2512-t2i.json
workflows/qwen-image-2512-t2i.config.json
```

- 主文件使用 ComfyUI API Graph，不接受 UI Graph 作为执行文件。
- 配置文件描述标题、能力、输出类型和字段映射。
- 工作流 ID 使用稳定 slug，不使用中文文件名或节点默认值作为身份。
- 工作流加载时记录 SHA-256；工作流变更后旧任务不能静默复用新图。
- 只有 `.json` 且不是 `.config.json` 的文件会被发现。

## 官方模型策略

模型替换优先级：

1. ComfyUI 官方工作流模板和 Comfy 官方模型仓库。
2. 节点作者官方仓库发布的可信模型。
3. 经过许可证审查的社区量化模型。
4. eggs 工作流中的私有模型只作为输出效果或参数参考。

模型加载节点不能通过字符串替换猜测。例如 `UNETLoader` 和 `UnetLoaderGGUF` 是不同节点，不能只替换文件名。

当前首轮正式模型：

- Qwen Image 2512 FP8 与 Qwen Image Edit 2511 FP8 Mixed。
- MiniMax H3 FL2VA / REF2VA Pruned INT8 与官方 Turbo LoRA。
- H3 原生视频、音频 VAE，输出同时包含画面与音轨。

H3 R2V 已支持图片、参考视频、参考视频音轨和独立参考音频。它直接生成带原生音轨的视频，视频参考不经过 FFmpeg 合成。

Qwen3-TTS 使用 `flybirdxx/ComfyUI-Qwen-TTS@1.0.7` 的音色设计能力；IndexTTS2 使用 `yolain/ComfyUI-Easy-IndexTTS2@1.0.1` 的克隆、情绪和语速能力。两个节点包必须先完成安装、模型下载、许可证确认和真实音频生成，才允许进入正式工作流目录。

## 任务生命周期

Gateway 对外统一暴露：

```text
queued -> processing -> succeeded
                    -> failed
                    -> cancelled
```

- 提交成功必须保存 ComfyUI `prompt_id`。
- 轮询先查 `/history/{prompt_id}`，未完成时查 `/queue`。
- 排队状态返回 `position`、`queueAhead` 和可读 `stage`，影策任务卡直接显示“排队中 · 前面 N 项”。
- 取消只操作当前任务自己的排队项；不允许全局清空队列。
- 已提交但 Gateway 重启时，优先按 `prompt_id` 恢复查询。
- 结果 URL 是 Gateway 临时地址，影策后端必须立即下载并持久化。

## 并发与模型驻留

第一版由 Gateway 为以下资源池设置并发上限：

- CPU/TTS 池
- 图片池
- H3 视频池

后续支持按工作流声明 `pool`，避免不同大模型工作流频繁切换导致显存抖动。

## 安全与部署

- ComfyUI `8188` 只监听内网或回环地址，不直接暴露公网。
- Gateway 对 ComfyUI 使用固定 Base URL，不接受任务请求覆盖目标地址。
- 影策后端通过 `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS` 精确放行 Gateway 主机。
- 本机存储需配置 Gateway 可访问的 `CANVAS_PUBLIC_BASE_URL`。
- 自定义节点和模型文件按工作流摘要固定版本，第三方节点按各自许可证单独部署。

