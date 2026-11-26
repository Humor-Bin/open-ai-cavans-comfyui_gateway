# 维护手册

## 每日

- 检查平台 `/api/health/ready`。
- 检查 Gateway `/health` 和 `/v1/catalog`。
- 检查 `compatible` 工作流数量。
- 检查最近失败任务是否来自参数、模型文件或结果保存。
- 检查磁盘、模型挂载和 Gateway 签名结果下载。

## 每周

- 对比 `contracts/platform-model-catalog.json` 和当前目录。
- 验证至少一个图片、视频、参考视频和音频任务。
- 检查插件版本摘要与模型绑定是否一致。
- 检查 ComfyUI 自定义节点和模型软链接是否仍存在。
- 检查备份可恢复性。

## 变更后

1. 更新 Gateway workflow 和 sidecar。
2. 运行 `/v1/catalog`。
3. 运行 `./scripts/verify.sh`。
4. 导出新合同快照。
5. 运行离线合同审计。
6. 真实生成并检查 MIME、尺寸、时长、帧率、音轨和持久化 URL。
7. 更新 `docs/change-surface.md`、执行记录和待测试清单。

## 常见故障

| 现象 | 优先检查 |
| --- | --- |
| 页面没有参考入口 | 模型引用能力、模型组路由、当前模型 operations |
| 参考视频不可选 | 是否存在已启用 `local-comfyui-video` Provider 模型 |
| 400 参数错误 | Gateway sidecar 字段、枚举、FPS、时长、最小引用数 |
| 提交成功但 ComfyUI 找不到媒体 | 插件是否误发 `name`，Gateway 是否实际上传 |
| 作品已生成但保存失败 | Gateway 返回 URL 是否绝对、签名是否有效、影策是否能访问 |
| 模型目录缺项 | 插件发行摘要、能力 JSON、价格档、Provider 是否存在 |
| 取消按钮缺失 | 当前页面和任务阶段是否允许用户取消 |

## 备份

- PostgreSQL 每日备份。
- Gateway workflows 和部署配置备份。
- 插件包与 `protocolRelease` 摘要备份。
- 模型软链接清单和 `/object_info` 预检快照。

不要备份或提交 Token、Cookie、用户密码、生产 `.env` 和用户媒体。
