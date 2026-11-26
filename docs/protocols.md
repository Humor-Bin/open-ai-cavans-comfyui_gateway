# 协议与合同

## Gateway Native API

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建任务 | `POST` | `/v1/tasks` |
| 查询任务 | `GET` | `/v1/tasks/{taskId}` |
| 取消任务 | `DELETE` | `/v1/tasks/{taskId}` |
| 任务列表 | `GET` | `/v1/tasks` |
| 队列 | `GET` | `/v1/queue` |
| 目录兼容性 | `GET` | `/v1/catalog` |
| 事件快照 | `GET` | `/v1/events` |

认证使用 Bearer Token。`/view` 使用短期 HMAC 签名 URL；配置
`YINGCE_COMFY_PUBLIC_BASE_URL` 后 Native 结果返回绝对地址。

## 创建请求

```json
{
  "workflowId": "h3-r2v-multimodal",
  "capability": "video",
  "operation": "reference_to_video",
  "prompt": "镜头描述",
  "images": [
    {
      "id": "image-1",
      "dataUrl": "data:image/png;base64,...",
      "role": "reference_image",
      "order": 0,
      "mimeType": "image/png"
    }
  ],
  "videos": [
    {
      "id": "video-1",
      "dataUrl": "data:video/mp4;base64,...",
      "role": "reference_video",
      "order": 0,
      "mimeType": "video/mp4"
    }
  ],
  "audios": [],
  "duration": 5,
  "aspectRatio": "9:16",
  "resolution": "480p",
  "fps": 24
}
```

`name` 表示已经存在于 ComfyUI 输入目录的文件名。平台素材标题不能放进
`name`，否则 Gateway 会跳过实际上传。

## 状态

```text
queued -> processing -> succeeded
                    -> failed
                    -> cancelled
```

Gateway 返回 `stage` 和 `queueAhead`，影策用于任务卡展示。

## 插件合同

当前参考视频插件：

```text
插件：yingce-comfyui-gateway@1.0.1
Provider：local-comfyui-video
源码：gateway/integrations/yingce-comfyui-gateway
```

插件显式映射：

- `referenceImages -> images`
- `referenceVideos -> videos`
- `referenceAudios -> audios`
- `size -> aspectRatio`
- `vquality -> resolution`
- `videoFPS -> fps`
- `videoSeconds -> duration`

## 兼容传输

部分图片/视频候选仍通过 `openai-image` 或 `autodl-comfyui` 兼容层调用
Gateway。兼容层是稳定过渡方案，不改变 workflow 的节点或模型合同。

## 合同审计

审计必须同时核对：

- operation；
- 图片最低/最高数量；
- 视频最低/最高数量；
- 音频最低/最高数量；
- 蒙版；
- 平台画幅是否为 Gateway 枚举子集；
- 平台清晰度是否为 Gateway 枚举子集；
- workflow 节点和模型文件兼容。

离线审计命令：

```bash
./scripts/audit-contracts.py \
  contracts/platform-model-catalog.json \
  contracts/gateway-catalog.json
```
