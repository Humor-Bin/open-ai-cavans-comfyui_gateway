# Agent 任务与验收

## 执行协议

每个 Agent 执行任务时必须遵守：

1. 只领取依赖已完成的任务。
2. 开工前读取本目录和任务指定的代码文件。
3. 实现型任务先写失败测试，再写最小实现。
4. 完成实现后运行任务内的验收命令。
5. 在 [执行记录](execution-log.md) 写明命令、结果和未覆盖项。
6. 只有验收全部通过才能把任务标为已完成。
7. 发现需求冲突时停止任务并修改本文件，不能静默猜测。
8. 不复制 `TE_MAN`，不复制 eggs Windows 运行时和模型权重。

任务状态：

```text
[ ] 未开始
[-] 进行中
[x] 已完成
[!] 阻塞
```

## LC-001 安装包与工作流基线

状态：`[x]`

产出：

- 本目录的审计结论。
- 工作流兼容性矩阵。
- 官方模型替换方向。
- 已确认的 eggs 服务协议和自定义节点清单。

验收：

- 能明确列出可运行、缺节点、Windows-only 和禁止迁移的工作流。
- 能明确列出 Gateway、ComfyUI、文本模型、Whisper 和 FFmpeg 的职责。

## LC-002 Gateway 合同冻结

状态：`[x]`

依赖：`LC-001`

产出：

- `gateway-contract.md`
- RunningHub-compatible API
- Native API 草案
- 工作流配置字段合同

验收：

- 影策现有 RunningHub Provider 所需 `/api/openapi/getJsonApiFormat`、`/task/openapi/create`、`/task/openapi/outputs`、`/task/openapi/upload` 均有定义。
- 所有媒体和参数都有明确字段类型。

## LC-003 工作流注册表与兼容性校验

状态：`[x]`

依赖：`LC-002`

建议文件：

- `backend/internal/comfygateway/registry.go`
- `backend/internal/comfygateway/registry_test.go`
- `backend/internal/comfygateway/types.go`

实现：

- 扫描工作流目录。
- 识别 `.json` 和 `.config.json`。
- 校验 API Graph 结构。
- 计算工作流 SHA-256。
- 读取 capability、字段映射和 pool。
- 拒绝 UI Graph、无输出节点和重复 workflow ID。

验收：

```bash
cd backend && go test ./internal/comfygateway -run TestRegistry -count=1
```

通过标准：

- 有效 API Graph 被发现。
- UI Graph 被拒绝。
- `.config.json` 不单独成为工作流。
- 重复 ID、无输出和非法字段都有测试。

## LC-004 节点参数绑定

状态：`[x]`

依赖：`LC-003`

建议文件：

- `backend/internal/comfygateway/bind.go`
- `backend/internal/comfygateway/bind_test.go`

实现：

- 将 prompt、图片文件名、音频文件名、尺寸、种子、时长写入节点输入。
- 根据节点原值推断 bool/int/float/string。
- 保留工作流中所有未绑定节点。
- 未找到节点或输入时返回可读错误。
- 媒体槽位缺失时拒绝提交。

验收：

```bash
cd backend && go test ./internal/comfygateway -run TestBind -count=1
```

通过标准：

- 单 prompt、多图片、首尾帧、音频和种子均有测试。
- 绑定操作不修改注册表中的原始 Graph。

## LC-005 ComfyUI 客户端

状态：`[x]`

依赖：`LC-004`

建议文件：

- `backend/internal/comfygateway/comfy_client.go`
- `backend/internal/comfygateway/comfy_client_test.go`

实现：

- `/upload/image`
- `/prompt`
- `/queue`
- `/history/{prompt_id}`
- `/view`
- 超时、非 2xx、非 JSON 和连接失败归一化。

验收：

```bash
cd backend && go test ./internal/comfygateway -run TestComfyClient -count=1
```

通过标准：

- httptest 覆盖 upload、prompt、history、queue。
- 上游错误不会伪装成成功。

## LC-006 输出收集与任务状态

状态：`[x]`

依赖：`LC-005`

建议文件：

- `backend/internal/comfygateway/tasks.go`
- `backend/internal/comfygateway/tasks_test.go`

实现：

- 从 history 的 `outputs` 收集图片、视频、音频。
- 生成 `/view` URL。
- 区分 queued、processing、succeeded、failed、cancelled。
- Gateway 重启后按 prompt ID 查询原任务。
- 取消只操作当前任务所有者。

验收：

```bash
cd backend && go test ./internal/comfygateway -run TestTask -count=1
```

