# 环境变量清单

本文件只记录变量名和用途，不保存真实值。

## 影策平台

| 变量 | 用途 |
| --- | --- |
| `CANVAS_BACKEND_ADDR` | Backend 监听地址 |
| `CANVAS_BACKEND_DATA_DIR` | 数据目录 |
| `CANVAS_DATABASE_DRIVER` | `postgres` 或开发 SQLite |
| `DATABASE_URL` | PostgreSQL 连接 |
| `REDIS_URL` | Redis 连接 |
| `CANVAS_PUBLIC_BASE_URL` | 影策公开访问地址 |
| `CANVAS_CORS_ORIGINS` | 允许的 Web Origin |
| `CANVAS_ALLOW_PRIVATE_UPSTREAMS` | 是否允许私网上游 |
| `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS` | 私网上游精确白名单 |
| `CANVAS_WORKER_CONCURRENCY` | 任务 worker 并发 |
| `CANVAS_CHANNEL_CONCURRENCY` | 单渠道并发 |
| `CANVAS_REGISTRATION_ENABLED` | 是否允许公开注册 |
| `YINGCE_AGENT_URL` | 独立 Agent 地址 |
| `YINGCE_AGENT_TOKEN` | Agent 鉴权 |
| `CANVAS_LOG_LEVEL` | 日志级别 |
| `CANVAS_LOG_FORMAT` | 日志格式 |

## Gateway

| 变量 | 用途 |
| --- | --- |
| `YINGCE_COMFY_GATEWAY_TOKEN` | 影策到 Gateway 的 Bearer Token |
| `YINGCE_COMFY_URL` | Gateway 到 ComfyUI 的回环地址 |
| `YINGCE_COMFY_PUBLIC_BASE_URL` | Gateway 返回绝对结果 URL 的公网基址 |
| `YINGCE_COMFY_VIEW_SECRET` | `/view` 签名密钥 |
| `YINGCE_COMFY_VIEW_TTL` | 结果 URL 有效期 |
| `YINGCE_COMFY_ALLOWED_IPS` | Gateway 应用层来源白名单 |
| `YINGCE_COMFY_WORKFLOWS` | workflow 目录 |
| `YINGCE_COMFY_GATEWAY_ADDR` | Gateway 监听地址 |

## 关键约束

- `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS` 必须精确放行 Gateway 主机，不应允许全部私网。
- `YINGCE_COMFY_PUBLIC_BASE_URL` 必须是影策服务器可访问的 Gateway 地址。
- Gateway Token 和 View Secret 不得提交到 Git。
- 当前使用 IP 访问时依赖网络白名单；启用域名后再补 HTTPS。
