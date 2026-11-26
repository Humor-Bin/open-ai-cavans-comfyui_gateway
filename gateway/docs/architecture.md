# 开发架构

## 总览

```text
影策 Web / Agent / 短剧编排
              |
              v
         影策后端
              |
              | Bearer Token
              v
       ComfyUI Gateway
              |
              | 127.0.0.1:18188
              v
           ComfyUI
```

生产编排与生成执行通过 HTTP 合同解耦。Gateway 不保存影策业务数据，也不判断剧本、角色或分镜是否正确。

## 模块

| 模块 | 责任 |
| --- | --- |
| `registry` | 扫描 API Graph 与 sidecar，计算工作流摘要 |
| `Bind` | 将语义参数和媒体角色写入节点输入 |
| `ComfyClient` | 上传、提交、查询 history/queue、取消和下载 |
| `taskStore` | 任务状态、排队位置、结果和恢复 |
| `compat` | OpenAI、AutoDL 和异步音频兼容接口 |
| `access` | Bearer 鉴权与结果 URL 签名 |

## 工作流合同

每个工作流由两个文件组成：

```text
workflows/{id}.json
workflows/{id}.config.json
```

主文件必须是 ComfyUI API Graph。sidecar 描述：

- `capability`: `image`、`video` 或 `audio`。
- `operations`: 提交操作。
- `fields`: 语义字段、节点 ID、输入名、媒体角色和顺序。
- `pool`: 资源池标签。
- `catalog_status`: `production` 进入默认 `/models`，`candidate` 仅供 catalog 验收。

媒体角色是正式协议。首帧、尾帧、普通参考图、参考视频、参考音频和蒙版不得依赖数组下标猜测。

## 任务流

1. 客户端提交工作流 ID 和语义参数。
2. Gateway 上传素材并绑定 API Graph。
3. 调用 ComfyUI `/prompt`，保存 `prompt_id`。
4. 查询 `/history/{prompt_id}`；未完成时查询 `/queue`。
5. 输出转换为签名 `/view` 地址。
6. 影策下载到自身资源存储。

Gateway 重启后可按 `prompt_id` 从 ComfyUI history/queue 恢复状态。重启前任务的业务归属不会从内存恢复，因此恢复任务只允许查询，不允许取消。

## 兼容层

### 图片

实现 OpenAI Images 合同。无参考图调用 `/v1/images/generations`；图片编辑调用 `/v1/images/edits`。图片结果同步返回。

### 视频

实现 AutoDL ComfyUI 工作流合同，模型 ID 即 Gateway 工作流 ID。请求中的首尾帧和 `ref_image_N` 被转成明确的媒体 role，再进入同一 `Bind` 路径。

部分影策 `v1.8.7.2` AutoDL 插件版本会把所有图片都编码为 `ref_image_N`。
Gateway 在目标工作流没有 `reference_image` 槽位时，按 sidecar 声明的图片字段顺序
归一化为 `first_frame`、`last_frame` 等角色；工作流声明了普通参考图槽位时保持
`reference_image`，避免改变参考图语义。

### 音频

实现异步音频合同：

```text
POST /v1/audio/tasks
GET  /v1/audio/tasks/{id}
```

音频工作流完成前不会返回占位文件。

## 模型目录

`/model` 是平台只读模型仓库。`deploy/comfyui-model-links.sh` 在 ComfyUI 的可写 `models/` 中创建指向该仓库的软链接，不复制权重。

当前 H3 使用 INT8 视频主干、FP16 VAE 和 INT4 文本编码器，以适配 RTX 4090 的显存边界。

LoRA 首版采用“预设即模型”：固定底座、固定 LoRA 文件和固定强度形成独立 workflow
ID。动态 `loras[]` 不在当前合同中，后续实现必须先有 Gateway allowlist、底座匹配和
影策选择器，不能接受任意服务器路径。详见 [LoRA 使用与维护](lora.md)。

## 安全

- ComfyUI 和生产 Gateway 分层监听。ComfyUI 不直接暴露公网。
- 入站 Token 与访问 ComfyUI 的 Cookie 不共用。
- `/view` 使用短期签名，避免把后端鉴权 Token 写进媒体 URL。
- Gateway 日志不得记录请求 Token、Cookie、媒体正文或完整 Data URL。
- 生产环境只允许可信调用方访问公网 8188；Token 是第二层保护，不替代安全组或 IP 白名单。
- `YINGCE_COMFY_ALLOWED_IPS` 可按 IP/CIDR 限制除 `/health` 外的全部入口，建议只放行编排服务器出口地址和回环地址。