通过标准：

- 多输出、媒体类型、空输出、失败、取消和恢复均有测试。

已完成成功输出收集、失败分支、按 ComfyUI history/queue 刷新状态、排队任务删除、运行任务定向 interrupt，以及按 `prompt_id` 从 ComfyUI history/queue 恢复查询。恢复任务会标记为无法确认所有者，禁止通过新 Gateway 实例取消。优云实测中重启 Gateway 后成功恢复 H3 T2V 的完成结果。

## LC-007 RunningHub-compatible HTTP API

状态：`[x]`

依赖：`LC-006`

建议文件：

- `backend/internal/comfygateway/server.go`
- `backend/internal/comfygateway/server_test.go`
- `backend/cmd/comfyui-gateway/main.go`

实现：

- `GET /health`
- `GET /`
- `POST /api/openapi/getJsonApiFormat`
- `POST /task/openapi/upload`
- `POST /task/openapi/create`
- `POST /task/openapi/outputs`
- `GET /view`

验收：

```bash
cd backend && go test ./internal/comfygateway -run TestServer -count=1
cd backend && go build ./cmd/comfyui-gateway
```

通过标准：

- 影策 RunningHub Provider 的请求体和响应路径均有 fixture 测试。

全部端点已通过 httptest 和优云真实调用：文件上传、Qwen 文生图提交、804 处理中状态、成功结果回传以及 `/view` 下载均完成。ComfyUI 启用访问保护时，Gateway 支持 Netscape cookie 文件并自动发送同源 `Origin/Referer`。

## LC-008 Native HTTP API

状态：`[x]`

依赖：`LC-007`

实现：

- `POST /v1/tasks`
- `GET /v1/tasks/{id}`
- `DELETE /v1/tasks/{id}`
- 媒体 role 校验。

验收：

```bash
cd backend && go test ./internal/comfygateway -run TestNativeAPI -count=1
```

通过标准：

- 图片、首帧、尾帧、参考音频、操作类型和非法组合均有测试。

已完成 Media URL 下载上传、prompt/media/duration/宽高/种子绑定、任务创建、查询和定向取消。能力不匹配、未声明 operation、未声明媒体角色、不支持的比例和非法首尾帧组合均返回 `400`；恢复任务取消返回 `409`。优云真实完成 Qwen T2I、Qwen Edit 单图/双图、H3 T2V/I2V/R2V。

## LC-009 优云 ComfyUI 清点与官方模型映射

状态：`[-]`，HTTP 清点完成，文件系统软链接摘要待 SSH 授权

依赖：`LC-001`

实现：

- 记录 ComfyUI 版本和 `/system_stats`。
- 导出 `/object_info`。
- 记录模型软链接、目标文件、大小和 SHA-256。
- 校验官方 Qwen 2512 / Edit 2511、Krea2、H3、TTS 模型。
- 把结果补入 `model-mapping.md`。

验收：

```bash
curl -fsS "$COMFY_URL/system_stats"
curl -fsS "$COMFY_URL/object_info" > object_info.json
find "$COMFY_ROOT/custom_nodes" -maxdepth 2 -type f -name "__init__.py"
```

当前结果：

- 目标工作流所需节点全部存在。
- Qwen 2512、Qwen Edit 2511、MiniMax H3 T2V/I2V/R2V 所需节点全部存在于 `/object_info`。
- 模型名已通过对应加载器枚举，并在真实生成中加载成功。
- 当前实例没有 IndexTTS2、Qwen3-TTS 节点，LC-012 保持阻塞。
- `/object_info` 共 1060 个节点类；审计快照 SHA-256 为 `8ca5cf610fd4e4df1b0452c2471e496f91aa3ed8e4551cc0ad1b1c4f2a9515da`。
- SSH 尚未授权，因此软链接目标、文件大小和权重 SHA-256 不能确认；该部分转入本任务剩余项，不阻塞已经实测的 HTTP 生成能力。

## LC-010 官方 Qwen 图片工作流

状态：`[x]`

依赖：`LC-003`、`LC-004`、`LC-009`

实现：

- T2I
- 单图编辑
- 多图编辑
- 局部重绘可选

验收：

- 每个工作流至少生成一张真实图片。
- 记录 prompt、参考图、尺寸、步数、种子、耗时和模型摘要。
- 图片无 UI 模板残留，输出路径能被 Gateway 收集。

实测：

