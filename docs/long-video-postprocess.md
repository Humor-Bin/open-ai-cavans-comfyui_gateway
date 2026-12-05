# MV 长视频分块后处理

三个独立候选模型用于处理已经生成的 1–40 秒视频。它们不参与普通生成模型选择，
只接收一个源视频，并把原视频音轨重新封装到结果中。

| 模型 | 工作流 | 处理 |
| --- | --- | --- |
| `mv-video-interpolate-2x-long` | `mv-video-interpolate-2x-long` | FILM 2x 补帧 |
| `mv-video-upscale-2x-long` | `mv-video-upscale-2x-long` | OmniSR 纹理超分到 2x |
| `mv-video-enhance-2x-long` | `mv-video-enhance-2x-long` | FILM 补帧 + OmniSR 超分 |

## 运行方式

ComfyUI 自定义节点：

```text
ComfyUI-MV-Long-Postprocess
node: MVLongVideoPostprocess
source: open-ai-cavans-nodes/plugin-packages/mv-long-video-postprocess
```

工作流链路：

```text
LoadVideo
-> MVLongVideoPostprocess
-> SaveVideo
```

节点按 120 个源帧分块。24fps 时约每 5 秒一块：

- 补帧模式保留 2 帧重叠。
- 后续块丢弃前 3 帧插值结果，避免重复帧并补齐块间半帧。
- 先补帧再超分，避免 FILM 在高分辨率帧上重复运算。
- OmniSR 原生输出 x4，再缩放到相对源视频的 x2 目标尺寸。
- 处理后的视频以 H.264 编码，最后通过 ffmpeg 把源视频完整音轨封装回来。

## 渠道合同

- 源视频：恰好 1 段
- 时长：1–40 秒
- 单文件上限：512MB
- 输出帧率：
  - 补帧模型：源帧率 x2
  - 超分模型：保持源帧率
- 输出尺寸：
  - 超分模型：源尺寸 x2
  - 补帧模型：保持源尺寸
- 音频：沿用源视频音轨

## 手工验收

1. 生成或准备一段 29 秒视频。
2. 依次测试补帧、超分、补帧+超分三个模型。
3. 确认输出时长不缩短、音画同步、块边界无重复帧或跳帧。
4. 重点检查 5 秒、10 秒、15 秒、20 秒、25 秒附近的接缝。
5. 检查输出文件大小、耗时和显存/内存峰值。

GPU 推理本身不执行自动验证；当前交付只完成节点安装、工作流预检、合同测试和模型渠道登记。
