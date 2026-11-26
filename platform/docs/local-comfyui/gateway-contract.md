# ComfyUI Gateway 接口合同

## 目标

Gateway 第一版同时兼容两套调用面：

- RunningHub-compatible：优先接影策现有工作流 Provider。
- Native：供后续 `local-comfyui` Provider 和自动短剧使用。

## ComfyUI 访问保护

如果 ComfyUI 启用了网页访问密码，Gateway 通过 `YINGCE_COMFY_COOKIE_FILE` 读取 Netscape cookie 文件。Cookie 只在内存中使用，并由同一 HTTP 客户端用于 API 和 `/view` 代理。

Gateway 会为 ComfyUI 请求设置与 `YINGCE_COMFY_URL` 同源的 `Origin` 和 `Referer`，以兼容检查来源的部署。

## RunningHub-compatible API

### 健康检查

```http
GET /health
```

响应：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "comfyBaseUrl": "http://127.0.0.1:8188",
    "workflowDirs": ["/opt/yingce/comfyui/workflows"]
  }
}
```

### 工作流列表

```http
GET /
```

响应必须包含：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "service": "YingceComfyBridge",
    "comfyBaseUrl": "http://127.0.0.1:8188",
    "workflowDirs": ["/opt/yingce/comfyui/workflows"],
    "workflows": [
      {
        "workflowId": "qwen-image-2512-t2i",
        "file": "qwen-image-2512-t2i.json",
        "title": "Qwen Image 2512 文生图",
        "size": 1234,
        "capability": "image",
        "format": "api"
      }
    ]
  }
}
```

### 获取 API Graph

```http
POST /api/openapi/getJsonApiFormat
Content-Type: application/json

{
  "apiKey": "local",
  "workflowId": "qwen-image-2512-t2i"
}
```

响应：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "workflowId": "qwen-image-2512-t2i",
    "prompt": {
      "1": {
        "class_type": "UNETLoader",
        "inputs": {}
      }
    },
    "bridge": {
      "format": "api",
      "path": "/opt/yingce/comfyui/workflows/qwen-image-2512-t2i.json"
    }
  }
}
```

### 上传素材

```http
POST /task/openapi/upload
Content-Type: multipart/form-data
```

multipart 字段：

```text
apiKey: local
fileType: input
file: 二进制文件
```

Gateway 将文件上传到 ComfyUI `/upload/image`，响应：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "fileName": "yingce/input-123.png"
  }
}
```

### 创建任务

```http
POST /task/openapi/create
Content-Type: application/json

{
  "apiKey": "local",
  "workflowId": "qwen-image-2512-t2i",
  "nodeInfoList": [
    {
      "nodeId": "12",
      "fieldName": "text",
      "fieldValue": "电影感人物设定"
    }
  ],
  "clientId": "yingce"
}
```

响应：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "taskId": "comfy-prompt-id"
  }
}
```

### 查询任务

```http
POST /task/openapi/outputs
Content-Type: application/json

{
  "apiKey": "local",
  "taskId": "comfy-prompt-id"
}
```

完成响应：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "status": "succeeded",
    "results": [
      {
        "url": "http://gateway/view?filename=...",
        "mimeType": "image/png"
      }
    ]
  }
}
```

运行中返回 RunningHub 兼容业务码：

```text
804  队列中或运行中
813  排队前有任务
805  失败
```

## Native API

### 创建

```http
POST /v1/tasks
Content-Type: application/json

{
  "workflowId": "minimax-h3-r2v",
  "capability": "video",
  "operation": "reference_to_video",
  "prompt": "固定镜头，人物缓慢转头",
  "images": [
    {
      "id": "cast-1",
      "url": "https://canvas.example/resources/1",
      "role": "reference_image",
      "order": 0
    }
  ],
  "audios": [],
  "instructions": "低沉、克制、贴近耳边",
  "language": "Chinese",
  "speed": 0.92,
  "emotion": "Sad",
  "duration": 5,
  "aspectRatio": "9:16",
  "resolution": "480p",
  "fps": 24,
  "seed": 12345
}
```

Native JSON 请求体上限为 256 MiB，用来承载影策传入的视频和音频 Data URL。参考视频模型能力上限为 200 MiB；超过上限应在影策模型能力阶段拒绝，不能截断 JSON 后提交。

H3/Wan 工作流的 `resolution` 字段映射到 `ResolutionSelector.megapixels`；当前 `480p` 固定换算为 `0.4`。`fps` 只接受模型能力声明的值，H3 为 24，Wan 2.1 为 16。

响应：

```json
{
  "taskId": "comfy-prompt-id",
  "status": "queued",
  "stage": "已提交 ComfyUI",
  "queueAhead": 0,
  "position": 1
}
```

### 队列与任务列表

```http
GET /v1/queue
GET /v1/tasks
```

`/v1/queue` 读取 ComfyUI 当前 `/queue`，并把队列项转换为统一任务对象：

```json
{
  "running": [],
  "pending": [
    {
      "taskId": "comfy-prompt-id",
      "workflowId": "h3-i2v",
      "status": "queued",
      "stage": "排队中 · 前面 2 项",
      "queueAhead": 2,
      "position": 3,
      "createdAt": "2026-11-24T03:00:00Z",
      "updatedAt": "2026-11-24T03:00:01Z",
      "outputs": []
    }
  ]
}
```

