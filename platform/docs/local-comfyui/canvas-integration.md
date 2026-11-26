# 影策接入与字段映射

## 第一阶段：RunningHub-compatible

不修改影策核心调度，直接把现有 RunningHub 工作流设置指向 Gateway：

```text
Base URL:    http://<gateway-host>:8799
API Key:     local
Upload Key:  local
Workflow ID: qwen-image-2512-t2i / qwen-image-edit-2511 / h3-t2v ...
```

Gateway 当前不校验这两个占位 Key，但影策设置页要求非空。真实第三方密钥不得进入本地 Gateway 配置。

注意事项：

- 同一台机器可使用 `127.0.0.1`；Docker 或局域网部署必须使用后端能够访问的 Gateway 主机名。
- Gateway 代理 `/view`，后端收到相对地址后会按已配置的 Base URL 下载。
- 工作流字段可自动推断；提交前核对下表的节点 ID 和输入名。
- RunningHub-compatible 的 `nodeInfoList.fieldValue` 全部是字符串，Gateway 按节点原值转换为数字或布尔值。

## 第二阶段：影策内置本地协议

当前后端已经注册三个可在系统渠道中选择的协议：

```text
local-comfyui-image
local-comfyui-video
local-comfyui-audio
```

管理员把模型键配置为 Gateway 工作流 ID，即可在普通模型选择器中使用。执行路径直接调用 Native API，并复用影策任务、计费、资源保存、取消和分离式轮询。

完整操作见 [影策本地 ComfyUI 部署](deployment.md)。

## Native API

正式接入应使用 Native API，避免把所有参数压成字符串：

```text
POST   /v1/tasks
GET    /v1/tasks/{taskId}
DELETE /v1/tasks/{taskId}
```

`images`、`videos`、`audios` 都支持 `name`、`url` 或 `dataUrl`。`name` 表示已经上传到 ComfyUI；`url` 由 Gateway 下载后再上传；`dataUrl` 由 Gateway 解码上传。媒体角色和顺序必须显式传递。

参考视频优先使用跟随 Gateway 仓库维护的独立插件：

```text
源码：comfyui-gateway/integrations/yingce-comfyui-gateway
插件：yingce-comfyui-gateway 1.0.1
Provider：local-comfyui-video
```

插件发送 `id/url/dataUrl/role/order/mimeType`，但不发送平台原文件名 `name`，否则 Gateway 会把标题误认为已经上传的 ComfyUI 文件并跳过实际字节上传。

音频工作流还可传：

```json
{
  "instructions": "低沉、克制",
  "language": "Chinese",
  "speed": 0.92,
  "emotion": "Sad"
}
```

## 字段映射

### Qwen Image 2512 T2I

workflow：`qwen-image-2512-t2i`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 提示词 | `238:227` | `text` |
| 宽度 | `238:232` | `width` |
| 高度 | `238:232` | `height` |
| 数量 | `238:232` | `batch_size` |
| 种子 | `238:230` | `seed` |

### Qwen Image Edit 2511 单图

workflow：`qwen-image-edit-2511`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 编辑指令 | `170:151` | `prompt` |
| 源图 | `41` | `image` |
| 种子 | `170:169` | `seed` |

### Qwen Image Edit 2511 双图

workflow：`qwen-image-edit-2511-multi`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 编辑指令 | `170:151` | `prompt` |
| 图片 1 | `41` | `image` |
| 图片 2 | `83` | `image` |
| 种子 | `170:169` | `seed` |

两张图片都使用 role `reference_image`，通过 `order: 0` 和 `order: 1` 区分槽位。

### MiniMax H3 T2V

workflow：`h3-t2v`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 提示词 | `140:131` | `prompt` |
| 画面比例 | `115` | `aspect_ratio` |
| 目标画质 | `115` | `megapixels` |
| 时长 | `140:133` | `value` |
| 帧率 | `140:130` | `fps` |
| 种子 | `140:129` | `noise_seed` |

### MiniMax H3 I2V

workflow：`h3-i2v`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 提示词 | `105:104` | `prompt` |
| 首帧 | `114` | `image` |
| 画面比例 | `115` | `aspect_ratio` |
| 目标画质 | `115` | `megapixels` |
| 时长 | `105:111` | `value` |
| 帧率 | `105:91` | `fps` |
| 种子 | `105:15` | `noise_seed` |

首帧 role 必须为 `first_frame`。当前工作流不支持尾帧。

### MiniMax H3 R2V

