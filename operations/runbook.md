# 运行手册

## 健康检查

```bash
curl -fsS http://<platform>/api/health/ready
ssh comfyui /shortdrama/comfyui-gateway/deploy/status.sh
ssh comfyui /shortdrama/comfyui-gateway/deploy/healthcheck.sh
```

## 检查目录

```bash
curl -fsS http://<platform>/api/model-catalog
ssh comfyui 'source /shortdrama/comfyui-gateway/.env; curl -fsS \
  -H "Authorization: Bearer $YINGCE_COMFY_GATEWAY_TOKEN" \
  http://127.0.0.1:8188/v1/catalog'
```

## 检查插件

```bash
curl -fsS -b <admin-cookie-file> \
  'http://<platform>/api/plugins/catalog?scope=admin.system-channel&capability=video'
```

期望看到：

```text
local-comfyui-video
  enabled=true
  create=POST /v1/tasks
  poll=GET /v1/tasks/{task_id}
```

## 任务排查顺序

1. 任务状态和 `providerRequestId`。
2. 任务日志中的上游错误。
3. Gateway `/v1/tasks/{id}`。
4. ComfyUI queue/history。
5. 模型文件和节点兼容性。
6. 结果下载和影策资源持久化。

## 禁止操作

- 不直接清空 ComfyUI 全局队列。
- 不在任务运行中覆盖正在使用的 Gateway 二进制。
- 不删除 `/model` 源文件。
- 不直接把失败任务改成成功。
- 不在没有数据库备份时修改渠道模型 JSON 或 schema。
