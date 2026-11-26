# {{NAME}}

## 接口

{{OPERATIONS}}

该协议连接影策 ComfyUI Gateway 的 Native API。模型标识不是 Hugging Face 仓库名，而是 Gateway 工作流注册表中的稳定 ID，例如 `qwen-image-2512-t2i`、`qwen-image-edit-2511` 或 `qwen-image-edit-2511-multi`。

## 模型

系统渠道中的 `providerModelKey` 会作为 `workflowId` 发送。管理员必须先在 Gateway 工作流目录部署对应 API Graph 和 sidecar，再在影策中创建模型。协议不会根据模型名猜工作流，也不会自动把 RunningHub 或 eggs 的私有工作流改名后复用。

## 参数

{{PARAMETERS}}

图片输入会按 `role` 和 `order` 原样传递。普通画布参考图的 `edit_source` 会规范为 `reference_image`。蒙版使用 role `mask`，不会混入普通参考图数组。宽高由画布比例换算为工作流可执行的像素尺寸，数量映射到批次数。

## 官方

推荐模型：

- `qwen-image-2512-t2i`
- `qwen-image-edit-2511`
- `qwen-image-edit-2511-multi`

以上工作流已在优云 ComfyUI 0.43 上完成真实生成。模型权重应来自 ComfyUI 官方模板和官方模型仓库；第三方 LoRA 必须单独验证兼容性和许可证。

## 宿主运行时合同

{{CONTRACT}}

Gateway 必须与影策后端位于可信内网，或通过 HTTPS 反向代理暴露。后端使用 `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS` 精确放行 Gateway 主机。输出 `/view` 地址由影策下载到自身资源存储后使用，不能把临时地址直接当作永久素材。
