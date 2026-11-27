# dt-net1 本地镜像部署

该部署把构建好的影策、后端和 ComfyUI Gateway 镜像上传到 `dt-net1`，不迁移或修改优云 ComfyUI。

> 当前正式运行基线已切换为 PostgreSQL 15 + Redis 7。原 SQLite 编排和数据库仅保留为迁移来源与回滚副本，详细过程见 [PostgreSQL 数据迁移](postgresql-migration.md)。

## 部署包

本机生成目录：

```text
.local/deploy/dt-net1/
├── images/open-ai-canvas-images.tar.gz
├── images/open-ai-canvas-backend-update.tar.gz
├── images/open-ai-canvas-backend-server-v106-final.tar.gz
├── images/open-ai-canvas-server-images.tar.gz
├── images/open-ai-canvas-postgres-redis-images.tar.gz
├── data/backend-data.tar.gz
├── data/open_ai_canvas.db
├── config/docker-compose.yml
├── config/docker-compose.postgres.yml
├── config/.env
├── config/workflows/
├── config/secrets/comfy.cookies
├── deploy.sh
└── SHA256SUMS
```

数据库使用 SQLite 在线备份；其余后端数据保留 1 GB 目录内容，不包含 WAL 和 SHM 临时文件。

## 远端布局

```text
/opt/open-ai-canvas/
├── images/open-ai-canvas-images.tar.gz
├── images/open-ai-canvas-backend-update.tar.gz
├── data/backend-data.tar.gz
├── data/open_ai_canvas.db
├── config/docker-compose.yml
├── config/docker-compose.postgres.yml
├── config/.env
├── config/workflows/
├── config/secrets/comfy.cookies
└── deploy.sh
```

`deploy.sh` 会：

1. 导入 `open-ai-canvas-backend:local` 和 `open-ai-canvas-web:local`；若存在增量后端镜像，再覆盖导入最新后端。
2. 仅在数据库文件不存在时初始化 `open-ai-canvas-backend-data`。
3. 恢复文件和数据库，并把数据目录所有者设为容器的 `app` 用户。
4. 启动 backend、ComfyUI Gateway 和 web。

## 部署

当前 PostgreSQL 运行：

```bash
ssh dt-net1 'cd /opt/open-ai-canvas && \
  docker compose --env-file config/.env \
    -f config/docker-compose.postgres.yml up -d --remove-orphans'
```

旧 SQLite 恢复入口仅用于回滚：

```bash
ssh dt-net1 'install -d -m 700 /opt/open-ai-canvas'
rsync -az --info=progress2 .local/deploy/dt-net1/ dt-net1:/opt/open-ai-canvas/
ssh dt-net1 'cd /opt/open-ai-canvas && sha256sum -c SHA256SUMS.remote && sh ./deploy.sh'
```

## 访问

当前公网入口：

```text
http://39.97.254.223:3000/
```

仍可使用 SSH 隧道访问远端回环地址：

```bash
ssh -N -L 127.0.0.1:3399:127.0.0.1:3000 dt-net1
```

然后打开：

```text
http://localhost:3399/
```

运行环境同时允许公网 IP 与 SSH 隧道来源。生产数据库密码和完整 DSN 只保存在远端权限为 `0600` 的 `config/.env`：

```text
CANVAS_CORS_ORIGINS=http://39.97.254.223:3000,http://localhost:3000,http://127.0.0.1:3000,http://localhost:3399,http://127.0.0.1:3399,http://localhost:5173,http://127.0.0.1:5173
CANVAS_PUBLIC_BASE_URL=http://39.97.254.223:3000
CANVAS_DATABASE_DRIVER=postgres
REDIS_URL=redis://redis:6379/0
```

`http://39.97.254.223:3000`、SSH 隧道和本地 Vite 前端是不同浏览器 Origin。只配置其中一个时，其他入口会被 CORS 拒绝。该问题与镜像构建无关，原因是运行容器的 `CANVAS_CORS_ORIGINS` 未包含实际访问来源。不要用 `*` 规避；保留明确的受信来源列表。

