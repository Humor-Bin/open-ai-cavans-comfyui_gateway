# 备份与恢复

## 生产备份

数据库备份由编排服务器执行，包含 PostgreSQL 业务数据。Gateway 备份包含：

- Gateway 二进制。
- workflow JSON 和 sidecar。
- 部署配置和环境变量（仅保存在受保护位置）。
- 插件包。
- 模型软链接清单。

## 已确认的变更前备份

| 变更 | 位置 |
| --- | --- |
| 渠道模型合同修复前 | `/shortdrama/backups/model-contract-reference-fix-20261126/channel_models.sql` |
| 参考视频原生合同前 | `/shortdrama/backups/reference-video-native-20261126/channel-models.sql` |
| Gateway 绝对结果 URL 前 | `/shortdrama/backups/gateway-absolute-output-20261126/` |
| PostgreSQL 迁移前 | `/shortdrama/backups/postgres-pre-v1872-20261125-120336/` |

备份位置属于生产服务器运维信息，不复制数据库正文或环境密钥到本仓库。

## 恢复顺序

1. 停止平台新任务提交。
2. 恢复 PostgreSQL。
3. 恢复 Gateway workflows 和二进制。
4. 恢复插件包并确认 Provider 摘要。
5. 启动 Gateway，确认 `/v1/catalog` 全部兼容。
6. 启动 Backend/Web，检查 `/api/health/ready`。
7. 验证一个图片和一个视频任务。
8. 恢复任务队列前确认没有重复任务 ID。

## 资源恢复

影策已成功持久化的资源不依赖 Gateway。恢复数据库后需要同时核对资源文件目录和数据库资源记录；不能只恢复其中一侧。
