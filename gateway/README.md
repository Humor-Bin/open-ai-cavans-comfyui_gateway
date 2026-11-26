# ComfyUI Gateway

独立部署在 ComfyUI 侧的生成网关。影策、脚本和其他客户端只提交工作流 ID 与语义参数，不接触 ComfyUI 节点图。

## 边界

- 本仓库不依赖 `open-ai-canvas` 的 Go module、数据库或任务系统。
- ComfyUI 只负责推理。
- 影策继续负责项目、剧本、分镜、权限、计费、资源和成片流程。
- 工作流由本仓库的 `workflows/` 独立维护。

## 接口

| 调用面 | 用途 |
| --- | --- |
| `POST /v1/tasks` | 原生异步任务 |
| `GET /v1/tasks/{id}` | 任务状态和结果 |
| `DELETE /v1/tasks/{id}` | 定向取消 |
| `GET /v1/catalog` | 节点、模型和字段兼容性预检 |
| `POST /v1/images/generations` | OpenAI Images 兼容文生图 |
| `POST /v1/images/edits` | OpenAI Images 兼容图片编辑 |
| `POST /v1/audio/tasks` | 异步音频任务 |
| `POST /api/v1/comfyui/comfyui_workflow/{id}` | AutoDL/影策工作流兼容 |
| RunningHub 接口 | `/api/openapi/getJsonApiFormat`、`/task/openapi/*` |

`/health` 公开；其他接口要求 Bearer Token 或原始 Token。RunningHub 兼容面允许通过请求体 `apiKey` 鉴权。

结果临时地址使用 HMAC 签名，默认 30 分钟过期。影策后端必须下载并持久化结果，不能把 `/view` 地址当永久素材。配置 `YINGCE_COMFY_PUBLIC_BASE_URL` 后，Native API 返回绝对签名 URL；未配置时返回相对 `/view` 地址。

## 影策原生插件

参考视频等完整媒体输入使用本仓库维护的独立插件：

```text
source: integrations/yingce-comfyui-gateway
package: dist/yingce-comfyui-gateway.yingce-plugin
provider: local-comfyui-video
```

插件只实现 Gateway 原生任务协议。工作流、LoRA、参数和媒体槽位仍由 sidecar 维护。

```bash
node --test integrations/yingce-comfyui-gateway/contract.test.mjs
integrations/yingce-comfyui-gateway/build.sh
```

发布包通过影策管理端“插件中心 → 上传插件”安装。当前生产版本
`1.0.1` 的安装摘要为
`99e8c8020d245c0916447e17c47e4a71181304cf2986af9ae5ce1707b250679b`。

## 构建和测试

```bash
make test
make build
```

要求 Docker 可用。生成物位于 `bin/comfyui-gateway`。

宿主机没有 `make` 时可直接运行：

```bash
docker run --rm -v "$PWD:/src" -w /src golang:1.25-alpine \
  /usr/local/go/bin/go test ./...
docker run --rm -v "$PWD:/src" -w /src \
  -e CGO_ENABLED=0 -e GOOS=linux golang:1.25-alpine \
  /usr/local/go/bin/go build -trimpath -o bin/comfyui-gateway ./cmd/comfyui-gateway
```

## 启动

```bash
cp .env.example .env
chmod 600 .env
./deploy/comfyui-model-links.sh
./deploy/start_all.sh
./deploy/status.sh
```

ComfyUI 只监听 `127.0.0.1:18188`，Gateway 对外监听 `0.0.0.0:8188`。

如果宿主提供 `supervisorctl`，执行 `deploy/install-supervisor.sh` 将 ComfyUI
和 Gateway 纳入自动重启；没有 Supervisor 时 `start_all.sh` 自动回退到
`nohup + PID`。容器被重建后仍需重新执行安装脚本。

## 文档

- [开发架构](docs/architecture.md)
- [部署与运维](docs/operations.md)
- [影策接入](docs/open-ai-canvas.md)
- [影策原生插件](integrations/yingce-comfyui-gateway/README.md)
- [生产基线与验收](docs/production-baseline.md)
- [LoRA 使用与维护](docs/lora.md)
- [部署方案与任务规划](docs/deployment-plan.md)
- [外部方案评估](docs/alternatives.md)
- [本次部署验收记录](docs/acceptance-results.md)
