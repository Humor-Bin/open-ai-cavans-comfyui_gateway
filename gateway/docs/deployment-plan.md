# 部署方案与任务规划

## 目标

- 影策负责项目管理、剧本、分镜、Agent、用户权限、计费、素材库和成片流程。
- ComfyUI 只负责图片、视频和音频推理。
- Gateway 独立维护工作流、能力预检、协议兼容、任务状态和临时结果签名。
- 影策不复制 Gateway 源码；新增模型优先通过 Gateway sidecar 和现有影策协议接入。

## 阶段

| 阶段 | 工作 | 验收证据 | 状态 |
| --- | --- | --- | --- |
| P0 基线与审计 | 读取两份参考对话，核对 eggs、ai-hub、ComfyUI-OpenAI-API-Refactored 的边界 | 协议、安装、配置和复用边界明确 | 完成 |
| P1 生成节点 | 安装 ComfyUI、固定 Python/PyTorch/节点版本、链接 `/model` 权重 | GPU 识别、`/object_info`、34 个工作流预检 | 完成 |
| P2 Gateway | 独立仓库、Bearer/HMAC、OpenAI/AutoDL/Async Audio 兼容、目录和队列 | Gateway 单测、`/v1/catalog` 34/34 兼容 | 完成 |
| P3 编排节点 | `dt-net1` 部署 Web/Backend/PostgreSQL/Redis/Agent 和低内存限制 | 五容器 healthy、schema 110、ready=true | 完成 |
| P4 模型接入 | 建系统渠道、清理未分类占位、配置协议/能力/价格并验证公开目录 | 24 个生产模型 `available=true`，未分类为 0 | 完成 |
| P5 真实 E2E | 由影策任务入口生成图片、编辑、视频、音频并下载资源 | 24 个生产模型的验收样本和任务 ID | 完成 |
| P6 运维加固 | Supervisor、IP 白名单、数据库和 Gateway 备份、恢复演练 | 自动重启、403 外部拒绝、备份 SHA-256、恢复临时库 | 完成 |
| P7 外部网络 | 云安全组 8188 限制到 `dt-net1` 出口 IP | 云控制台安全组规则截图或审计记录 | 待用户在云控制台确认 |

## 执行顺序

1. 先生成并校验 Gateway 二进制，再备份现有二进制、工作流和 `.env`。
2. 部署 ComfyUI 模型软链接，执行节点/模型预检，不先向影策暴露模型。
3. 启动 Gateway，完成 OpenAI、AutoDL 和异步音频协议的真实调用。
4. 在影策创建系统渠道，导入模型目录，再逐个写入协议、能力和价格合同。
5. 每个模型从影策任务入口完成一次真实生成；未通过的工作流保持禁用。
6. 启用 Supervisor、IP 白名单和备份任务，最后做平台级回归。

## 验收门槛

- `/v1/catalog` 无缺失节点、缺失模型或 `compatible=false`。
- 影策 `/api/model-catalog` 只出现已验收模型，且每项 `available=true`。
- 图片任务结果写入影策资源库，尺寸和 MIME 正确。
- 视频任务结果为 H.264+AAC，画幅、帧率、时长符合模型合同。
- 音频任务结果可由 `ffprobe` 识别，MIME 和时长正确。
- Gateway 临时 `/view` 地址不会成为影策长期素材地址。
- 外部非白名单来源访问受保护端点返回 403；编排节点仍可正常调用。
- PostgreSQL dump 能恢复到临时库并通过表数量检查，且演练后临时库被删除。

## 后续扩展

- 文本编排继续使用影策现有文本模型渠道。
- 字幕和成片导出继续由影策的 Whisper/FFmpeg/时间线能力负责。
- 需要参考视频的多模态 H3 模型，应先发布可维护的影策协议插件，再在
  `/api/model-catalog` 中启用。
- 启用域名时只更新 Base URL、CORS 和证书；Gateway 工作流合同不随域名变化。
