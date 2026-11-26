# LoRA 使用与维护

## 当前方案

首版采用“LoRA 预设即模型”的合同：

```text
一个固定底座
+ 一个或多个固定 LoRA 文件
+ 固定模型强度
+ 独立 workflow ID
= 影策模型选择器中的一个普通图片模型
```

影策不需要理解 ComfyUI 的节点、文件名或强度字段，只发送稳定的模型 ID、提示词、
尺寸、数量和种子。LoRA 由 Gateway sidecar 和 API Graph 固定。

这种方式优先保证可预测性、兼容性和回滚能力。任意用户动态选 LoRA 尚未开放。

## 已启用预设

| 模型 ID | 基础工作流 | LoRA 与强度 | 用途 |
| --- | --- | --- | --- |
| `qwen-image-2512-lightning-4step` | Qwen Image 2512 | `Qwen-Image-Lightning/Qwen-Image-Lightning-4steps-V1.0.safetensors`，模型强度 `1.0` | 速度/质量对照 |
| `qwen-image-2512-realism-lora` | Qwen Image 2512 基础分支 | `Qwen/Kook_Qwen_V3极致真实.safetensors`，模型强度 `0.65`；实际 50 步、CFG 4，Lightning 分支关闭 | 写实人物与摄影质感 |
| `z-image-turbo-photoreal-lora` | Z-Image Turbo | `Zimage/Zimage真实皮肤(0.4-1.0)skintexturePhotorealisticstylev4.5.safetensors`，模型强度 `0.65` | 皮肤纹理和自然光 |

对应的真实平台任务、耗时和结果资源记录在 `docs/acceptance-results.md`。

当前 sidecar 没有声明不可省略的触发词。使用时先以自然语言明确主体、摄影类型、
光线、皮肤质感和负面约束；如果后续确认某个 LoRA 必须使用触发词，应把触发词写入
sidecar 描述和模型说明，再重新做同 seed 对照。

## 质量对比方法

比较基础模型与 LoRA 预设时必须固定：

- 相同英文提示词。
- 相同宽高和数量。
- 相同 seed。
- 相同采样步数基线，或明确记录 Lightning 的步数变化。
- 相同后处理和编码。

建议至少比较：

1. 人物近景，包含自然皮肤和手部。
2. 半身棚拍，包含面部光和背景分离。
3. 全身环境人像，包含复杂服装和运动姿态。

LoRA 强度不要通过修改影策数据库临时调整。若需要 `0.4`、`0.8` 等对比档位，应新增
独立 sidecar/workflow 预设，完成预检和真实任务后再发布。

## 新增 LoRA 的维护步骤

1. 核对来源、许可证、底座模型和推荐强度；来源或许可不明的资产不得启用。
2. 将权重放入平台模型仓库，由 `deploy/comfyui-model-links.sh` 创建软链接。
3. 从经过验证的基础工作流复制 API Graph，不放宽现有限制。
4. 在基础模型和采样器之间插入 `LoraLoaderModelOnly`，写死允许的模型文件名。
5. 新建 sidecar，声明 `catalog_status: candidate`、能力、字段和说明。
6. 执行 Gateway `/v1/catalog` 预检，确认无缺失节点、模型或参数。
7. 使用固定提示词和 seed 完成原生生成，再与基础模型做并排比较。
8. 从影策任务入口完成一次真实任务，确认结果已下载为影策资源。
9. 将 sidecar 改为 `production`，同步模型目录并配置显示名称、价格和启用状态。

禁止把 LoRA 的任意绝对路径暴露给请求方，也不允许请求方提交
`../../`、URL、挂载目录或其他服务器路径。

## 动态 LoRA 的后续合同

如果以后需要让用户在影策中动态选择 LoRA，Gateway 应先提供单独的允许列表和
显式请求合同，例如：

```json
{
  "workflow": "qwen-image-2512-t2i",
  "prompt": "...",
  "loras": [
    {
      "id": "qwen-realism-v3",
      "strength": 0.65
    }
  ]
}
```

合同要求：

- `id` 只能映射 Gateway allowlist，不接受文件路径。
- 每个 LoRA 声明基础模型、兼容能力、推荐强度和最大安全强度。
- 多个 LoRA 的总数、总强度和顺序需要上限。
- Gateway 在提交前检查文件存在、节点兼容、底座匹配和显存预算。
- 任务记录保存 LoRA allowlist ID、实际文件摘要、强度和 Gateway 版本。
- 影策需要独立的选择器或协议插件；现有 OpenAI Image 合同没有 `loras[]`。

在上述合同实现并验收前，不要用文本 prompt 注入文件名，也不要让影策后台直接修改
ComfyUI 节点。

## 许可与运维边界

当前资产来自平台只读 `/model` 挂载，可通过工作流文件名和 SHA-256 追踪到部署内容。
“文件可追踪”不等于“可公开分发或可商用”；上线收费前必须单独核对每个底座和
LoRA 的许可证、来源和使用范围。

Gateway 发布包不包含大模型权重。回滚 LoRA 只需切回基础 workflow 或上一版 sidecar，
不应删除平台模型仓库中的共享文件。
