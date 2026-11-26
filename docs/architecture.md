# 整体架构

## 组件职责

| 组件 | 职责 |
| --- | --- |
| 影策 Web | 项目、画布、创作、短剧、任务和资源交互 |
| 影策 Backend | 鉴权、渠道模型、任务准入、计费、资源持久化和短剧编排 |
| 独立插件 | 把影策统一媒体请求映射为 Gateway Native API |
| ComfyUI Gateway | 工作流注册、节点/模型预检、参数绑定、媒体上传、队列和结果 |
| ComfyUI | 执行 API Graph |
| 本地模型仓库 | 扩散模型、文本编码器、VAE、LoRA、H3/Wan/TTS 权重 |

## 核心数据流

```text
用户提交提示词/素材
  -> 影策任务准入和能力校验
  -> 插件 POST /v1/tasks
  -> Gateway 选择 workflow，上传媒体并绑定字段
  -> ComfyUI 排队与执行
  -> Gateway 查询 history/queue
  -> 返回阶段、排队位置和签名结果 URL
  -> 影策下载结果并写入本地资源
  -> 后续画布、短剧尾帧和成片流程读取影策资源
```

## 事实源

1. Gateway `workflow.json + .config.json` 是节点和输入字段事实源。
2. 影策 `channel_models.capability_config_json` 是面向业务的任务准入合同。
3. 两者必须同时满足 operation、引用数量、媒体类型、画幅和清晰度。
4. 模型展示名、价格、启停状态和用户组由影策维护。
5. Gateway 不读取影策数据库，影策也不读取 ComfyUI 节点图。

## 参考媒体

- 图片：`referenceImages -> images`。
- 视频：`referenceVideos -> videos`。
- 音频：`referenceAudios -> audios`。
- 角色和顺序通过 `role`、`order` 保留。
- 首帧、尾帧、普通参考图不能靠数组位置猜测。

## 资源与缓存

- Gateway 的 `/view` 是短期签名地址。
- 影策任务成功后立即下载并保存为 `resource:<id>`。
- 画布和短剧后续使用影策资源，不重复从 Gateway 拉取。
- Gateway 或 ComfyUI 重启不应影响已持久化资源。

## 独立性

Gateway 和插件不进入影策 Go module 依赖；影策可以跟随官方仓库升级，Gateway 和 workflow 通过独立发布包升级。
