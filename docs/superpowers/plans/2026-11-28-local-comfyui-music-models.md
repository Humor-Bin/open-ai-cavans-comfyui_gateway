# 本地歌曲模型渠道接入实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 ACE-Step 1.5 Turbo 文本/参考音色版本和 MiniMax Music 3 接入现有本地 ComfyUI 渠道。

**Architecture:** Gateway 新增独立音乐任务端点，把歌词、标签、音色说明、时长、BPM、调性和可选参考音频映射到两个模型工作流；新插件只负责平台与 Gateway 的音乐线协议；现有 TTS 协议不变。

**Tech Stack:** Go 1.25、ComfyUI API Workflow、PostgreSQL、Yingce Plugin v2、Docker

**Spec:** `docs/superpowers/specs/2026-11-28-local-comfyui-music-design.md`

## Global Constraints

- 权重只通过符号链接从 `/model/ModelScope/Comfy-Org` 挂入，不复制 100GB 级模型。
- ACE 文本版不得接收参考音频；ACE 参考版必须有参考音频；MiniMax 不接受参考音频。
- 默认歌曲时长 60 秒，允许 5–300 秒；参考音频最多 1 段、30MB、60 秒。
- 不改现有 Qwen3-TTS、IndexTTS2 和视频工作流行为。
- 所有新行为先写失败测试，再写最小实现。

### Task 1: 注册本地权重并验证 loader

**Files:**
- Remote symlink: `/shortdrama/ComfyUI/models/diffusion_models`
- Remote symlink: `/shortdrama/ComfyUI/models/text_encoders`
- Remote symlink: `/shortdrama/ComfyUI/models/vae`

**Interfaces:**
- Produces: ComfyUI `UNETLoader` 可读取 ACE/Music3 模型，`DualCLIPLoader`/`CLIPLoader` 可读取文本编码器，`VAELoader` 可读取音频 VAE。

- [x] 为 ACE 链接 `acestep_v1.5_turbo.safetensors`、两个 qwen encoder 和 `ace_1.5_vae.safetensors`。
- [x] 为 Music3 链接 fp16 DiT、pruned int8 encoder 和 Music3 VAE。
- [x] 查询 `/object_info`，三个 loader 的选择项必须包含上述文件名。

### Task 2: 增加 Gateway 音乐字段和 API 工作流

**Files:**
- Create: `gateway/workflows/ace-step-1.5-turbo.json`
- Create: `gateway/workflows/ace-step-1.5-turbo.config.json`
- Create: `gateway/workflows/ace-step-1.5-turbo-voice-ref.json`
- Create: `gateway/workflows/ace-step-1.5-turbo-voice-ref.config.json`
- Create: `gateway/workflows/minimax-music3.json`
- Create: `gateway/workflows/minimax-music3.config.json`
- Modify: `gateway/internal/comfygateway/types.go`
- Modify: `gateway/internal/comfygateway/bind.go`

**Interfaces:**
- Produces field sources `lyrics`, `tags`, `voice_description`, `bpm`, `keyscale`.
- Produces `BindValues` and `NativeCreateRequest` fields with the same JSON names.

- [x] 先写 `bind_test.go`：assert tags/lyrics/voice/BPM/key/duration 和参考音频连接。
- [x] 运行定向测试，确认因字段不存在失败。
- [x] 添加字段、绑定逻辑和三组 API 工作流。
- [x] 运行 `go test ./internal/comfygateway -run 'Ace|Music'`，确认通过。

### Task 3: 增加独立音乐任务端点

**Files:**
- Modify: `gateway/internal/comfygateway/compat.go`
- Modify: `gateway/internal/comfygateway/server.go`
- Test: `gateway/internal/comfygateway/compat_test.go`

**Interfaces:**
- `POST /v1/audio/music/tasks`
- `GET /v1/audio/music/tasks/{taskId}`
- Request fields from the spec; response audio URL uses the existing signed view.

- [x] 写测试：ACE 文本创建、ACE 参考音频创建、MiniMax 拒绝参考音频。
- [x] 运行测试，确认 404/行为缺失失败。
- [x] 实现创建、查询、能力校验和音频结果映射。
- [x] 运行 Gateway 全量测试。

### Task 4: 新增 local-comfyui-music 插件

**Files:**
- Create: `plugin-packages/local-comfyui-music/manifest.json`
- Create: `plugin-packages/local-comfyui-music/README.md`
- Create: `plugin-packages/local-comfyui-music/docs/interface.md`
- Build: `plugin-packages/local-comfyui-music.yingce-plugin`

**Interfaces:**
- Provider capability `audio`。
- Body maps prompt→lyrics、audioInstructions→tags、providerOptions→duration/BPM/key，
  第一个 `request.audios`→`referenceAudio`。
- Poll maps audio_url to `response.audios`.

- [x] 写插件契约测试，确认三个模型和参考音频字段进入 body。
- [x] 运行测试确认插件包缺失失败。
- [x] 添加 manifest 并运行插件构建/校验。

### Task 5: 安装插件并添加渠道模型

**Files:**
- Installed package: `/srv/open-ai-canvas/data/backend/plugin-packages/local-comfyui-music.yingce-plugin`
- PostgreSQL: `model_channels`, `channel_models`

**Interfaces:**
- Channel `CHANNEL_000001` gains three enabled audio models with stable keys.

- [x] 备份渠道模型表。
- [x] 安装插件并加载 release。
- [x] 添加/更新三个模型，设置价格、能力和模型显示名。
- [x] 通过 `/api/model-catalog` 确认三个模型都 available。

### Task 6: 部署和真实 E2E

**Files:**
- Build: backend, Gateway, web images only if code changed.
- Deploy: `/srv/open-ai-canvas/deploy/docker-compose.yml`

**Interfaces:**
- Internal `http://10.0.20.36:3000`
- Public `http://39.97.254.223:3100`

- [x] 部署 Gateway r5、backend 和 Web（如插件/前端有改动）。
- [x] 提交 ACE 文本音色 30 秒任务，验证进度和 MP3/FLAC。
- [x] 提交 ACE 参考音频 30 秒任务，验证参考分支。
- [x] 提交 MiniMax Music 3 30 秒任务，验证进度和音频。
- [x] 确认内网、公网、渠道目录和项目数据正常。

