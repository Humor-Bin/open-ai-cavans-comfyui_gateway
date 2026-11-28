# 生产基线与验收

## 部署拓扑

| 节点 | 地址 | 责任 |
| --- | --- | --- |
| `dt-net1` | `http://39.97.254.223:3000` | 影策 Web、Backend、PostgreSQL、Redis、yingce-agent |
| ComfyUI | `http://117.50.85.34:8188` | 独立 Gateway 公网入口 |
| ComfyUI 回环 | `127.0.0.1:18188` | ComfyUI 原生 API，不对公网监听 |
| 模型仓库 | `/model` | 云平台只读模型挂载，通过软链接进入 ComfyUI |

编排服务器和生成服务器只通过 HTTP Gateway 合同通信。Gateway 不进入影策 Go
module，不读取影策数据库，也不保存项目、角色、分镜或计费等业务数据。

## 编排服务器限制

- 内存约 1.7 GiB，另加 2 GiB Swap；只服务 2–3 名非并发用户。
- backend 限制 640 MiB，Agent 320 MiB，PostgreSQL 256 MiB，Redis 96 MiB。
- worker 并发为 2，Agent 会话上限为 1。
- 不恢复默认的 4 GiB backend / 4 GiB Agent 配置。

## 目录合同

Gateway 工作流 sidecar 支持两个发布状态：

- `production`：进入默认 `/models`，可由影策读取并用于生产任务。
- `candidate`：只进入 `/v1/catalog` 和 `/models?include_candidates=1`，用于独立验收。

缺省值按 `production` 处理。当前 `/v1/catalog` 共 45 个工作流，全部
`compatible=true`。影策公开目录当前有 44 个可用媒体模型：
图片 15、视频 23、音频 6。

## 生产模型范围

### 图片

| 模型 ID | 用途 |
| --- | --- |
| `qwen-image-2512-t2i` | Qwen Image 2512 通用文生图 |
| `qwen-image-edit-2511` | Qwen Image Edit 单图编辑 |
| `qwen-image-edit-2511-multi` | Qwen Image Edit 双图参考编辑 |
| `qwen-image-2512-lightning-4step` | Lightning 加速/质量对照 |
| `qwen-image-2512-realism-lora` | Qwen 基础 50 步 + 固定写实 LoRA 0.65 |
| `flux1-schnell-t2i` | FLUX Schnell 快速文生图 |
| `flux1-dev-t2i` | FLUX Dev 高质量文生图 |
| `sdxl-base-t2i` | SDXL 官方基线 |
| `sdxl-juggernaut-t2i` | SDXL 写实对照组 |
| `z-image-turbo-t2i` | Z-Image Turbo 快速文生图 |
| `z-image-turbo-photoreal-lora` | Z-Image + 固定写实皮肤 LoRA |
| `krea2-turbo-t2i` | Krea2 Turbo 写实/摄影对照 |

### 视频

| 模型 ID | 用途 |
| --- | --- |
| `h3-t2v` | MiniMax H3 文生视频 |
| `h3-i2v` | MiniMax H3 单首帧图生视频 |
| `h3-i2v-first-last` | MiniMax H3 首尾帧视频 |
| `h3-r2v` | MiniMax H3 双参考图视频 |
| `h3-r2v-audio` | MiniMax H3 参考图 + 参考音色视频 |
| `h3-r2v-audio-cinematic-upscaled` | H3 音色 + 电影感 LoRA + Latent 2x |
| `wan21-t2v` | Wan 2.1 文生视频对照组 |
| `wan21-i2v` | Wan 2.1 图生视频对照组 |
| `wan22-t2v` | Wan 2.2 T2V + Lightning 4-step |
| `wan22-i2v` | Wan 2.2 I2V + Lightning 4-step |

### 音频

| 模型 ID | 用途 |
| --- | --- |
| `qwen3-tts-voice-design` | 多语言、自由音色设计 |
| `qwen3-tts-serena` | 固定中文女声旁白 |
| `qwen3-tts-ryan` | 固定中文男声旁白 |
| `ace-step-1.5-turbo` | ACE-Step 歌词、风格与文本音色 |
| `ace-step-1.5-turbo-voice-ref` | ACE-Step 参考音频音色 |
| `minimax-music3` | MiniMax Music 3 完整歌曲与文本音色 |

三条歌曲工作流均已通过影策 `canvas_audio` 平台任务实测；ACE 文本、ACE 参考
音色和 MiniMax 均输出已保存的 MP3 资源。MiniMax 与 ACE 文本版不接收参考音频。

## 候选模型

