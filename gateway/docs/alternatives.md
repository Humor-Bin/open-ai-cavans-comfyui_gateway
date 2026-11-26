# 外部方案评估

## 结论

本项目的生产边界是：

```text
影策编排
  -> 独立 Gateway
  -> ComfyUI
```

`ai-hub` 和 `ComfyUI-OpenAI-API-Refactored` 都能承担“OpenAI 风格的 ComfyUI
前置代理”，但它们都不是影策 AutoDL 任务合同、异步音频任务和模型能力目录的直接
替代品。当前不整体替换为这两个项目，也不直接复制 eggs 安装包中的运行协议和配置。

## KaletoAI/ai-hub

仓库定位是 OpenAI-compatible 反向代理，统一管理本地/云端 LLM 和 ComfyUI
图片、视频、音频生成，包含自动发现、调度、故障切换、多用户、排队、Web 控制台和
持久化 store。技术栈为 Python，许可证为 Apache-2.0。

可借鉴：

- 后端健康检查、失败隔离和生成进度展示。
- 一个统一目录和统一队列的运维体验。
- 多后端路由、别名和并发限制。

不直接采用：

- 它会引入第二套用户、Key、配额、调度和持久化控制面，与影策现有任务、计费、
  权限和资源库重叠。
- 影策当前需要 `openai-image`、`autodl-comfyui`、`async-audio` 三套现有协议，
  ai-hub 的 HTTP 合同不能原地替代。
- 单张 4090、2–3 名非并发用户不需要多后端调度器和复杂管理面，运维成本大于收益。

## ou-pingping/ComfyUI-OpenAI-API-Refactored

仓库是 Rust 实现的 ComfyUI OpenAI API 反向代理，提供 OpenAI 图片/视频生成、
多 ComfyUI 后端、健康检查、负载均衡、限流、幂等与缓存、WebSocket 和
OpenTelemetry。定位来自 LocalMiniDrama 生态，审计时默认分支提交
`30c8a09636dfa3e4c8f51684a25d175868bd39c3`。

可借鉴：

- 历史轮询的全抖动退避、限流和幂等缓存。
- 多后端健康状态和可观测性指标。
- Rust 代理在吞吐和连接管理上的工程做法。

不直接采用：

- 其公开合同以 OpenAI 图片/视频为主，没有影策 AutoDL 工作流兼容、异步音频任务、
  工作流 sidecar、媒体角色目录和 `/v1/catalog` 节点/模型预检。
- 工作流参数映射依赖节点标题等约定，与本项目显式 `source/node/input/role/order`
  sidecar 合同不一致。
- 当前只有一个 ComfyUI 后端且不并发，负载均衡、缓存和复杂观测不是首版瓶颈。

## eggs 安装包复用边界

可以直接参考和复用的是：

- API Graph、节点参数、模型文件名和工作流依赖清单。
- 首帧、尾帧、普通参考图、参考音频等业务语义及工作流调用经验。
- 对缺失节点和缺失模型的预检方法。

不应直接复制的是：

- 安装包内的协议实现、启动方式、路径和版本锁定。
- 与特定 eggs 版本、custom node 版本和模型命名绑定的运行配置。
- 未确认许可证、来源和更新机制的二进制或节点包。

原因是一次性复制会把影策、ComfyUI、节点包和模型版本耦合成不可追踪的整体，
后续无法独立升级 Gateway。当前实现只保留工作流协议和验收结果，由独立仓库维护
sidecar、兼容层、测试和回滚边界。