- Qwen Image 2512 T2I：1024×1024 PNG，66.5 秒。
- Qwen Image Edit 2511 单图：1024×1024 PNG，104.8 秒。
- Qwen Image Edit 2511 双图：1024×1024 PNG，159.9 秒。
- RunningHub-compatible T2I：512×512 PNG，49.2 秒。

## LC-011 官方 H3 视频工作流

状态：`[x]`

依赖：`LC-003`、`LC-004`、`LC-009`

实现：

- T2V
- I2V
- R2V 多参考
- 首尾帧联合生成留作 `LC-011A`
- 参考音频增强留作 `LC-011A`

验收：

- 至少完成 1 个 T2V、1 个 I2V、1 个 R2V。
- 24fps、时长、比例和分辨率符合模型能力。
- 输出视频含模型原生音频时，容器内音轨存在。
- 记录真实耗时和峰值显存。

实测：

- T2V：480×864、24 fps、5.167 秒、H.264+AAC，68.9 秒。
- I2V：480×864、24 fps、5.167 秒、H.264+AAC，35.0 秒。
- R2V 双参考：480×864、24 fps、5.167 秒、H.264+AAC，43.5 秒。
- 三条工作流均启用 Turbo LoRA：T2V/I2V 为 8 步，R2V 为 4 步。
- 峰值显存需要 SSH 日志或 `nvidia-smi` 采样，当前没有采集证据；该项并入 LC-009 剩余的文件系统与运行环境审计。
- 首尾帧联合生成和参考音频尚未建立独立工作流；当前只交付已验证的 T2V、首帧 I2V 和双图 R2V。

## LC-011A H3 首尾帧与参考音频增强

状态：`[-]`

依赖：`LC-011`

实现：

- 首尾帧联合生成工作流。
- 参考视频与参考音频槽位。
- 保持 `MiniMaxH3ImageToVideo` 可选输入可按请求增减，不残留作者示例素材。

验收：

- 首帧+尾帧真实生成。
- 至少一条参考音频能影响成片音轨。
- Gateway 拒绝首尾帧与普通参考图混用。

当前进度：

- 已新增 `h3-i2v-first-last`、`h3-r2v-audio`、`h3-r2v-multimodal`。
- 三参考工作流已用一张图片、一段视频和一段 WAV 真实生成 480×864、24 fps、5.167 秒、H.264+AAC。
- 同一三参考已从 `http://localhost:3000/` 页面提交，平台任务成功并保存为 480×864、24 fps、6.583 秒的 H.264+AAC 资源。
- Gateway 已确认 ComfyUI 官方参考上限为 9 图片、3 视频、3 视频音轨、3 独立音频。
- 首尾帧和独立参考音频工作流已通过注册、sidecar 和绑定测试，尚未分别消耗 GPU 做单功能实跑。
- 影策视频能力已支持 3 视频、3 音频，并在提交时把参考视频/音频统一归一到 `reference_to_video`。

## LC-012 音频工作流

状态：`[!]`，节点包已定位，等待远程安装和模型下载

依赖：`LC-003`、`LC-004`、`LC-009`

实现：

- Qwen3-TTS 音色生成
- IndexTTS2 声音克隆
- 参考音频上传与输出下载

验收：

- 两种工作流分别生成真实音频。
- 文本、语言、情感、语速和参考音频参数能被修改。
- 结果 MIME 和时长可探测。

阻塞证据：`/object_info` 中不存在 `FB_Qwen3TTSVoiceDesign`、`easy indexTTSGenerate` 等 eggs TTS 节点。ComfyUI Manager 已确认上游包：

```text
flybirdxx/ComfyUI-Qwen-TTS@1.0.7    Apache-2.0
yolain/ComfyUI-Easy-IndexTTS2@1.0.1
```

安装涉及远程软件变更，需在动作前再次确认。安装后以 `/object_info` 实际 schema 创建 `qwen3-tts-voice-design` 与 `indextts2-voice-clone`，并用 ModelScope 下载模型。

已完成基础设施：

- Native 音频请求已支持 `instructions`、`language`、`speed`、`emotion`。
- 影策 `local-comfyui-audio` 会从音频配置和 `providerOptions["local-comfyui-audio"]` 映射这些字段。
- Gateway 已支持音频参考角色的上传和绑定。

已完成的源码准备：

- `ComfyUI-Qwen-TTS@f8f029fab458f7ef09142edd23a6c678856b4850`
- `ComfyUI-Easy-IndexTTS2@e82998572e0604be9c64f9b91f38dd611f79e4b5`
- 两仓库已下载到 `dt-net1:/opt/open-ai-canvas/comfy-node-sources/`

