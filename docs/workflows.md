# 工作流清单

工作流源文件位于：

```text
gateway/workflows/
```

## 文件规则

每个工作流由两个文件组成：

```text
{workflow-id}.json
{workflow-id}.config.json
```

- `.json`：ComfyUI API Graph。
- `.config.json`：标题、能力、operations、字段、节点/输入绑定和发布状态。
- `.config.json` 不是运行时环境配置，不得写入 Token。

## 当前分类

| 类型 | 工作流 |
| --- | --- |
| 图片生产 | Qwen Image 2512/Edit 2511、FLUX、SDXL、Z-Image、Krea2 |
| 图片候选 | Qwen Image 2.1 25-step、Krea2 CharacterCard、OmniSR ×4 |
| 视频生产 | H3 T2V/I2V/首尾帧/R2V/R2V Audio、Wan 2.1/2.2、H3 R2V Multimodal |
| 视频候选 | H3 T2V HQ、H3 I2V HQ、H3 Cinematic、Cinematic + Latent 2x、FILM 2x |
| 音频生产 | Qwen3-TTS VoiceDesign、Serena、Ryan |
| 音频候选 | IndexTTS2 Voice Clone |

## 发布状态

- `production`：默认 `/models` 和正常模型同步可见。
- `candidate`：只出现在 `/v1/catalog` 和
  `/models?include_candidates=1`，通过显式渠道导入用于测试。

当前共 34 个工作流：25 production、9 candidate，全部 `compatible=true`。

## 验证

```bash
ssh comfyui /shortdrama/comfyui-gateway/deploy/healthcheck.sh
```

健康检查必须同时证明 Gateway 可访问、工作流数量正确且无缺失节点/模型。
