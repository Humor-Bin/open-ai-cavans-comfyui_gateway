# 模型目录清理、模型扩展与 LoRA 设计

## 目标

清理影策后台中因“导入全部模型”留下的未分类占位，增加可横向比较的图片、视频和语音模型，并提供不修改影策核心代码的 LoRA 使用方案。

## 边界

- Gateway 继续独立维护，不依赖影策 Go module。
- 只有通过节点/模型预检和真实生成的模型才进入影策生产目录。
- 候选工作流保留在 Gateway，不进入影策“读取模型”结果。
- LoRA 首版采用“LoRA 预设即模型”的方式，由独立 workflow sidecar 固定 LoRA 与强度。
- 不启用成人向、来源不明或缺少触发词说明的模型和 LoRA。

## 目录状态

workflow sidecar 增加可选字段：

```json
{
  "catalog_status": "candidate"
}
```

允许值：

- `production`：`/models` 默认发布，可被影策导入。
- `candidate`：只在 `/v1/catalog` 和 `/models?include_candidates=1` 中出现，用于本地验收。

缺省视为 `production`，兼容现有 14 个工作流。

## 首批新增模型

图片：

- `sdxl-base-t2i`：修复现有占位。
- `sdxl-juggernaut-t2i`：写实 SDXL 对照。
- `flux1-schnell-t2i`：修复现有占位。
- `flux1-dev-t2i`：高质量 Flux 对照。
- `z-image-turbo-t2i`：快速写实/通用图片。
- `krea2-turbo-t2i`：写实和摄影风格对照。

视频：

- `wan21-t2v`、`wan21-i2v`：修复现有占位。
- `wan22-t2v`、`wan22-i2v`：原生 ComfyUI Wan 2.2 高阶对照；兼容或显存不达标时保持候选禁用。

音频：

- `qwen3-tts-custom-voice`：固定音色和语言对比。
- `indextts2-voice-clone`：参考音频克隆、情绪和语速。

## 首批 LoRA 变体

- `qwen-image-2512-lightning-4step`：速度/质量对照。
- `qwen-image-2512-realism-lora`：写实人像增强。
- `z-image-turbo-photoreal-lora`：写实皮肤和光影增强。

每个变体使用独立 workflow ID、固定 LoRA 文件和默认模型强度。若 LoRA 有必须使用的
触发词，应写入 sidecar 与模型说明；当前三个预设没有确认必须的触发词，因此不使用
未经验证的触发词占位。

## 执行与验收

1. 先测试目录状态过滤，确保候选不进入影策默认目录。
2. 生成候选 API Graph，补齐 sidecar。
3. 从 ComfyUI `/object_info` 校验节点和模型文件。
4. 通过 Gateway 原生接口逐模型生成。
5. 通过影策任务入口复测生产模型。
6. 记录耗时、显存、输出规格、失败原因。
7. 修复 4 条未分类占位；未通过候选保持禁用或删除占位。
8. 更新架构、运维、验收和模型对比文档。

## 安全

- 只允许 sidecar 明确登记的 LoRA。
- 不把用户上传路径直接传给 ComfyUI。
- 不启用 NSFW 和无法确认来源/许可的资产。
- 新增 LoRA 时记录文件名、来源、许可、触发词、基础模型和推荐强度。