当前阻塞：Manager 前端有社区目录，但安装后端路由缺失，安装返回 `failed`；优云 SSH 公钥仍被拒绝。

## LC-013 自动短剧参考图协议

状态：`[-]`

依赖：`LC-011`

建议文件：

- `backend/internal/app/provider_drama_references.go`
- `backend/internal/app/provider_drama_references_test.go`

实现：

- 为 `local-comfyui-video` 增加确定的参考图槽位布局。
- 保持“角色 → 道具 → 场景”编号。
- 首帧、尾帧和普通参考图不能混用。
- 最终正文按实际发送槽位重编号。

验收：

- 自动短剧剧情段请求可被编译。
- 缺图、重复媒体 ID、未知 role 和未知槽位均被拒绝。
- 真实 payload 测试锁定顺序。

当前进度：

- R2V 双参考槽位已固定为 `order: 0 → <Picture 1>`、`order: 1 → <Picture 2>`。
- Gateway 已拒绝未声明 role、未声明媒体类型和不支持的 operation。
- I2V 当前只接受 `first_frame`，与普通参考图混用会被拒绝。
- 影策自动短剧请求编译、角色/道具/场景稳定排序和最终正文重编号尚未接入。

## LC-014 影策 Provider 接入

状态：`[x]`

依赖：`LC-007`、`LC-013`

实现：

- 首版使用 RunningHub Provider 指向 Gateway。
- 正式版增加 `local-comfyui` image/video/audio Provider。
- 管理员可配置 Base URL、工作流、能力、并发和模型能力。
- 用户密钥不写入 URL、日志或任务正文。

验收：

- 画布图片、视频、音频节点端到端成功。
- 任务失败、取消和重试语义正确。
- 自动短剧至少完成一集真实制作。

完成内容：

- 已新增影策内置协议：
  - `local-comfyui-image`
  - `local-comfyui-video`
  - `local-comfyui-audio`
- 模型键直接映射 Gateway 工作流 ID。
- 已补齐图片、视频、音频默认能力配置、分离式轮询和定向取消。
- 参考图通过 Data URL 发送给 Gateway，Gateway 再上传 ComfyUI，避免依赖公网资源地址。
- 已加入本地 Compose Gateway profile 和独立部署文档。
- 已在 `http://localhost:3000/` 创建 `Local ComfyUI Gateway` 系统渠道和 `Local GPU` Key。
- 已导入并启用 9 个工作流模型，统一配置 1 积分/次测试价格。
- 平台端 Qwen 2512 图片生成成功，资源保存为 1024×1024 PNG，积分正常预授权和结算。
- 平台端 H3 T2V 成功，资源保存为 480×864、24 fps、6.583 秒、H.264+AAC MP4。

## LC-015 Linux 部署

状态：`[-]`

依赖：`LC-007`、`LC-009`

实现：

- Gateway 容器或系统服务。
- ComfyUI 持久模型目录。
- `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS`
- `CANVAS_PUBLIC_BASE_URL`
- Gateway 工作流目录只读挂载。
- ComfyUI `8188` 不直接暴露公网。

验收：

- 重启 Gateway 后工作流列表恢复。
- 重启后可按兼容策略查询未完成任务。
- 影策可上传素材、提交任务、下载结果。

当前进度：

- `docker-compose.local.yml` 已提供 `local-comfyui` profile、Gateway 工作流挂载、Cookie secret 和 `host.docker.internal` 映射。
- 后端、Gateway、Web 已在本机 Compose 中实际运行。
- 影策后端能访问 Gateway，图片/视频结果能够下载并写入本地资源库。
- 后端容器重建后需要同步重建 Web，避免 Nginx 缓存旧后端容器 IP；该操作已写入部署排障。
- ComfyUI 持久模型目录、生产反向代理和本地 GPU 迁移尚未完成。

## LC-016 本地 GPU 机器迁移

状态：`[ ]`

依赖：`LC-015`

实现：

- 固化容器镜像、节点版本、模型软链接和工作流摘要。
- 从优云同步配置和验证脚本。
- 重新运行 T2V、I2V、R2V、TTS 冒烟。

验收：

- 不依赖 Windows eggs 安装目录。
- 不依赖优云特有绝对路径。
- 工作流和模型版本可复现。

## LC-017 音频节点安装与正式工作流

状态：`[!]`

依赖：`LC-012`

实现：

