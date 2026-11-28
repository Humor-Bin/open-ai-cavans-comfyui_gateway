# 影策 ComfyUI Gateway

该插件把影策的视频任务直接映射到独立 ComfyUI Gateway 的原生 API。它是平台与生成底座之间的薄协议层，不包含工作流文件、模型权重、LoRA 或 ComfyUI 节点逻辑。

## 接口

| 操作 | Gateway 接口 |
| --- | --- |
| 创建 | `POST /v1/tasks` |
| 查询 | `GET /v1/tasks/{taskId}` |
| 取消 | `DELETE /v1/tasks/{taskId}` |
| 鉴权 | `Authorization: Bearer <token>` |
| 结果 | Gateway `/view` 临时签名 URL |

## 数据合同

- 模型键原样作为 `workflowId`。
- 图片、视频和音频分别发送到 `images`、`videos`、`audios`，不把参考视频伪装成图片。
- 保留 `role`、`order`、`mimeType` 和 Data URL/远程 URL。
- 发送 `operation`、`duration`、`aspectRatio`、`resolution`、`fps`。
- Gateway 返回的排队位置、阶段、错误和输出直接映射到影策任务。
- `h3-r2v-audio-cinematic-upscaled` 最多接收 9 张参考图和 1 段参考音频；
  电影感 LoRA、采样区间与 latent 2x 由 Gateway 工作流固定，客户端不能覆盖。

## 维护边界

新增工作流时只更新 Gateway workflow JSON、sidecar 与影策渠道模型能力。只有 Gateway 原生任务协议变化时才升级此插件。
