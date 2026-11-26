# 测试说明

## 当前已验证

| 范围 | 结果 |
| --- | --- |
| 插件契约 | 2/2 通过 |
| Gateway | `go test ./...`、`go vet ./...` 通过 |
| 前端相关测试 | 82/82 通过 |
| 前端类型检查 | 通过 |
| 前端生产构建 | 通过 |
| 后端视频合同专项 | 通过 |
| 生产合同审计 | 33 个媒体模型、34/34 Gateway、0 差异 |
| 工作流步数审计 | 34 个 workflow 完成采样节点、CFG、LoRA 与 sigma 扫描 |
| 真实参考视频 | 任务成功并持久化为影策资源 |

## 真实参考视频结果

```text
task: b84b627f548bcc3cb60639afc7c688b6
resource: 443dd8bc6abfdd264973cf497087b8d5
model: h3-r2v-multimodal
operation: reference_to_video
input: 1 image + 1 reference video
output: 480x864, 24 fps, 5.166688 s
codecs: H.264 + AAC
```

## 运行验证

```bash
./scripts/verify.sh
```

脚本使用 Docker，避免宿主机缺少 Go/Make 时无法执行。需要本地存在
`yingce-go-cgo-test:latest` 或通过 `GO_IMAGE` 指定兼容镜像。

## 未覆盖

- 没有逐一在本轮重新生成全部 33 个模型；部分模型依赖历史验收。
- 没有登录真实普通用户账号完成浏览器手工流程。
- 当前 `docs/` 目录没有可执行的 `package.json`，无法运行文档站
  `types:check`。
- IndexTTS2 参考音频尚未接入普通影策渠道。
- 所有现有工作流均未开放蒙版。
