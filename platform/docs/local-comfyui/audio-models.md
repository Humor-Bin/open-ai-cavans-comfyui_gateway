# 音频模型与音色能力

本文记录 eggs AI Canvas 音频能力的可迁移实现。目标是保留 Qwen3-TTS 的音色设计和 IndexTTS2 的克隆、情绪、语速控制，同时只安装 Linux 可用的上游节点包，不复制 eggs 的 Windows 运行时、`.pyd` 或 `TE_MAN`。

## 能力映射

| eggs 能力 | 上游节点包 | 当前状态 |
| --- | --- | --- |
| Qwen3-TTS 音色生成 | `flybirdxx/ComfyUI-Qwen-TTS@1.0.7`，Apache-2.0 | ComfyUI Manager 已发现，等待安装 |
| IndexTTS2 声音克隆、情绪、语速 | `yolain/ComfyUI-Easy-IndexTTS2@1.0.1` | ComfyUI Manager 已发现，等待安装与许可确认 |
| H3 参考音色直接生成带音轨视频 | ComfyUI 核心 `MiniMaxH3ReferenceToVideo` + `LoadAudio` | 已真实生成 |
| H3 参考视频及视频原音轨 | `LoadVideo` + `GetVideoComponents` | 已真实生成 |

## Qwen3-TTS

ComfyUI Manager 中的完整名称：

```text
Qwen3-TTS - Voice Synthesis & Cloning
```

固定来源：

```text
https://github.com/flybirdxx/ComfyUI-Qwen-TTS
```

许可证：

```text
Apache-2.0
```

已确认的运行依赖：

```text
torch
torchaudio
transformers
librosa
soundfile
accelerate
numpy
einops
tiktoken
sentencepiece
```

安装后先从 `/object_info` 读取实际节点类和输入，再根据 VoiceDesign 节点创建正式工作流：

```text
文本
+ 音色设计指令
+ 语言
+ 模型规格
+ 温度 / top_p / top_k / 重复惩罚
→ SaveAudio
```

模型优先从 ModelScope 下载。不要假设 eggs 的 `FB_Qwen3TTSVoiceDesign` 输入 schema 与新版本上游完全一致，必须以安装后的 `/object_info` 为准。

源码审计已确认节点类仍为 `FB_Qwen3TTSVoiceDesign`，主要输入包括：

```text
text
instruct
language
model_choice
device
precision
attention
seed
max_new_tokens
top_p / top_k / temperature / repetition_penalty
unload_model_after_generate
```

VoiceDesign 只支持 1.7B。模型仓库：

```text
Qwen/Qwen3-TTS-Tokenizer-12Hz
Qwen/Qwen3-TTS-12Hz-1.7B-VoiceDesign
```

当前审核提交：

```text
f8f029fab458f7ef09142edd23a6c678856b4850
```

## IndexTTS2

ComfyUI Manager 中的完整名称：

```text
ComfyUI-Easy-IndexTTS2
```

固定来源：

```text
https://github.com/yolain/ComfyUI-Easy-IndexTTS2
```

正式启用前必须核对 IndexTTS2 权重和节点仓库的模型使用许可，特别是模型分发、商用和再托管边界。

源码审计已确认当前工作流的 8 类节点仍存在，包括：

```text
easy downloadIndexTTSAndLoadModel
easy indexTTSGenerate
easy indexTTSGenerateSimple
easy indexTTSEmotionVector
easy indexTTSEmotionAudio
easy indexTTSEmotionMerge
easy indexTTSAudioMerge
```

当前审核提交：

```text
e82998572e0604be9c64f9b91f38dd611f79e4b5
```

`config.yaml` 的 ModelScope 来源：

```text
IndexTeam/IndexTTS-2
amphion/MaskGCT
iic/speech_campplus_sv_zh-cn_16k-common
facebook/w2v-bert-2.0
nv-community/bigvgan_v2_22khz_80band_256x
```

模型默认目录：

```text
ComfyUI/models/IndexTTS-2
```

首版只建立一条清晰工作流：

```text
参考音频
+ 待朗读文本
+ 情绪
+ 语速
→ easy indexTTSGenerate
→ SaveAudioMP3
```

eggs 的心情绪向量、情绪音频、双音色合并和多轨输出只作为能力参考。首版不复制其包含多个空参考音频槽和四个并行输出的 Bridge 图，避免一次性引入不可控参数。

## Gateway 参数合同

音频 Native API 复用 `/v1/tasks`，并增加以下语义字段：

```json
{
  "workflowId": "indextts2-voice-clone",
  "capability": "audio",
  "operation": "voice_clone",
  "prompt": "待朗读台词",
  "instructions": "低沉、克制、贴近耳边",
  "language": "Chinese",
  "speed": 0.92,
  "emotion": "Sad",
  "audios": [
    {
      "url": "https://example.invalid/reference.wav",
      "role": "reference_audio",
      "order": 0
    }
  ]
}
```

工作流 sidecar 使用 `instructions`、`language`、`speed`、`emotion` 四种字段来源，把值写入节点实际输入。`speed` 字段必须声明 `"type": "number"`。

影策音频协议从现有音频配置读取 `audioInstructions`、`audioLanguage` 和 `audioSpeed`，模型专属 `emotion` 可通过 `providerOptions["local-comfyui-audio"]` 传递。

## 安装与验收

### 1. 安装节点包

通过 ComfyUI Manager 安装上述两个固定版本，或由服务器管理员在 `custom_nodes` 中从固定提交安装。安装属于远程软件变更，必须保留安装来源和版本。

