# 部署与运维

## 目标目录

```text
/shortdrama/
├── ComfyUI/
├── comfyui-gateway/
├── logs/
└── run/
```

## 首次部署

1. 固定 ComfyUI commit，并用 Python 3.12 安装 `.venv`。
2. 执行 `deploy/comfyui-model-links.sh`。
3. 将 Gateway 二进制放到 `bin/comfyui-gateway`。
4. 创建权限为 `0600` 的 `.env`。
5. 如果镜像内有 `supervisorctl`，执行 `deploy/install-supervisor.sh`；否则执行 `deploy/start_all.sh`。
6. 执行 `deploy/status.sh` 或 `deploy/healthcheck.sh`。

ComfyUI 容器没有 systemd。当前生产容器自带 Supervisor，因此正式使用
`deploy/install-supervisor.sh` 把 ComfyUI 和 Gateway 注册为两个由 Supervisor
自动重启的程序。没有 Supervisor 时脚本仍回退到 `nohup + PID`。容器被重建后
需要重新执行安装脚本；只停止再启动同一容器时，Supervisor 会自动恢复。

如果平台支持容器启动命令，应把它配置为：

```text
/shortdrama/comfyui-gateway/deploy/start_all.sh
```

## 检查

```bash
curl http://127.0.0.1:18188/system_stats
curl http://127.0.0.1:8188/health
curl -H "Authorization: Bearer $YINGCE_COMFY_GATEWAY_TOKEN" \
  http://127.0.0.1:8188/v1/catalog
```

`/v1/catalog` 中核心工作流必须满足：

```text
compatible=true
missingNodeClasses=[]
missingModels=[]
```

`deploy/healthcheck.sh` 会在存在任何 `compatible=false` 或预检错误时返回非零，
可直接用于外部监控。

## 升级 Gateway

1. 构建并校验新二进制。
2. 备份当前二进制、工作流目录和 `.env`。
3. 替换二进制。
4. 执行 `stop_all.sh` 和 `start_all.sh`；Supervisor 模式会恢复自动重启。
5. 运行 `/v1/catalog` 和至少一次真实生成。

升级工作流不要求重启影策。影策重新读取模型目录后即可看到字段变化。

## 日志和清理

- ComfyUI：`/shortdrama/logs/comfyui.log`
- Gateway：`/shortdrama/logs/comfyui-gateway.log`
- ComfyUI input/output/temp：`/shortdrama/ComfyUI/{input,output,temp}`

影策会下载并持久化结果。ComfyUI 本地产物应按保留期清理，不能当长期素材库。

## 备份与恢复

ComfyUI 侧：

```bash
/shortdrama/comfyui-gateway/deploy/backup-gateway.sh
```

会把二进制、工作流、部署脚本和 `0600` 环境文件打包到 `/shortdrama/backups`。
Supervisor 同时托管每日备份循环，备份日志位于
`/shortdrama/logs/gateway-backup.log`。

编排服务器 `dt-net1`：

```bash
/shortdrama/deploy/backup-orchestration-db.sh
/shortdrama/deploy/restore-orchestration-backup.sh \
  /shortdrama/backups/orchestration-db-YYYYmmdd-HHMMSS.sql.gz
```

备份脚本使用 PostgreSQL 一致性 dump、gzip 校验、SHA-256 和 14 天保留期。
恢复脚本只恢复到临时数据库，检查迁移、用户、渠道和模型数量后自动删除临时库，
不会覆盖生产库。

`dt-net1` 当前安装的 cron 为每天 03:20 执行一次备份，日志写入
`/shortdrama/backups/orchestration-backup.log`。升级脚本后应再次手动执行一次并做恢复演练。

## 故障排查

### 8188 可用但 18188 不可用

检查 Gateway 进程、Token 和日志。ComfyUI 只监听回环，8188 不应从公网访问。

### 401

AutoDL 兼容接口使用原始 `Authorization: <token>`；OpenAI 和原生接口使用 `Authorization: Bearer <token>`。两套均可被 Gateway 接受。

### 模型缺失

重新执行 `deploy/comfyui-model-links.sh`，然后检查 `/v1/catalog` 的 `missingModels`。

### 结果 401 或过期

签名地址默认 30 分钟有效。影策必须在任务成功后立即下载。重复播放历史结果时应由影策返回自己的资源地址。

### GPU 显存不足

先确认 H3 使用的是 `qwen3vl_32b_minimax_h3_int4_convrot.safetensors`，不要切回 NVFP4。降低并发并清理 ComfyUI 模型缓存后再测试。

### 403 forbidden_client

调用方不在 `YINGCE_COMFY_ALLOWED_IPS` 中。生产只应加入编排服务器出口 IP 和
`127.0.0.1/32`；不要通过扩大到全网来绕过白名单。