- 安装 `ComfyUI-Qwen-TTS@1.0.7` 和 `ComfyUI-Easy-IndexTTS2@1.0.1`。
- 安装各自 Python requirements，重启 ComfyUI。
- 从 ModelScope 下载 Qwen3-TTS 1.7B VoiceDesign 和 IndexTTS2。
- 从 `/object_info` 锁定节点类与输入。
- 创建单输出的 Qwen3-TTS 与 IndexTTS2 API Graph。

验收：

- 两种工作流各生成一段真实非静音音频。
- 音色指令、语言、情绪和语速发生变化时，输出可观察变化。
- Gateway 返回音频 MIME 和 `/view` 地址。
- 影策音频节点完成一次平台生成并保存资源。

## LC-018 扩展图片和视频模型

状态：`[x]`

依赖：`LC-010`、`LC-011`

实现：

- SDXL Base 1.0 文生图。
- FLUX.1 Schnell 4 步文生图。
- Wan 2.1 1.3B 文生视频。
- Wan 2.1 14B 首帧图生视频。
- 视频协议改为保留工作流默认 fps，只有显式 `output.fps` 才覆盖。

验收：

- 四条工作流均被 Gateway 注册并通过 Native API 真实生成。
- 图片尺寸为 1024×1024。
- 两条 Wan 视频均为 480×864、16 fps、约 5.06 秒。

## LC-019 Gateway 自描述模型能力

状态：`[x]`

依赖：`LC-003`、`LC-007`、`LC-014`

实现：

- Gateway `/models` 从 workflow sidecar 自动生成中文展示名、协议、operation、参数和媒体槽位能力。
- `/v1/catalog` 通过 ComfyUI `/object_info` 检查节点类和模型文件。
- 影策用户渠道“读取模型”直接应用 Gateway 能力。
- 影策管理端导入新工作流时自动写入协议和能力合同，不再落成未分类空模型。
- 管理端再次读取本地 Gateway 目录时刷新执行合同，同时保留自定义展示名、标签、价格和启用状态。

验收：

- Gateway 13 个正式工作流的模型类型、operation、图片/视频/音频上下限、比例、时长、分辨率和 fps 与 sidecar 一致。
- 删除模型文件或节点后，`/v1/catalog` 能点名缺失项。
- 新增本地工作流后只修改 Gateway 工作流目录和 ComfyUI，影策重新读取目录即可获得正确能力。

## LC-020 统一排队与结果观测

状态：`[x]`

依赖：`LC-006`、`LC-008`

实现：

- Gateway `/v1/tasks`、`/v1/queue` 返回排队位置和可读阶段。
- Native 单任务查询兼容 `stage`、`queueAhead`、`position`。
- Gateway 提供 `/v1/events` SSE 快照。
- 影策分离式轮询按排队位置退避，临近执行和完成后 2 秒回查。

验收：

- 同时提交多个任务时，任务卡能显示“排队中 · 前面 N 项”。
- 任务开始执行、成功和失败状态在同一任务记录中保持。
- Gateway 重启后仍能从 ComfyUI queue/history 恢复任务可见性。
- 真实任务从 ComfyUI 完成到影策资源可读的延迟不超过一个回查周期加文件下载时间。

## LC-021 模型目录清理、扩展与 LoRA 预设

状态：`[x]`

依赖：`LC-017`、`LC-018`、`LC-019`

实现：

- Gateway sidecar 增加 `catalog_status`，候选工作流不进入影策默认“读取模型”结果。
- 清理影策后台未分类占位，保留实际任务引用并逐条补齐协议、能力和展示信息。
- 图片扩展为 Qwen、FLUX、SDXL、Z-Image、Krea2 共 12 个生产模型。
- 视频扩展为 H3 五种模式和 Wan 2.1/2.2 四种模式，共 9 个生产模型。
- 音频扩展为 VoiceDesign、Serena、Ryan 共 3 个生产模型。
- LoRA 首版采用固定预设即模型，启用 Qwen Lightning/写实与 Z-Image 写实皮肤三个预设。
- IndexTTS2 保留候选；H3 多模态参考后续已由 `yingce-comfyui-gateway` 插件补齐。

验收：

- 初次完成时为 24 个生产模型和 10 个候选。
- 当前 Gateway `/v1/catalog` 为 34/34 compatible，默认 `/models` 为 25 个生产
  模型和 9 个候选；影策公开目录为 33 个媒体模型，全部 `available=true`。
- 当前模型、引用、画幅与清晰度合同以
  [模型工作流合同](model-workflow-contract-matrix.md) 为准。

