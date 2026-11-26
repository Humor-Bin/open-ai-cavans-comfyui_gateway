# PostgreSQL 数据迁移与短剧并发部署

`dt-net1` 已从 SQLite 切换到 PostgreSQL 15 + Redis，ComfyUI Gateway 继续使用同一个 backend 镜像和现有工作流目录。

## 为什么切换

短剧批量处理会同时写任务、短剧作业、文本增量、账单和资源记录。SQLite WAL 下，读事务升级为写事务时仍可能出现立即返回的 `SQLITE_BUSY_SNAPSHOT`，增加 `busy_timeout` 不能彻底解决。角色参考图、剧本和视频提示词并行后会直接暴露该问题。

PostgreSQL 允许独立事务并发写入，是短剧、多用户和多个 Worker 的正式部署基线。Redis 同时承担跨实例任务协调。

## 镜像

本机使用 `docker-compose.server.yml` 构建：

```bash
POSTGRES_PASSWORD=build-only \
DATABASE_URL='postgresql://open_ai_canvas:build-only@postgres:5432/open_ai_canvas?sslmode=disable' \
ALPINE_MIRROR=https://mirrors.aliyun.com/alpine \
docker compose -f docker-compose.server.yml build backend web
```

产物：

```text
open-ai-canvas-backend:server
open-ai-canvas-web:server
```

ComfyUI Gateway 与 backend 共用 `open-ai-canvas-backend:server`，因此必须和 backend 同一版本发布。

## 运行时编排

运行时使用：

```text
config/docker-compose.postgres.yml
```

该编排保留：

- PostgreSQL 15
- Redis 7
- backend
- ComfyUI Gateway
- web
- 原有 `open-ai-canvas-backend-data` 素材卷
- 原有 `open-ai-canvas-web-data`

它不直接使用 `docker-compose.server.yml` 作为运行文件，因为后者缺少 ComfyUI Gateway，并把 Web 固定到 `127.0.0.1:5173`。

## 数据迁移

迁移前停止 backend，并生成一致性快照：

```bash
docker compose --env-file config/.env -f config/docker-compose.sqlite.yml stop backend
```

使用 SQLite backup API 生成：

```text
/data/open_ai_canvas.postgres-migration.db
```

目标数据库为空时执行：

```bash
docker run --rm --network open-ai-canvas_default \
  -v open-ai-canvas-backend-data:/source:ro \
  -v /opt/open-ai-canvas/updates/migrate-sqlite-postgres-v106:/usr/local/bin/migrate-sqlite-postgres:ro \
  -e SQLITE_SOURCE_PATH=/source/open_ai_canvas.postgres-migration.db \
  -e DATABASE_URL="$DATABASE_URL" \
  --entrypoint /usr/local/bin/migrate-sqlite-postgres \
  open-ai-canvas-backend:server
```

工具在一个 PostgreSQL 事务中创建 schema、复制所有表并逐字段核对；任何失败都会回滚整个目标库。

## v106 迁移修复

首次真实迁移暴露并修复了三个问题：

1. `MigrateSchema` 会预置 `id_sequences` 和 `mcp_server_templates`，旧迁移器随后重复插入。现在首次迁移会先清空目标表的 schema seed，再镜像 SQLite。
2. `route_attempts.failure_message` 旧数据达到 1003 字符，而字段是 `varchar(1000)`。现在改为 `text`。
3. `billing_orders.error` 同样存在 1003 字符记录。schema v106 `provider_error_text_fields` 将持久化错误字段统一改为 `text`，不截断历史错误。

## 验收结果

```text
迁移表：155
迁移行：84,861
Schema：106
backend：healthy
gateway：healthy
web：healthy
PostgreSQL：healthy
Redis：healthy
```

切换后 backend 日志未再出现 `database is locked`。

## 回滚

保留：

```text
config/.env.sqlite.latest
config/.env.postgres
backups/.env.sqlite-<stamp>
backups/docker-compose.sqlite-<stamp>.yml
backups/open_ai_canvas-before-postgres-<stamp>.db
```

回滚时先停止 PostgreSQL 编排中的 backend/web，再恢复 SQLite `.env` 和旧 Compose。PostgreSQL 数据卷不要删除，便于排查迁移差异。

## 角色图 502

2026-11-23 的角色图失败记录：

```text
POST http://117.50.226.69:8188/prompt
dial tcp 117.50.226.69:8188: i/o timeout
```

这不是 PostgreSQL 或影策 Gateway 502，而是 ComfyUI 主机端口不可达。新实例恢复后旧 Cookie 会失效；必须从与 Gateway 相同出口 IP 的 `dt-net1` 主机重新登录，不能从其他出口地址登录后复制 Cookie。恢复流程：

1. 确认 `curl http://117.50.226.69:8188/` 可达。
2. 确认 Gateway `/models` 仍返回 13 个工作流。
3. 在短剧制作台点击“重试失败”，重排失败的 `cast_image` 和提示词任务。

在 ComfyUI 离线期间不要反复重排，否则只会产生重复的 502 任务。

本次恢复后已验证：

- ComfyUI `/object_info` 保留 Qwen、H3、Wan、SDXL、FLUX 和多媒体参考节点。
- 无需向 ComfyUI 重新导入工作流；Gateway 的 13 个 API Graph 独立挂载。
- SDXL 直连生成成功。
- 角色“李乾宸”参考图真实重跑成功并进入资源库。

如果同时运行本机 Gateway 和 `dt-net1` Gateway，需要分别保存两套 Cookie：

```text
本机：      .local/secrets/comfy.cookies
dt-net1：   /opt/open-ai-canvas/config/secrets/comfy.cookies
```

两套 Cookie 应分别从各自出口 IP 登录生成，不能互相覆盖。