workflow：`h3-r2v`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 提示词 | `138` | `value` |
| 参考图 1 | `137` | `image` |
| 参考图 2 | `139` | `image` |
| 画面比例 | `115` | `aspect_ratio` |
| 目标画质 | `115` | `megapixels` |
| 时长 | `132` | `value` |
| 帧率 | `130` | `fps` |
| 种子 | `129` | `noise_seed` |

两张图片都使用 role `reference_image`，`order: 0` 对应 `<Picture 1>`，`order: 1` 对应 `<Picture 2>`。

### MiniMax H3 首尾帧

workflow：`h3-i2v-first-last`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 首帧 | `114` | `image` |
| 尾帧 | `207` | `image` |
| 画面比例 | `115` | `aspect_ratio` |
| 目标画质 | `115` | `megapixels` |
| H3 首尾帧 | `105:104` | `first_frame` / `last_frame` |

首帧、尾帧的 role 必须分别为 `first_frame` 和 `last_frame`，不能与普通参考图混用。

### MiniMax H3 参考音色

workflow：`h3-r2v-audio`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 角色图 | `137` | `image` |
| 参考音色 | `152` | `audio` |
| H3 独立音频 | `136` | `ref_audios.ref_audio_0` |

图片 role 为 `reference_image`；音频 role 为 `reference_audio`，参考音频可选。未提供参考音频时保留 H3 原生音轨。

### MiniMax H3 多模态参考

workflow：`h3-r2v-multimodal`

| 语义 | 节点 | 输入 |
| --- | --- | --- |
| 角色图 | `137` | `image` |
| 参考视频 | `150` | `file` |
| 参考音色 | `152` | `audio` |
| 参考视频画面 | `136` | `ref_videos.ref_video_0` |
| 参考视频音轨 | `136` | `ref_video_audios.ref_video_audio_0` |
| 独立参考音频 | `136` | `ref_audios.ref_audio_0` |

影策模型能力必须配置：

```text
最少图片引用：1，最大图片引用：9
最少视频引用：1，最大视频引用：1
最少音频引用：0，最大音频引用：1
单个视频上限：200 MB
单个视频时长：15 秒
单个音频上限：15 MB
单个音频时长：15 秒
支持模式：全模态参考
```

仅设置协议而不设置这些上限时，创作台仍会提示“当前视频模型不支持参考视频”。

### 其他图片与视频模型

| 工作流 | capability | operation | 主要能力 |
| --- | --- | --- | --- |
| `sdxl-base-t2i` | image | `text_to_image` | SDXL 通用文生图 |
| `flux1-schnell-t2i` | image | `text_to_image` | 4 步快速文生图 |
| `wan21-t2v` | video | `text_to_video` | 16 fps 无音轨文生视频 |
| `wan21-i2v` | video | `image_to_video` | 首帧驱动的 16 fps 无音轨视频 |

本地能力会显式发送帧率：H3 为 24 fps，Wan 2.1 为 16 fps。任务准入只接受能力声明的帧率，不再依赖工作流节点里偶然相同的默认值。

画质当前统一为 `480p`，Gateway 将其绑定为 `ResolutionSelector.megapixels=0.4`。比例使用工作流实际枚举的 8 档；短剧只选择产品支持的 5 个画幅。

## 自动短剧参考图规则

Gateway 已保证单次请求内角色和槽位确定，但影策侧仍需要在提交前完成以下编译：

1. 角色、道具、场景分别按稳定排序扫描正文引用。
2. 只把本段实际发送的图片重新编号为 `<Picture 1>` 至 `<Picture N>`。
3. 首帧、尾帧和普通参考图使用不同 role，禁止混用。
4. `h3-r2v` 至少两张、最多九张参考图；不足两张时拒绝请求，不能重复填充同一资源。
5. 首尾帧使用 `h3-i2v-first-last`；普通图片参考使用 R2V 或多模态工作流。
6. 图片、视频、音频分别使用明确 role；最终正文按实际发送槽位使用 `<Picture N>`、`<Video N>`、`<Audio N>`。

## 当前边界

- Qwen T2I 的图片比例通过显式宽度和高度传入。
- H3/Wan 的图片比例已支持官方 `ResolutionSelector` 的 8 档枚举，画质通过 `megapixels` 绑定。
- H3 T2V/I2V/R2V 默认启用 Turbo LoRA，输出为 24 fps、带原生音轨的 MP4。
- H3 多模态参考和参考音色无音频路径已真实生成；首尾帧工作流已完成合同测试，仍需独立真实生成。
- Qwen3-TTS 与 IndexTTS2 节点已在 ComfyUI Manager 中定位，安装模型并通过真实音频生成后再注册正式模型。
