# 当前变更面

由于原始工作区没有 Git 元数据，本文件按功能列出当前本地开发和主要文件，不能代替精确提交 diff。

## 平台

### 参考入口与模型选择

- `platform/web/src/lib/model-selection.ts`
- `platform/web/src/pages/create/index.tsx`
- `platform/web/src/pages/create/creation-workspace.tsx`

行为：

- 未添加素材时，不因默认 T2V 隐藏参考入口。
- 添加素材后，按目标模型自己的 operation 和最低引用数校验。
- 图片、视频、音频分别处理，不把参考视频当图片。

### 模型能力与参数合同

- `platform/backend/internal/app/model_capability.go`
- `platform/backend/internal/app/model_capability_defaults.go`
- `platform/backend/internal/app/model_capability_validate.go`
- `platform/backend/internal/app/model_capability_screen_spec.go`
- `platform/backend/internal/app/channel_model_catalog.go`
- `platform/backend/internal/app/channel_model_catalog_capability.go`
- `platform/web/src/lib/model-capabilities.ts`
- `platform/web/src/lib/model-capabilities-workflow.ts`
- `platform/web/src/lib/video-screen-specs.ts`

行为：

- 按 workflow 拆分 T2V、I2V、首尾帧、R2V、多模态参考和视频处理。
- 增加参考视频/音频最低数量。
- 画幅、清晰度、FPS、质量和数量由模型合同驱动。
- 兼容旧模型配置时仍拒绝不支持的参数组合。

### 本地 ComfyUI 协议

- `platform/backend/internal/protocol/local_comfyui.go`
- `platform/backend/internal/protocol/local_comfyui_test.go`
- `platform/backend/internal/comfygateway/*`
- `platform/backend/cmd/comfyui-gateway/*`

行为：

- Native API 创建、轮询、取消和事件快照。
- 媒体 role/order 绑定。
- 任务结果本地资源化。
- Gateway sidecar 兼容性和模型文件预检。

### 资源与任务

- `platform/backend/internal/app/task_media_storage.go`
- `platform/backend/internal/app/task_media_recovery.go`
- `platform/web/src/lib/sha256.ts`
- `platform/web/src/services/image-storage.ts`
- `platform/web/src/services/file-storage.ts`

行为：

- HTTP IP 无 Web Crypto 时使用回退 SHA-256。
- 生成结果持久化到影策资源，后续本地读取。
- 保存失败任务可恢复，不必重新生成或重复付费。

### 文本模型

- `platform/backend/internal/app/text_thinking.go`
- `platform/web/src/lib/text-thinking.ts`

行为：

- DeepSeek 默认关闭 thinking，避免长 JSON 任务只产生推理流。

## Gateway

- `gateway/internal/comfygateway/*`
- `gateway/workflows/*`
- `gateway/deploy/*`

主要能力：

- workflow sidecar 和模型预检；
- 图片、视频、音频输出；
- H3、Wan、Qwen、FLUX、SDXL、Z-Image、Krea2；
- H3 T2V/I2V/首尾帧/R2V/多模态；
- LoRA 预设即模型；
- Native 结果绝对签名 URL；
- 队列、阶段和结果恢复。

## 插件

- `gateway/integrations/yingce-comfyui-gateway/manifest.json`
- `gateway/integrations/yingce-comfyui-gateway/contract.test.mjs`
- `gateway/integrations/yingce-comfyui-gateway/build.sh`

当前版本 `1.0.1`，Provider `local-comfyui-video`。插件只实现 Gateway 原生协议，不包含工作流与模型。

## 文档

- `platform/docs/local-comfyui/`
- `gateway/docs/`
- 本项目 `docs/`、`operations/`、`contracts/`
