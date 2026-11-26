# 影策本地 ComfyUI 部署

本文只负责影策、后端和 ComfyUI Gateway 的部署与接入。ComfyUI 节点、模型和工作流见 [ComfyUI 部署与模型使用](comfyui-deployment.md)。

## 目标拓扑

```text
浏览器
  |
  v
影策 Web :3000
  |
  v
影策后端 :8080
  |
  v
ComfyUI Gateway :8799
  |
  v
ComfyUI :8188
```

- 浏览器只访问影策 `3000`。
- 后端通过容器网络访问 Gateway。
- Gateway 通过内网访问 ComfyUI。
- ComfyUI 不应直接暴露公网。

## 本地验收启动

仓库已在 `docker-compose.local.yml` 提供可选的 `comfyui-gateway` 服务。Gateway 使用 `local-comfyui` profile，默认不会影响普通本地开发启动。

先准备不被 Git 跟踪的 Cookie 文件：

```bash
mkdir -p .local/secrets
: > .local/secrets/comfy.cookies
chmod 600 .local/secrets/comfy.cookies
```

ComfyUI 无访问密码时，空 Cookie 文件即可。启用网页密码时，必须填入浏览器登录后的 Netscape Cookie 文件，不能把密码直接写进 Compose 或文档。

启动全部服务：

```bash
export COMFYUI_URL=http://host.docker.internal:8188
export COMFYUI_COOKIE_FILE="$PWD/.local/secrets/comfy.cookies"
export CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS=comfyui-gateway
export CANVAS_CORS_ORIGINS=http://localhost:3000

docker compose -f docker-compose.local.yml \
  --profile local-comfyui up -d --build
```

ComfyUI 位于另一台可信内网机器时，把 `COMFYUI_URL` 改为该机器地址：

```bash
export COMFYUI_URL=http://comfyui.internal:8188
```

容器内无法解析的局域网域名，需要在服务器 DNS 或 Compose `extra_hosts` 中明确配置。

检查：

```bash
curl --noproxy '*' http://127.0.0.1:3000/api/health
curl --noproxy '*' http://127.0.0.1:8799/health
docker compose -f docker-compose.local.yml --profile local-comfyui ps
```

