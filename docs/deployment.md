# 部署

## 拓扑

```text
dt-net1
  platform/web         :3000
  platform/backend     内网 :8080
  platform/postgres
  platform/redis
  platform/yingce-agent

comfyui
  ComfyUI              127.0.0.1:18188
  Gateway              0.0.0.0:8188
  Supervisor           自动重启
```

## 平台构建

在 `platform/` 中根据实际发布方式构建。正式生产应继续使用仓库受管部署文件和固定镜像摘要，不要用开发 Compose 替代生产编排。

必要环境变量名称见 `platform/.env.example`。生产环境至少确认：

- PostgreSQL `DATABASE_URL`
- Redis `REDIS_URL`
- `CANVAS_BACKEND_DATA_DIR`
- `CANVAS_PUBLIC_BASE_URL`
- `CANVAS_CORS_ORIGINS`
- `CANVAS_ALLOW_PRIVATE_UPSTREAMS`
- `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS`
- `YINGCE_AGENT_URL` / `YINGCE_AGENT_TOKEN`

## Gateway 构建

```bash
cd gateway
docker run --rm -v "$PWD:/src" -w /src \
  -e CGO_ENABLED=0 -e GOOS=linux golang:1.25-alpine \
  /usr/local/go/bin/go build -trimpath -o bin/comfyui-gateway ./cmd/comfyui-gateway
```

启动模板见 `gateway/.env.example`、`gateway/deploy/start_all.sh` 和
`gateway/deploy/supervisord.conf`。

关键变量：

- `YINGCE_COMFY_GATEWAY_TOKEN`
- `YINGCE_COMFY_URL`
- `YINGCE_COMFY_PUBLIC_BASE_URL`
- `YINGCE_COMFY_VIEW_SECRET`
- `YINGCE_COMFY_VIEW_TTL`
- `YINGCE_COMFY_ALLOWED_IPS`

## 安装原生插件

```bash
./scripts/package-plugin.sh
```

然后由管理员在影策插件中心上传：

```text
release/yingce-comfyui-gateway.yingce-plugin
```

安装后：

1. 确认 Provider `local-comfyui-video` 为 enabled。
2. 参考视频模型绑定插件 SHA。
3. 读取模型目录并检查名称、价格、启停和 `protocolRelease`。
4. 从影策任务入口完成真实参考视频生成。

## 结果地址

Gateway 必须配置可被影策访问的 `YINGCE_COMFY_PUBLIC_BASE_URL`。否则 Native
结果只返回相对 `/view`，任务恢复保存可能丢失下载上下文。

## 部署验收

至少执行：

```bash
./scripts/verify.sh
curl -fsS http://<platform>/api/health/ready
ssh comfyui /shortdrama/comfyui-gateway/deploy/healthcheck.sh
```

随后完成一条图片、一条视频、一条参考视频和一条音频真实任务。
