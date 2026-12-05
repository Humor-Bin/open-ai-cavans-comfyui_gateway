# 视频模型一级分组

画布模型选择器按 `channel_models.display_name` 聚合同名模型，并用
`channel_models.channel_label` 区分第二级具体型号。视频模型统一为四个一级目录：

| 一级目录 | 数量 | 说明 |
| --- | ---: | --- |
| `参考生视频` | 13 | 角色/图片/视频/音频参考、MV、口型 |
| `图生视频` | 8 | 单首帧、首尾帧、尾帧链 |
| `文生视频` | 5 | 纯文本生成视频 |
| `视频处理` | 4 | 补帧、超分、补帧+超分 |

不修改：

- 模型 key
- provider model key
- 协议
- 价格
- 输入能力
- 任务历史中的模型标识

只修改渠道展示名。维护 SQL：

```text
operations/deploy/intranet/sql/2026-12-05-group-video-models.sql
```