健康检查只证明入口可用；最终验收必须在 [http://localhost:3000](http://localhost:3000) 完成一次真实图片和视频生成。

## 宿主机开发模式

后端直接运行在宿主机时，Gateway 也启动在宿主机：

```bash
cd backend
NO_PROXY=127.0.0.1,localhost \
YINGCE_COMFY_URL=http://127.0.0.1:8188 \
YINGCE_COMFY_WORKFLOWS=../docs/local-comfyui/workflows \
YINGCE_COMFY_COOKIE_FILE=../.local/secrets/comfy.cookies \
go run ./cmd/comfyui-gateway -listen 127.0.0.1:8799
```

后端环境：

```bash
export CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS=127.0.0.1
```

然后按仓库普通开发方式启动后端和 Web。`127.0.0.1` 必须精确放行，不能设置“允许全部私网”代替。

## 在影策中创建本地渠道

首次使用注册管理员账号后，进入系统渠道管理：

1. 新建系统渠道，名称可填 `Local ComfyUI Gateway`。
2. Base URL：
   - Compose 内后端：`http://comfyui-gateway:8799`
   - 宿主机后端：`http://127.0.0.1:8799`
3. API Key 填占位值 `local`。当前 Gateway 不校验该值，但影策通用渠道合同要求非空。
4. 不要填写第三方 RunningHub 密钥。
5. 点击“读取模型”。Gateway 的 `/models` 会返回全部已登记工作流及中文展示名。
6. 新导入模型会直接带 `local-comfyui-*` 协议、operation、图片/视频/音频槽位、比例、时长、分辨率和 fps；已有本地模型会在重新读取时刷新执行合同，但保留管理员自定义展示名、标签、价格和启用状态。
7. 导入后只需配置价格并启用，不再逐项手工填写工作流能力。

模型配置：

| 显示用途 | Model Key / Provider Model Key | 能力 | 协议 |
| --- | --- | --- | --- |
| Qwen 2512 文生图 | `qwen-image-2512-t2i` | image | `local-comfyui-image` |
| Qwen Edit 单图 | `qwen-image-edit-2511` | image | `local-comfyui-image` |
| Qwen Edit 双图 | `qwen-image-edit-2511-multi` | image | `local-comfyui-image` |
| H3 文生视频 | `h3-t2v` | video | `local-comfyui-video` |
| H3 图生视频 | `h3-i2v` | video | `local-comfyui-video` |
| H3 双参考视频 | `h3-r2v` | video | `local-comfyui-video` |
| H3 首尾帧视频 | `h3-i2v-first-last` | video | `local-comfyui-video` |
| H3 参考音色视频 | `h3-r2v-audio` | video | `local-comfyui-video` |
| H3 图片+视频+音频参考 | `h3-r2v-multimodal` | video | `local-comfyui-video` |
| SDXL Base 1.0 文生图 | `sdxl-base-t2i` | image | `local-comfyui-image` |
| FLUX.1 Schnell 文生图 | `flux1-schnell-t2i` | image | `local-comfyui-image` |
| Wan 2.1 1.3B 文生视频 | `wan21-t2v` | video | `local-comfyui-video` |
| Wan 2.1 14B 图生视频 | `wan21-i2v` | video | `local-comfyui-video` |

Model Key 必须与 Gateway 工作流 ID 完全一致。能力配置由 Gateway 目录生成，保存后按实际运营需要设置价格并启用模型。

本机 Compose 部署必须在 `.env` 精确放行 Gateway 主机，并给参考素材签出浏览器可访问的地址：

```text
CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS=comfyui-gateway
CANVAS_PUBLIC_BASE_URL=http://localhost:3000
COMFYUI_URL=http://<comfyui-host>:8188
DATABASE_URL=file:/data/open_ai_canvas.db?_busy_timeout=30000&_journal_mode=WAL&_foreign_keys=on&_synchronous=NORMAL
```

不要把 `CANVAS_ALLOW_PRIVATE_UPSTREAMS` 改为开启全部私网。修改后重建 backend。

SQLite 仅适合单机低并发。短剧批量分镜和提示词会产生并发写入，部署应使用 30 秒 busy timeout；多人或高并发生产使用应迁移 PostgreSQL。

Gateway 目录会自动生成多模态模型能力，例如 `h3-r2v-multimodal` 的当前合同为：

```text
maxImages=9
minVideos=1
maxVideos=1
maxAudios=1
operations=reference_to_video
defaultOperation=reference_to_video
```

## 画布验收

### 图片

1. 打开画布，选择 `qwen-image-2512-t2i`。
2. 比例选择 `1:1` 或 `9:16`。
3. 输入人物/场景提示词，提交生成。
4. 任务中心应经历排队、处理中、成功。
5. 素材库应保存 PNG，而不是保存 Gateway 的临时 `/view` 地址。

图片编辑：

- 单图选择 `qwen-image-edit-2511`，连接一张参考图。
- 双图选择 `qwen-image-edit-2511-multi`，连接两张参考图。
- 两张图的 order 必须稳定为 0、1，不能依赖浏览器数组偶然顺序。

### 视频

1. T2V 选择 `h3-t2v`，比例 `9:16`，时长 5 秒。
2. I2V 选择 `h3-i2v`，连接一张图片并标记为首帧。
3. R2V 选择 `h3-r2v`，连接两张普通参考图，正文使用 `<Picture 1>` 和 `<Picture 2>`。
4. 首尾帧选择 `h3-i2v-first-last`，连接首帧和尾帧。
5. 参考音色选择 `h3-r2v-audio`，连接一张角色图和一段音频。
6. 多模态选择 `h3-r2v-multimodal`，同时连接角色图、参考视频和参考音频。
7. 检查结果 MP4 同时包含 H.264 视频流和 AAC 音频流。

多模态附件入口只显示图片、视频、音频都未超过模型能力上限的素材。若视频是灰显状态，先检查该模型 `maxVideos`，再检查素材本身是否超过时长或大小限制。

### 取消

排队任务应通过 Gateway 定向删除；运行中任务应只 interrupt 当前 `prompt_id`。避免取消其他用户或手工提交的 ComfyUI 任务。

## 数据与备份

- `backend-data` 保存影策账号、项目、任务和资源。
- ComfyUI 模型目录单独挂载，不能混入影策数据卷。
- Gateway 工作流目录只读挂载。
- Cookie 文件权限保持 `0600`，不提交到 Git，不写入日志。
- 升级前备份数据库和 ComfyUI 工作流；模型权重可按清单重新下载或从共享存储恢复。

## 故障排查

### 影策提示私网上游被拒绝

确认 `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS` 只包含实际 Gateway 主机名，并重建后端容器。容器环境变量不会因 Compose 文件变化自动进入已运行容器。

### Gateway 返回 403 invalid_origin

确认 Gateway 连接的是正确 ComfyUI Base URL。Gateway 会自动发送与 ComfyUI Base URL 同源的 `Origin` 和 `Referer`。

### Gateway 返回 401/403

更新 Cookie 文件并重启 `comfyui-gateway`。会话过期不是影策渠道 Key 问题。

### 任务成功但没有媒体

检查 Gateway 是否能通过 `/view` 下载输出。后端下载结果时也必须获准访问 Gateway 主机。

### 视频长时间处理中

H3 属分离式任务，worker 会释放并按间隔回查。查看 Gateway `/v1/tasks/{id}` 和 ComfyUI `/history/{prompt_id}`，不要重复提交新任务。