当前优云实例的 Manager 前端能读取社区目录，但安装按钮返回 `failed`，且 `manager/queue/*`、`customnode/*` 后端路由返回 404。该状态表示新 Manager 前端存在但实际 Manager 后端未加载，不能继续依赖 UI 安装。需要 SSH 后在 ComfyUI Python 环境中安装固定提交。

### SSH 不可用时的替代入口

ComfyUI 的普通 HTTP API 不能安装可执行的自定义节点，也不能为运行中的 Python 环境安装依赖。仅通过 `/api/userdata` 上传工作流、通过 `/prompt` 提交图，或从浏览器下载模型文件，都不会把代码放进 `custom_nodes`。

可按以下顺序选择替代入口：

1. 使用优云控制台提供的 Web Terminal / JupyterLab 终端。它与 SSH 使用同一实例文件系统，可以执行下方安装命令，但不依赖本机 SSH 公钥。
2. 使用实例“启动脚本 / 自定义启动命令”在开机阶段安装固定提交；安装后仍需重启 ComfyUI 并检查 `/object_info`。
3. 如果控制台没有终端或启动脚本能力，先重建为带终端入口的自定义镜像，再部署节点和模型。
4. 如果暂时不能改动 ComfyUI，可把 Qwen3-TTS 或 IndexTTS2 部署成独立的 OpenAI-compatible 音频服务，在影策中新增音频渠道；这不是 ComfyUI 原生节点，但能先完成配音能力。

控制台终端中的安装模板：

```bash
COMFY_ROOT=/root/ComfyUI bash docs/local-comfyui/scripts/install-audio-nodes.sh
```

脚本自动从运行中的 `main.py` 进程解析实际 ComfyUI Python，也可以用 `COMFY_PYTHON` 显式指定。它只对不存在的目标目录执行 clone，对已存在的非 Git 目录直接停止，不覆盖未知节点。安装完成后必须重启 ComfyUI，确认两个节点出现在 `/object_info`，再创建正式音频工作流。

### 2. 安装 Python 依赖

进入各节点包目录，使用 ComfyUI 自己的 Python 环境安装 `requirements.txt`。不能混用 eggs 内嵌 Python、系统 Python 和优云 ComfyUI Python。

### 3. 下载模型

先查看节点的加载器枚举和包内 README，再使用 ModelScope 下载。下载完成后重启 ComfyUI，并确认模型出现在对应节点的下拉选项中。

### 4. 检查节点

```bash
curl -fsS --cookie "$COMFY_COOKIE_FILE" \
  "$COMFY_BASE/object_info" > /tmp/object_info.json

jq -r 'keys[] | select(test("qwen.*tts|indextts"; "i"))' /tmp/object_info.json
```

节点存在但模型未出现在加载器枚举中时，工作流仍不可执行。

### 5. 真实音频验收

最低验收：

- Qwen3-TTS 用同一文本、不同音色指令生成两段可区分的音频。
- IndexTTS2 用一段参考音频生成中文语音。
- 修改 `speed` 和 `emotion` 后，输出长度或听感明确变化。
- 输出不是静音，文件可被 `ffprobe` 识别，MIME 和时长进入 Gateway 结果。
- 通过影策音频节点进入历史、资源和任务结算。

## 与 H3 的边界

- 独立 TTS 用于旁白、对白草稿和角色声音资产。
- H3 的 `ref_audios` 用声音样本影响带音轨视频，不等于独立 TTS 接口。
- H3 参考视频时，如果视频自身有音轨，同时连接 `ref_video_audios.ref_video_audio_0`；若要额外指定音色，再连接独立 `ref_audios`。
- 不在首版默认追加“静音视频 + 后期 TTS + FFmpeg 混音”链路；需要 H3 原生音画同步时，直接走多模态参考工作流。

## 部署路线选择

当前没有参考音色素材，因此只能验收节点、工作流绑定和原生 H3 音轨，不能声称声音克隆已经通过。后续有两种部署方式：

| 路线 | 适用场景 | 优点 | 代价与边界 |
| --- | --- | --- | --- |
| 自定义 CUDA 镜像，与 ComfyUI 同镜像部署 | 希望完整复用 `local-comfyui-audio`、参考音频、情绪和视频内音色 | 一套 GPU 环境、模型卷和 Gateway；可继续扩展到 H3 参考音频视频 | 镜像重建后必须安装固定节点与模型；需要保存模型、workflow 和版本清单 |
| 独立 TTS 服务 | 先做旁白、对白草稿或高频音频 API | 可独立扩缩容，影策已有 OpenAI-compatible `/v1/audio/speech` 音频渠道 | 参考音频克隆字段不一定兼容 OpenAI 协议；克隆仍需定制服务或本地 ComfyUI 音频协议 |

推荐顺序：

1. 先用 `h3-r2v-audio` 和 `h3-r2v-multimodal` 完成“角色参考图 + 声音样本 → 带音轨视频”的真实验收。
2. 若需要稳定的批量旁白与配音，再新增独立 TTS 服务。
3. 若要同时保留声音设计、克隆和视频内参考音频，制作自定义 CUDA 镜像，并把 ComfyUI 节点、模型和工作流作为固定版本资产维护。

自定义镜像至少固定以下内容：

- ComfyUI 基础镜像 digest 或版本。
- `ComfyUI-Qwen-TTS` 与 `ComfyUI-Easy-IndexTTS2` 的 Git commit。
- 每个 TTS 权重的来源、许可证、目录和 SHA-256。
- `/object_info` 输出快照和最小工作流 sidecar。
- 模型卷、输出卷、Gateway workflow 卷和 ComfyUI Cookie 的挂载边界。
