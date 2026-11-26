# {{NAME}}

## 接口

{{OPERATIONS}}

该协议通过影策 ComfyUI Gateway 执行 API Graph。创建成功后保存 ComfyUI `prompt_id`，由任务调度按分离式回查复查 `/v1/tasks/{taskID}`。Gateway 重启后仍可按该 ID 查询 ComfyUI history 和 queue。

## 模型

当前正式工作流：

- `h3-t2v`：纯文本生成带原生音轨的视频。
- `h3-i2v`：单张 `first_frame` 驱动。
- `h3-r2v`：2–9 张 `reference_image`，顺序对应 `<Picture 1>` 起的参考图编号。
- `h3-i2v-first-last`：首帧和尾帧联合约束。
- `h3-r2v-audio`：1–9 张参考图，独立参考音色可选。
- `h3-r2v-multimodal`：1–9 张参考图、1 个参考视频，独立参考音频可选。

## 参数

{{PARAMETERS}}

比例支持 `1:1`、`2:3`、`3:2`、`3:4`、`4:3`、`9:16`、`16:9` 和 `21:9`。H3 固定 24 fps，当前画质为 480p（`ResolutionSelector.megapixels=0.4`），并包含 AAC 音轨；Wan 2.1 固定 16 fps 且无音轨。时长由视频能力配置限制在 5–15 秒。

请求包含参考视频或参考音频时，本地协议统一使用 `reference_to_video`，避免旧的 `image_to_video` operation 误配到只声明参考模式的 H3 工作流。

## 官方

推荐模型来自 ComfyUI 官方 MiniMax H3 模板：FL2VA 负责 T2V/I2V，REF2VA 负责 R2V 和视频/音频多参考，配套官方视频/音频 VAE 和 Turbo LoRA。不要复用 eggs 的私有 Hybrid Uncensored 模型名。

## 宿主运行时合同

{{CONTRACT}}

视频提交后释放 worker，并按分离式轮询间隔恢复。取消只删除当前 Gateway 记录的排队任务，或对当前 `prompt_id` 发起定向 interrupt；不会全局清空其他人的 ComfyUI 队列。