| 模型 ID | 原因 |
| --- | --- |
| `indextts2-voice-clone` | Gateway 原生音色克隆已成功，但影策 `v1.8.7.2` async-audio 插件不能传参考音频 |
| `h3-t2v-hq` | eggs/官方 H3 8-step 高质量对照，1080p 已实测 |
| `h3-i2v-hq` | I2V 8-step，720p 已实测，可用于严格尾帧候选 |
| `h3-r2v-cinematic` | Cobijada + Ref2V + 电影感 LoRA，720p 已实测 |
| `h3-r2v-cinematic-upscaled` | 在 Cinematic 上接入 H3 latent 2x，已实测 |
| `h3-r2v-audio-cinematic-upscaled` | H3 音色、电影感 LoRA 与 latent 2x，原生与平台真实任务均已通过 |
| `h3-t2v-quality20` | H3 基础模型 20 步，质量/漂移对照 |
| `h3-i2v-quality20` | 单首帧 H3 20 步，质量/漂移对照 |
| `h3-i2v-first-last-quality20` | 首尾帧 H3 20 步 |
| `h3-r2v-quality20` | 双参考图 H3 20 步 |
| `h3-r2v-audio-quality20` | 参考图 + 可选音色的 H3 20 步 |
| `h3-r2v-multimodal-quality20` | 图 + 视频 + 可选音色的 H3 20 步 |
| `h3-r2v-cinematic-quality20` | H3 20 步 + 电影感 LoRA |
| `qwen-image-21-t2i-25step` | eggs `Original_03` 的 Qwen Image 2.1 25-step |
| `krea2-charactercard-two-pass` | eggs CharacterCard 两阶段 latent 放大 |
| `image-upscale-omnisr` | OmniSR x4 图片后处理 |
| `video-frame-interpolation-2x` | eggs 官方 FILM 2x 补帧 |

候选模型不能通过把参考视频或音频伪装成图片字段来绕过合同。质量对比所需的
图片/视频候选已显式导入影策渠道。Gateway 原生插件当前为
`yingce-comfyui-gateway@1.0.2`；IndexTTS2 仍需独立音频插件。

## 已通过的真实任务

2026-11-25 的生产编排入口完成了以下真实任务。完整 Task/Resource ID 和耗时见
`docs/acceptance-results.md`。

- 12 个图片模型均生成了 1024×1024 PNG。
- H3 视频生成了 480×864、24 fps、带音轨的 H.264+AAC MP4。
- Wan 2.1/2.2 视频生成了 480×864、16 fps、5.0625 秒的 H.264 MP4；Wan 2.2
  另验证了 864×480 横屏。
- 三个 Qwen3-TTS 模型均生成可识别的 FLAC 音频；固定音色模型为 24 kHz 单声道。
- IndexTTS2 在 Gateway 原生接口生成 22.05 kHz 单声道 MP3，但因影策插件缺少参考
  音频输入而保持候选状态。
- H3 T2V HQ 1080p、H3 I2V HQ 720p、Cinematic 720p、
  Cinematic latent 2x、OmniSR x4 和 FILM 2x 均通过 Gateway 原生真实生成。
- H3 音色电影级 latent 2x 通过 1 图 + 1 音色、9 图 + 1 音色和平台
  `canvas_video` 三条真实任务；平台任务可停止且 ComfyUI 队列清零。
- `h3-r2v-multimodal` 通过影策原生插件完成 1 图 + 1 参考视频任务，输出
  480×864、24 fps、5.166688 秒、H.264+AAC，资源
  `443dd8bc6abfdd264973cf497087b8d5`。

所有成功结果均由影策后端下载为 `/api/resources/<id>/file`，没有把 Gateway 临时
签名地址当作长期素材。

## 尾帧合同

`h3-i2v`、`h3-i2v-hq`、`wan21-i2v` 和 `wan22-i2v` 通过
`dramaTailFrameByModel=omni-first-frame` 声明真实尾帧续接；纯 R2V 工作流保持
`parallel-only`。生产渠道模型必须绑定当前插件包摘要
`b2faf177afde6890c0061add5722ca3d2d0d19028ef423fb072fced39b7da4fd`，
否则历史发行合同会覆盖新能力声明。

## 巡检

ComfyUI 节点：

```bash
/shortdrama/comfyui-gateway/deploy/status.sh
/shortdrama/comfyui-gateway/deploy/healthcheck.sh
supervisorctl status shortdrama-comfyui shortdrama-comfyui-gateway shortdrama-gateway-backup
```

编排节点：

```bash
curl -fsS http://127.0.0.1:3000/api/health/ready
docker compose -f /shortdrama/deploy/docker-compose.yml ps
/shortdrama/deploy/backup-orchestration-db.sh
```

`/health` 仅证明 Gateway 进程存在；`healthcheck.sh` 还必须验证已鉴权的
`/v1/catalog` 中全部工作流 `compatible=true`。

## 安全边界

- ComfyUI 原生端口只监听回环地址。
- Gateway API 使用 Bearer/原始 Token；结果 URL 使用短期 HMAC 签名。
- `YINGCE_COMFY_ALLOWED_IPS` 限制除 `/health` 外的调用方地址。
- 云安全组必须把 8188 限制到 `dt-net1` 出口 IP；应用白名单不能代替外层网络规则。
- 当前使用 IP 访问且未配置 TLS。生产密钥不能跨不可信公网明文传输；启用域名和
  HTTPS 时只调整 Base URL、CORS 和证书，不改变工作流合同。
- Qwen3-TTS 固定音色输出 FLAC。影策请求中的通用 `audioFormat=mp3` 不会触发
  Gateway 转码，但影策按真实 MIME 持久化；需要 MP3 时应在明确的上传/转码阶段处理。
- LoRA 只允许 sidecar 登记的固定文件、底座和强度。动态 LoRA 选择尚未开放，不能
  接受任意服务器路径或浏览器提交的模型文件名。
