# 工作流目录

该目录用于放置 Gateway 可执行的 ComfyUI API Graph 及配置 sidecar。

命名规则：

```text
<workflow-id>.json
<workflow-id>.config.json
```

主文件必须是 API Graph，不能放入 ComfyUI UI 工作流。配置文件至少声明：

```json
{
  "id": "example-t2i",
  "title": "示例文生图",
  "capability": "image",
  "operations": ["text_to_image"],
  "pool": "image",
  "fields": [
    {
      "id": "prompt",
      "source": "prompt",
      "node": "1",
      "input": "text",
      "name": "提示词",
      "type": "textarea",
      "required": true
    }
  ]
}
```

`operations` 可省略；声明后 Gateway 会拒绝不匹配的 Native API 操作。

当前正式工作流：

| ID | 能力 | 操作 | 实测 |
| --- | --- | --- | --- |
| `qwen-image-2512-t2i` | 图片 | `text_to_image` | 是 |
| `qwen-image-edit-2511` | 图片 | `image_to_image` | 是 |
| `qwen-image-edit-2511-multi` | 图片 | `image_to_image` | 是 |
| `h3-t2v` | 视频 | `text_to_video` | 是 |
| `h3-i2v` | 视频 | `image_to_video` | 是 |
| `h3-r2v` | 视频 | `reference_to_video` | 是 |
| `h3-i2v-first-last` | 视频 | `image_to_video` | 合同测试 |
| `h3-r2v-audio` | 视频 | `reference_to_video` | 合同测试 |
| `h3-r2v-multimodal` | 视频 | `reference_to_video` | 是 |
| `sdxl-base-t2i` | 图片 | `text_to_image` | 是 |
| `flux1-schnell-t2i` | 图片 | `text_to_image` | 是 |
| `wan21-t2v` | 视频 | `text_to_video` | 是 |
| `wan21-i2v` | 视频 | `image_to_video` | 是 |

所有 `LoadImage` 默认作者素材已清空。API Graph 必须由 Gateway 在提交前绑定真实素材；未实测的 eggs 工作流不放入正式目录。

`h3-r2v-multimodal` 已使用图片、视频和音频三参考完成真实生成，输出 480×864、24 fps、5.167 秒、H.264+AAC。`h3-r2v` 系列已支持最多 9 张参考图，可选图片节点会按实际输入裁剪。`h3-r2v-audio` 已用 4 张参考图、无独立音频样本完成平台真实生成，输出 480×864、24 fps、10.125 秒、H.264+AAC；有声音样本时仍可绑定参考音色。

