# H3 全曲音频脊柱多镜 MV

该候选工作流把 30–40 秒歌曲作为一个完整音频脊柱传给
`H3MultishotMemorySampler`。采样节点按五个镜头的提示词循环生成，
每个镜头从歌曲对应时间位置取得锁定音频，最终 `CreateVideo` 再使用
同一段原始歌曲，避免模型解码音轨替换音色。

## 生产入口

| 项目 | 值 |
| --- | --- |
| 画布模型 | `MiniMax H3 全曲音频脊柱多镜 MV` |
| 模型 ID | `MODEL_000099` |
| 模型 key | `h3-mv-audio-spine-multishot` |
| Gateway workflow | `h3-mv-audio-spine-multishot` |
| 操作 | `reference_to_video` |
| 参考图 | 恰好 2 张 |
| 歌曲音频 | 恰好 1 段，30–40 秒 |
| 输出 | 24 fps、原始歌曲音轨、H3 latent x2 |

## 外部节点依赖

工作流依赖：

```text
ComfyUI-H3-Multishot
repository: https://github.com/jlucasmcrell/ComfyUI-H3-Multishot
commit: d7d197709fc93c1afb125e3db1dfd4ac0ae28c60
version: 2.7.2
license: MIT
```

使用固定安装脚本：

```bash
COMFYUI_ROOT=/shortdrama/ComfyUI \
  bash operations/install-h3-multishot.sh
sudo supervisorctl restart shortdrama-comfyui
```

脚本只在目标目录不存在时安装；已有目录必须与固定来源和 commit 完全一致，
不会覆盖本地修改。

## 工作流结构

```text
MiniMax H3 REF2VA
  + REF2V Turbo 4-step LoRA
  + 电影感 H3 LoRA
  + 10 区间 ManualSigmas
  + H3MultishotMemorySampler
      continuity = cut
      guide_audio = 30–40 秒原始歌曲
      reference_images = 角色身份参考图
      reference_video = 场景图转换的 2 秒静态参考
      shot_count = 5
      H3 latent x2
  -> ImageFromBatch（裁到精确时长）
  -> CreateVideo（原始歌曲）
  -> SaveVideo
```

第一版固定五个镜头，主要是为了能把整曲音频脊柱、角色参考和精确输出时长
放在一个可重复模型中。提示词必须包含五个 `---` 分隔块：

```text
镜头1：人物正面近景，缓慢推进，跟随歌曲口型演唱...
---
镜头2：侧面中景，人物转身进入参考场景...
---
镜头3：手部与面部交替特写，缓慢环绕...
---
镜头4：远景与人物关系镜头，稳定移动...
---
镜头5：回到角色近景，镜头缓慢拉远...
```

## 使用边界

- 两张参考图按 `reference_image` 顺序提交：第一张作为角色身份参考，第二张作为
  渡口/空间场景参考，并转换为 2 秒静态视频参考；不提供逐镜独立场景图槽位。
- 35 秒请求会在内部生成略多于 35 秒的帧，再裁到 24 fps 下最接近的精确长度；
  最终音轨也裁到同一时长。
- `continuity=cut` 允许正常切镜，不依赖 Motion Context。
- 真实口型、接缝、角色一致性、显存和耗时仍需画布手工生成验收。
- 该工作流是候选模型，不应自动替换现有 `h3-first-frame-audio-cinematic-tail-chain`。
