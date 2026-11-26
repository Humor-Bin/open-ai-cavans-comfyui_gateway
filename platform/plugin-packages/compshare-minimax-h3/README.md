# Compshare MiniMax H3

优云智算（Compshare）MiniMax H3 模块的独立协议插件，包含视频、图片和 IndexTTS 语音三个 Provider。

## 配置

| 配置 | 值 |
| --- | --- |
| Base URL | `https://cp.compshare.cn` |
| 鉴权 | `Authorization: Bearer <API_KEY>` |
| API Key | 视频工作台创建的 `sk-ml-` 模型 API Key |
| 视频模型 | `MiniMax-H3`、`minimax-h3-lite` |
| 图片模型 | `MiniMax-H3-Image` |
| 语音模型 | `indextts2.5`、`indextts2` |

该模块 API Key 与其他优云智算控制台密钥不通用。完整字段和当前宿主边界见 [docs/interface.md](docs/interface.md)。

## 当前可执行范围

- 视频：文生视频、首尾帧、参考图片、参考视频、参考音频、4-30 秒、480P/768P/1080P/2K/4K、查询和取消。
- 图片：MiniMax-H3-Image 文生图、1K/2K/4K、提示词优化开关、查询和取消。
- 语音：IndexTTS 2.5 / IndexTTS2 文本朗读，使用预设或已有自定义 `voice_id`，查询和取消。

## 当前宿主缺口

当前声明式宿主只支持单次素材上传，而 Compshare 图片参考图和语音参考音频需要：

```text
获取上传地址 → PUT 上传原始文件 → 登记素材 → 使用 asset_id 创建任务
```

因此本版本会明确拒绝图片参考图、语音参考音频和 `voice.source=asset`，不会静默丢弃素材后继续生成。

插件独立维护在 `plugin-packages/compshare-minimax-h3/`，构建产物为 `plugin-packages/compshare-minimax-h3.yingce-plugin`。真实付费调用需要接入者在测试渠道中完成。
