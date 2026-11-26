# {{NAME}}

## 接口

{{OPERATIONS}}

该协议通过影策 ComfyUI Gateway 的 Native API 执行音频工作流；音频结果通过 `/view` 下载，并进入影策资源存储。

## 模型

目标正式工作流：

- `qwen3-tts-voice-design`：文本、音色设计指令、语言和采样参数。
- `indextts2-voice-clone`：参考音频、文本、情绪和语速。

上游节点包已经定位为 `flybirdxx/ComfyUI-Qwen-TTS@1.0.7` 和 `yolain/ComfyUI-Easy-IndexTTS2@1.0.1`。节点安装和模型下载完成前，不在 Gateway 暴露占位音频模型。

## 参数

{{PARAMETERS}}

`audios` 可承载参考音频，role 必须明确为 `reference_audio`。文本朗读与声音克隆拆成不同工作流，不能依赖节点内部未声明默认音色。

附加字段：

- `instructions`：音色设计或表演指令。
- `language`：语言。
- `speed`：语速，正数浮点。
- `emotion`：情绪标签或工作流定义的情绪值。

## 官方

优先选择 ComfyUI 官方音频模型和模板。eggs 的 `FB_Qwen3TTSVoiceDesign` 与 Easy-IndexTTS2 工作流只作为行为参考；QwenTTS 上游为 Apache-2.0，IndexTTS2 模型使用边界需在部署前确认。

## 宿主运行时合同

{{CONTRACT}}

没有真实音频工作流时，协议可以被发现，但不会产生可用模型。禁止用占位工作流返回静音文件冒充成功；节点缺失、模型缺失和输出为空都必须明确失败。
