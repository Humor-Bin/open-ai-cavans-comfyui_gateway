# 开发与验证

## 平台

前端：

```bash
cd platform/web
bun install
bun run typecheck
bun test --timeout 30000 test/model-capabilities.test.ts
bun run build
```

后端：

```bash
cd platform/backend
CANVAS_BACKEND_DATA_DIR=../.local/project-workbench-debug go run ./cmd/server
go test ./internal/app -run 'TestLocalComfyUI|TestValidateVideoTask'
```

## Gateway

```bash
cd gateway
go test ./...
go vet ./...
```

## 插件

```bash
cd gateway/integrations/yingce-comfyui-gateway
node --test contract.test.mjs
./build.sh
```

## 工作流修改

每个工作流必须同时维护：

```text
gateway/workflows/{id}.json
gateway/workflows/{id}.config.json
```

要求：

1. API Graph 使用 ComfyUI `/prompt` 格式。
2. sidecar 显式声明 capability、operations、媒体字段和参数。
3. 模型文件来自 `/model` 挂载或已登记软链接。
4. `/v1/catalog` 必须 `compatible=true`。
5. 至少完成一次 Gateway 原生生成和一次影策入口任务。
6. 更新 `contracts/` 快照和模型合同文档。

## 合同变更

新增图片/视频/音频参数时，同时检查：

- Gateway sidecar 是否实际映射该字段；
- 影策模型能力 JSON 是否开放该参数；
- 价格档选择器是否能匹配；
- 前端模型切换时旧值是否被正确适配；
- 请求实际发送值和价格计算值是否一致。

## 禁止事项

- 不把 workflow 节点 ID 或模型路径写进前端页面。
- 不把参考视频塞进 `images`。
- 不在日志、文档或 Git 中保存真实 Token。
- 不通过直接修改数据库 `protocol` 绕过插件发行版本。
- 不把 Gateway 临时结果 URL 作为长期素材地址。