修改 `.env` 后必须重建 backend 和 web：

```bash
docker compose --env-file config/.env -f config/docker-compose.yml \
  up -d --force-recreate backend web
```

backend 重建后也必须重建 web，避免 nginx 继续使用旧 backend 容器 IP 并返回 502。

SQLite 的 30 秒 busy timeout 只保留在旧回滚配置中。当前 `dt-net1` 已使用 PostgreSQL，短剧批量写入不再依赖 SQLite 写锁。

## Gateway

```text
ComfyUI Base URL: http://117.50.226.69:8188
Gateway 监听：     127.0.0.1:8799
Gateway 工作流：   13
```

Gateway 不直接暴露公网。backend 通过 Compose 网络中的 `comfyui-gateway:8799` 访问。

## 验收

远端本机：

```bash
curl -fsS http://127.0.0.1:3000/api/health
curl -fsS http://127.0.0.1:8799/health
curl -fsS http://127.0.0.1:8799/models
```

预期：

- backend health 为 `ok`，数据库和 runtime ready。
- backend 使用 `CANVAS_DATABASE_DRIVER=postgres`，schema ready 为 106。
- Gateway 连接 `http://117.50.226.69:8188`。
- `/models` 返回 13 个工作流。
- ComfyUI 登录页返回 HTTP 302，说明网络可达且仍需 Cookie 鉴权。

2026-11-23 实测结果：

- 镜像和两份数据文件 SHA-256 校验通过。
- backend、Gateway、web 均 healthy。
- 远端 API health 返回 `ready=true`。
- Gateway 返回 13 个模型。
- 远端数据库保留中文渠道、Key 分组和 13 个中文模型展示名。
- 公网 `39.97.254.223:3000` 首页、健康检查和 CORS 响应均为 HTTP 200。
- SSH 隧道 `3399 -> 127.0.0.1:3000` 继续可用。

新增模型：

| Model Key | 展示名 | 能力 |
| --- | --- | --- |
| `sdxl-base-t2i` | SDXL Base 1.0 文生图 | 图片、文本输入、最多 4 张 |
| `flux1-schnell-t2i` | FLUX.1 Schnell 文生图 | 图片、文本输入、4 步快速生成 |
| `wan21-t2v` | Wan 2.1 1.3B 文生视频 | 480P、16 fps、无音轨 |
| `wan21-i2v` | Wan 2.1 14B 图生视频 | 单首帧、480P、16 fps、无音轨 |

## 视频契约修复镜像

最近一次视频能力、画质和帧率修复镜像：

```text
backend: open-ai-canvas-backend:server
sha256: ddefb9a12b1c552006cafada73bf4617098b9ad736db67dd6ab6aec40357b070

web: open-ai-canvas-web:server
sha256: 66c7976fcbaff9acca874dcb42ea4aa948294f1bd46df8793e72cac2aece3377
```

部署包：

```text
.local/cache/open-ai-canvas-backend-video-contract-20261123.tar.gz
.local/cache/open-ai-canvas-web-video-contract-20261123.tar.gz
```

数据库更新前备份：

```text
/opt/open-ai-canvas/backups/open-ai-canvas-before-video-contract-20261123.sql.gz
/opt/open-ai-canvas/backups/workflows-before-video-contract-20261123.tar.gz
```

真实生成结果：

| 工作流 | 结果 |
| --- | --- |
| `h3-r2v-audio` | 4 张参考图、无独立参考音频；480×864、24 fps、5.167 秒、H.264+AAC |
| `h3-t2v` | 2:3、480p；544×800、24 fps、5.167 秒、H.264+AAC |
| `h3-i2v` | 单首帧；480×864、24 fps、5.167 秒、H.264+AAC |

本机同步使用同一 backend/web/Gateway 镜像和 SQLite 能力数据，`http://127.0.0.1:3000` 与 Gateway `8799` 健康，Gateway 返回 13 个模型。
