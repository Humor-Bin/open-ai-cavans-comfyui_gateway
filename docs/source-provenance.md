# 源码来源与快照说明

## 快照来源

| 组件 | 来源路径 | 说明 |
| --- | --- | --- |
| 影策平台 | `/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main` | 当前工作区完整源码快照 |
| ComfyUI Gateway | `/home/caoxiaowei/Project/open-ai-canvas/comfyui-gateway` | 独立 Gateway 源码和全部 workflow |

## 版本边界

平台源码的 `VERSION` 文件为 `v1.8.6`，生产镜像发布标签为
`v1.8.7.2`。两者不能直接视为同一 Git 提交：

- 当前源码包含本地 ComfyUI Gateway、能力合同、参考媒体和短剧相关改动。
- 生产镜像摘要以 `project-manifest.json` 和 `operations/production-state.json` 为准。
- 原始两个工作目录都没有 `.git` 元数据，因此无法从本地对象库恢复精确提交历史。
- 本次尝试拉取官方 `v1.8.6` 进行逐文件 diff，但 GitHub 连接在 300 秒后超时。

## 变更归属

在取得可用官方基线之前，所有本地文件统一视为“当前工作快照”，不声称每个文件都是自研修改。已在 [change-surface.md](change-surface.md) 按功能和主要路径列出可确认的变更面。

后续应在独立项目 Git 仓库中维护自己的提交历史，不再依赖无 `.git` 的服务器目录判断版本。

## 排除内容

源码快照明确不包含：

- `.env`、Cookie、Token、密码、私钥。
- PostgreSQL、Redis、上传资源、任务数据库和浏览器缓存。
- `node_modules`、Go 构建缓存、前端 `dist`。
- 支付插件编译后的多平台大二进制。
- 生产数据库备份和用户素材。

## 校验

根目录的 `SOURCE_MANIFEST.sha256` 记录项目文件摘要。生成命令：

```bash
./scripts/generate-source-manifest.sh
```
