# 本地歌曲生成渠道接入设计

## 目标

在现有本地 ComfyUI Gateway 渠道 `CHANNEL_000001` 中接入 ACE-Step 1.5 Turbo
和 MiniMax Music 3，支持歌词、风格、时长、语言、BPM、调性、文本音色描述，
并让 ACE-Step 额外支持一段参考音频作为歌声音色。

## 模型边界

- `ace-step-1.5-turbo`：ACE-Step 1.5 Turbo，标签和文本音色描述，默认开启
  audio codes，不支持参考音频。
- `ace-step-1.5-turbo-voice-ref`：与上面同一组权重，关闭 audio codes，必须输入
  一段参考音频；参考音频经 ACE VAE 编码后连接 `ReferenceTimbreAudio`。
- `minimax-music3`：MiniMax Music 3，支持 caption/lyrics/seed/最大时长；
  不支持参考音频音色，界面和能力配置必须明确这一点。

## 协议

新增插件 `local-comfyui-music` 和 Provider `local-comfyui-music`，能力为 `audio`。
创建 `POST /v1/audio/music/tasks`，查询
`GET /v1/audio/music/tasks/{taskId}`，结果复用 Gateway 的签名 URL。

请求字段：

```json
{
  "model": "ace-step-1.5-turbo",
  "lyrics": "[Verse]\n...",
  "tags": "Mandarin pop, warm female alto, intimate",
  "voiceDescription": "低音区温暖、略带沙哑的年轻女声",
  "durationSeconds": 60,
  "language": "zh",
  "bpm": 96,
  "keyScale": "D major",
  "referenceAudio": "https://.../voice.wav"
}
```

`referenceAudio` 仅允许 ACE voice-ref。Gateway 不允许 MiniMax Music 3 或文本版
ACE 静默忽略参考音频。

## 平台映射

- 歌词来自音频节点的 prompt。
- 风格与文本音色说明来自音频设置里的 `audioInstructions`。
- 参考音频来自画布已连接的音频节点。
- 时长、BPM、调性由插件 `providerOptions.local-comfyui-music` 提供，默认 60 秒。
- 现有 TTS 的 `async-audio` 协议保持不变。

## 错误与安全

- 模型与参考音频能力不匹配时在 Gateway 和插件准入层拒绝。
- 参考音频最多 1 段、30MB、60 秒，必须由后端下载或上传，不把 URL 交给浏览器。
- 所有结果仍通过现有 Gateway 签名 URL、后端下载、媒体类型和大小校验保存。
- 生成、取消、进度和任务恢复继续使用现有任务机制。

## 测试与验收

- Gateway 单元测试覆盖三种模型的字段绑定、参考音频分支和错误拒绝。
- 插件契约测试覆盖创建、轮询、音频结果和可选参考音频。
- 平台专项测试覆盖音频任务路由、歌词/指令和参考音频入参。
- 真实 E2E：ACE 文本音色 30 秒、ACE 参考音频 30 秒、MiniMax Music 3 30 秒；
  三者均需输出可识别 MP3/FLAC，并在渠道目录中可见。

