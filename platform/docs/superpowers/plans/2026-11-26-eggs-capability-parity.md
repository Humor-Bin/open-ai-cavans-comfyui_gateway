# eggs 生成能力对齐与短剧衔接修复实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 部署高质量候选生成流、扩展视频清晰度、修复严格尾帧语义，并记录 eggs 短剧能力差距。

**Architecture:** ComfyUI 继续由独立 Gateway 管理；影策只修正短剧能力画像和模型选择。权重通过 `/model` 软链接暴露，新工作流以 candidate 状态发布，现有生产流不覆盖。

**Tech Stack:** Go 1.25、ComfyUI API Graph、Bash、PostgreSQL、React/TypeScript、ComfyUI `/object_info`。

**Spec:** `docs/superpowers/specs/2026-11-26-eggs-capability-parity-design.md`

## Global Constraints

- 不修改生产数据库 schema。
- 不把 ComfyUI Gateway 代码并入 `open-ai-canvas`。
- 不复制 `/model` 中的大权重，只建立软链接。
- 不在 720p/1080p 真实冒烟前把它设为生产默认。

### Task 1: Gateway 分辨率与目录合同

**Files:**
- Modify: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/internal/comfygateway/bind.go`
- Modify: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/internal/comfygateway/server.go`
- Test: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/internal/comfygateway/bind_test.go`
- Test: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/internal/comfygateway/repository_workflows_test.go`

- [x] 写失败测试：720p、1080p 分别绑定为 0.9、2.0MP，目录返回完整分辨率选项。
- [x] 运行 `go test ./internal/comfygateway -run 'Resolution|Catalog'`，确认失败。
- [x] 扩充 `videoResolutionMegapixels` 与目录 options。
- [x] 运行 Gateway 专项测试与 `go vet`。

### Task 2: 候选工作流和模型链接

**Files:**
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/h3-r2v-cinematic*.json`
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/h3-t2v-hq*.json`
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/h3-i2v-hq*.json`
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/qwen-image-21-t2i-25step*.json`
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/krea2-charactercard-two-pass*.json`
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/image-upscale-omnisr*.json`
- Create: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/video-frame-interpolation-2x*.json`
- Modify: `/shortdrama/comfyui-gateway/deploy/comfyui-model-links.sh`

- [x] 生成 API Graph，清空作者提示词和默认素材。
- [x] 为每个 Graph 写 sidecar，标 `catalog_status=candidate`。
- [x] 扩展软链接脚本，链接 Qwen 2.1、Cobijada、8-step LoRA、电影感 LoRA、latent upscaler 和 OmniSR。
- [x] 运行本地 Registry 测试，确认节点字段有效。

补充：GIMM 权重与核心加载器不兼容，已退役；补帧改用 eggs 官方 FILM
`film_net_fp16.safetensors`，并增加 FLOAT 帧率输出回归测试。

### Task 3: 短剧严格尾帧语义

**Files:**
- Modify: `backend/internal/app/drama_models.go`
- Modify: `web/src/pages/projects/create.tsx`
- Modify: `web/src/pages/projects/studio/panels.tsx`
- Test: `backend/internal/app/drama_catalog_reference_test.go`
- Test: `web/test/drama-model-choice.test.ts`

- [x] 写失败测试：R2V 不产生 `tailFrameChain=true`，尾帧模式不会选纯 R2V。
- [x] 运行 Go/Web 专项测试，确认失败。
- [x] 将 `TailFrameChain` 收敛为 `image_to_video`。
- [x] 用户切到不兼容模型时自动选择可用的 I2V 模型；没有 I2V 时明确提示切并行。
- [x] 保留历史作品的 R2V 安全降级路径。

### Task 4: 构建和部署

**Files:**
- Modify: `/shortdrama/comfyui-gateway/bin/comfyui-gateway`
- Modify: `/shortdrama/comfyui-gateway/workflows/`
- Deploy: `open-ai-canvas-backend:server-v1872`

- [x] 备份 Gateway 二进制、工作流和影策数据库。
- [x] 测试、构建并上传 Gateway。
- [x] 执行模型软链接脚本，刷新 `/object_info`。
- [x] 重启 Gateway 和 ComfyUI 所需的轻量刷新。
- [x] 构建并部署包含尾帧修复的 backend/web 镜像。

### Task 5: 渠道和验收

**Files:**
- Modify: `docs/local-comfyui/execution-log.md`
- Modify: `docs/local-comfyui/workflow-compatibility.md`
- Modify: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/workflows/README.md`
- Modify: `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway/docs/production-baseline.md`

- [x] 用 Bearer Token 调 `/v1/catalog`，确认候选流 compatible。
- [x] 从现有渠道读取新增模型并启用候选模型。
- [x] 运行 Gateway 原生图片/视频冒烟，检查输出尺寸、fps、音轨和文件可访问性。
- [ ] 浏览器检查短剧新建页：尾帧模式只列 I2V，R2V 可切换并行。
- [x] 写 eggs 能力对照与最终验收记录。
