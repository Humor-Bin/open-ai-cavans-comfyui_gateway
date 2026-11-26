# 影策本地 ComfyUI 独立项目

这是影策编排平台、独立 ComfyUI Gateway、原生参考媒体插件、生产工作流和合同文档的伞形独立项目。

## 目标

本项目将生成编排与生成模型解耦：

```text
影策平台
  项目 / 剧本 / 分镜 / 任务 / 资源 / 权限 / 计费
        |
        v
yingce-comfyui-gateway 插件
  稳定 Gateway 原生协议
        |
        v
ComfyUI Gateway
  工作流注册 / 媒体上传 / 参数绑定 / 队列 / 结果
        |
        v
ComfyUI + 本地模型 + LoRA + workflow sidecar
```

影策源码不保存工作流节点、模型路径或 LoRA 强度。工作流专有能力由 Gateway 和渠道模型合同共同描述。

## 目录

| 路径 | 内容 |
| --- | --- |
| `platform/` | 影策当前源码快照，不包含 `.env`、运行数据、依赖和构建产物 |
| `gateway/` | 独立 ComfyUI Gateway、工作流、部署脚本和插件源码 |
| `gateway/integrations/yingce-comfyui-gateway/` | 直连 Gateway Native API 的影策插件 |
| `gateway/workflows/` | 34 个 API Graph 和 `.config.json` sidecar |
| `contracts/` | 当前生产目录快照和离线合同审计输入 |
| `docs/` | 架构、协议、部署、开发、升级、安全和变更面 |
| `operations/` | 生产状态、环境变量、备份和日常巡检 |
| `scripts/` | 构建、打包、合同审计和验证 |
| `release/` | 可安装插件包和发布说明 |

## 当前生产基线

| 项目 | 状态 |
| --- | --- |
| 影策编排 | `dt-net1`，schema 110，PostgreSQL + Redis + 独立 Agent |
| ComfyUI | `comfyui`，原生 API 仅监听回环地址 |
| Gateway | `comfyui`，对外端口 8188，34/34 工作流兼容 |
| Gateway 发布 | 25 个 production、9 个 candidate |
| 影策媒体目录 | 33 个可用模型：图片 15、视频 15、音频 3 |
| 参考视频插件 | `yingce-comfyui-gateway@1.0.1`，Provider `local-comfyui-video` |
| 插件摘要 | `99e8c8020d245c0916447e17c47e4a71181304cf2986af9ae5ce1707b250679b` |
| 参考视频 E2E | 1 图 + 1 视频成功，480×864、24 fps、5.166688 秒、H.264+AAC |

## 快速开始

验证当前源码：

```bash
./scripts/verify.sh
```

重新构建插件：

```bash
./scripts/package-plugin.sh
```

离线审计合同快照：

```bash
./scripts/audit-contracts.py \
  contracts/platform-model-catalog.json \
  contracts/gateway-catalog.json
```

生产部署和升级步骤见：

- [架构](docs/architecture.md)
- [协议](docs/protocols.md)
- [模型与工作流合同](platform/docs/local-comfyui/model-workflow-contract-matrix.md)
- [模型步数与采样合同](docs/model-step-contract.md)
- [工作流清单](docs/workflows.md)
- [部署](docs/deployment.md)
- [开发与验证](docs/development.md)
- [升级与发布](docs/release-and-upgrade.md)
- [维护手册](docs/maintenance.md)
- [安全边界](docs/security.md)
- [当前变更面](docs/change-surface.md)
- [源码来源](docs/source-provenance.md)

## 核心边界

1. `platform/` 只保留编排、任务、资源、模型目录和通用协议适配。
2. `gateway/` 是新工作流、模型文件、LoRA、采样参数和能力合同的主要发布单元。
3. `gateway/integrations/yingce-comfyui-gateway` 只实现稳定原生任务协议。
4. 参考图、参考视频、参考音频必须分别传递，禁止把视频或音频伪装成图片。
5. Gateway 临时 `/view` 地址必须由影策立即下载并持久化为资源。
6. 工作流变化后必须重新执行兼容性、合同审计和真实生成验收。
7. 仓库不保存账号、密码、Token、Cookie、生产数据库或用户素材。

## 版本

项目版本见 [VERSION](VERSION)，组件和基线版本见 [project-manifest.json](project-manifest.json)。