`GET /v1/tasks` 返回 Gateway 当前实例已知的完整任务列表，并在读取前同步 ComfyUI 队列。Gateway 重启后，ComfyUI 队列中仍存在的 prompt 会以 `workflowId=external` 恢复为可见任务。

### 查询

```http
GET /v1/tasks/{taskId}
```

响应：

```json
{
  "taskId": "comfy-prompt-id",
  "status": "succeeded",
  "stage": "结果已就绪",
  "queueAhead": 0,
  "position": 0,
  "outputs": [
    {
      "kind": "video",
      "url": "http://gateway/view?filename=...",
      "mimeType": "video/mp4"
    }
  ]
}
```

### 取消

```http
DELETE /v1/tasks/{taskId}
```

只允许取消 Gateway 记录为当前实例提交的 prompt。不能调用 ComfyUI 全局 interrupt 清空他人的任务。

## 模型与预检目录

### OpenAI 兼容模型目录

```http
GET /models
GET /v1/models
```

每条记录同时包含影策模型目录需要的 UI 和能力字段：

```json
{
  "id": "h3-r2v-multimodal",
  "object": "model",
  "model_type": "video",
  "display_name": "MiniMax H3 图片视频音色多模态参考",
  "protocol": "local-comfyui-video",
  "supported_endpoint_types": ["local-comfyui-video"],
  "operations": ["reference_to_video"],
  "supports_images": true,
  "min_images": 1,
  "max_images": 9,
  "supports_videos": true,
  "min_videos": 1,
  "max_videos": 1,
  "supports_audios": true,
  "min_audios": 0,
  "max_audios": 1,
  "default_parameters": {
    "aspect_ratio": "9:16",
    "duration_seconds": "5",
    "resolution": "480p",
    "fps": "24"
  },
  "options": {
    "aspect_ratio": [{"value": "9:16", "label": "9:16"}],
    "duration_seconds": [{"value": "5", "label": "5"}],
    "resolution": [{"value": "480p", "label": "480P"}],
    "fps": [{"value": "24", "label": "24"}]
  }
}
```

影策读取本地 Gateway 目录时只接受能力匹配的 `local-comfyui-*` 协议，不能由上游目录任意指定其他已安装协议。管理员再次读取模型时，会刷新本地工作流模型的执行能力合同；管理员自定义的展示名、价格、标签、启用状态和渠道展示名保持不变。

### 工作流预检

```http
GET /v1/catalog
```

该接口读取 ComfyUI `/object_info`，逐工作流返回：

- 声明的 operation、资源池和工作流摘要。
- 工作流所需节点类与缺失节点。
- `UNETLoader`、`CLIPLoader`、`VAELoader`、LoRA 等节点使用的模型文件与缺失文件。
- sidecar 中的全部参数映射。
- `compatible` 最终结果。

模型文件缺失、节点缺失或 `/object_info` 不可达时，`compatible=false`。该结果用于部署验收和模型选择排障，不会替代实际提交时的参数、媒体角色和 operation 校验。

## 任务事件流

```http
GET /v1/events
Accept: text/event-stream
```

Gateway 每 2 秒同步一次 ComfyUI 队列和活动任务，然后发送 `snapshot` 事件：

```text
id: 1763953200000
event: snapshot
data: {"generatedAt":"2026-11-24T03:00:00Z","tasks":[...]}
```

连接断开后客户端重新连接并读取最新快照。`GET /v1/events?once=1` 只返回一份快照并结束，供部署检查和自动化测试使用。

## 工作流配置

```json
{
  "title": "Qwen Image 2512 文生图",
  "capability": "image",
  "operations": ["text_to_image"],
  "fields": [
    {
      "id": "prompt",
      "source": "prompt",
      "node": "12",
      "input": "text",
      "name": "生成提示词",
      "type": "textarea",
      "required": true
    },
    {
      "id": "seed",
      "source": "seed",
      "node": "8",
      "input": "seed",
      "name": "种子",
      "type": "number",
      "min": 0,
      "max": 9007199254740991,
      "step": 1,
      "random_enabled": true
    }
  ]
}
```

`operations` 是可选的稳定枚举。声明后，Native API 必须使用其中之一；未声明时保持兼容，不限制 operation。

支持的来源：

```text
prompt
image
video
audio
mask
seed
width
height
aspect_ratio
resolution
duration
fps
count
instructions
language
speed
emotion
constant
```

`instructions`、`language` 和 `emotion` 绑定字符串；`speed` 必须声明字段 `type: number`。这些字段供 Qwen3-TTS 与 IndexTTS2 工作流复用。

历史输出只收集 `type` 为空或 `type=output` 的媒体。`type=input`、`type=temp` 等预览文件不能作为任务结果返回。

## 错误语义

- Native API 使用 HTTP 状态码：`400` 请求/工作流字段/媒体角色/operation 无效，`404` 工作流或任务不存在，`409` 无法确认任务所有者，`502` ComfyUI 不可达或响应无效，`503` Gateway 暂不可用。
- RunningHub-compatible API 保持 `HTTP 200 + code`：`0` 成功，`804` 运行中，`805` 失败，`813` 排队中。

错误响应必须保留机器可读 `reason`，不能只返回自然语言。

任务恢复规则：

- Gateway 收到未知 `taskId` 时先查 ComfyUI history，再查 queue。
- 找到的任务可以查询和下载，但标记为恢复任务，`WorkflowID` 为 `recovered`。
- 恢复任务无法证明由当前 Gateway 提交，因此 Native DELETE 返回 `409`。

