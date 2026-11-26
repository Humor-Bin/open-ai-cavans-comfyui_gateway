# 模型生成故障完整修复实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 修复短剧多参考视频、重复重试、模型切换、图片编辑准入和安全重试的全部已知故障并部署到生产。

**Architecture:** 生产修复基于 v1.8.7.2/schema 110 快照；插件合同、后端准入与重试状态机分层修复，独立 ComfyUI Gateway 继续承载工作流执行。

**Tech Stack:** Go 1.25、GORM、PostgreSQL、Redis、Go test、Vite/TypeScript、Docker Compose。

**Spec:** `docs/superpowers/specs/2026-11-26-model-generation-remediation-design.md`

## Global Constraints

- 不修改生产数据库 schema。
- 不重新提交可能已成功的上游任务。
- 只部署基于 schema 110 的 v1.8.7.2 后端镜像。
- 所有生产切换保留当前镜像和数据库备份作为回滚点。

### Task 1: 本地 H3 视频引用契约

**Files:**
- Modify: `plugin-packages/autodl-comfyui/manifest.json`
- Modify: `plugin-packages/autodl-comfyui/README.md`
- Modify: `plugin-packages/autodl-comfyui/docs/interface.md`
- Test: `backend/internal/protocol/autodl_plugin_artifact_test.go`
- Test: `.local/cache/v1872-remote-source/backend/internal/app/codex_hotfix_test.go`

- [x] 增加插件契约测试，断言 `h3-r2v` 和 `h3-r2v-audio` 的图片容量均为 9。
- [x] 运行测试并确认当前失败。
- [x] 在插件 `videoReferences.models` 中加入三个本地 H3 模型。
- [x] 重新生成插件文档和 `.yingce-plugin`。
- [x] 运行插件、协议和后端专项测试。

### Task 2: 短剧目录与提交前模型兼容

**Files:**
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/drama_models.go`
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/drama_actions.go`
- Test: `.local/cache/v1872-remote-source/backend/internal/app/codex_hotfix_test.go`

- [x] 增加“无编号契约的视频模型进入 unavailable”测试。
- [x] 增加“切换到 T2V 且旧提示词含参考图编号时拒绝入队”测试。
- [x] 增加“剧情段超过目标模型时长时拒绝入队”测试。
- [x] 运行测试并确认失败。
- [x] 扩展模型目录契约检查，并复用 `prepareDramaSegment` 做段级预检。
- [x] 运行 app 专项测试。

### Task 3: 项目重试幂等与历史作业归并

**Files:**
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/drama_actions.go`
- Modify: `.local/cache/v1872-remote-source/backend/internal/repository/repository_drama.go`
- Test: `.local/cache/v1872-remote-source/backend/internal/app/drama_orchestrator_test.go`
- Test: `.local/cache/v1872-remote-source/backend/internal/app/codex_hotfix_test.go`

- [x] 增加重复调用 `RetryFailedDrama` 不重复创建作业的测试。
- [x] 增加同一剧情段多条失败作业只保留一条可重试作业的测试。
- [x] 运行测试并确认失败。
- [x] 在事务中归并失败作业、复用最新作业并取消 superseded 记录。
- [x] 增加项目级重试租约，重复请求返回冲突。
- [x] 运行短剧调度与仓储测试。

### Task 4: 图片编辑最少源图与准备阶段安全重试

**Files:**
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/model_capability.go`
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/model_capability_defaults.go`
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/model_capability_validate.go`
- Modify: `.local/cache/v1872-remote-source/backend/internal/app/task_lifecycle.go`
- Test: `.local/cache/v1872-remote-source/backend/internal/app/model_capability_test.go`
- Test: `.local/cache/v1872-remote-source/backend/internal/app/task_execution_contract_test.go`

- [x] 增加编辑模型无源图时准入失败测试。
- [x] 增加准备阶段未提交任务可安全重试测试。
- [x] 运行测试并确认失败。
- [x] 增加图片最少参考图能力与编辑模型默认值。
- [x] 允许 preparation 且未提交的失败释放旧预扣并重试。
- [x] 运行模型能力与任务生命周期测试。

### Task 5: 生产数据归并与部署

**Files:**
- Modify: `docs/content/docs/progress/pending-test.mdx`
- Modify: `docs/local-comfyui/execution-log.md`

- [x] 备份当前数据库、backend 镜像和 Web 镜像。
- [x] 构建 v1.8.7.2/schema 110 后端热补丁镜像并验证 schema。
- [x] 部署插件包并重启 backend。
- [x] 将当前 1,548 条失败作业归并为 62 条可重试作业。
- [x] 验证模型目录、重试接口和 health。

### Task 6: 真实生成验收

**Files:**
- Modify: `docs/content/docs/progress/pending-test.mdx`
- Modify: `docs/local-comfyui/execution-log.md`

- [x] 只放行 1 个剧情段生成视频。
- [x] 验证上游任务、资源入库、视频时长和音频。
- [x] 验证通过后放行其余段。
- [x] 运行 `go test` 专项、Web 测试、类型检查和构建。
- [x] 记录生产验收结果并检查容器、数据库 schema、任务与费用。
