# 运维目录

| 文件 | 用途 |
| --- | --- |
| `production-state.json` | 当前镜像、二进制、插件、目录和真实验收摘要 |
| `environment-variables.md` | 环境变量名称与用途，不含真实值 |
| `deploy/docker-compose.production.yml` | 当前 `dt-net1` 编排文件快照 |
| `backup-and-recovery.md` | 备份位置与恢复顺序 |
| `runbook.md` | 日常巡检和故障排查 |

生产机密不进入本目录。实际 `.env`、管理员密码、Gateway Token、数据库密码和 Cookie
应由密码管理器或服务器受保护目录管理。
