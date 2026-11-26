# 合同快照

本目录保存生产环境读出的公开合同，不包含密钥、Cookie、请求正文或用户素材。

| 文件 | 用途 |
| --- | --- |
| `platform-model-catalog.json` | 影策公开模型目录完整响应 |
| `platform-model-catalog-index.json` | 模型 ID、能力、协议和可用性摘要 |
| `gateway-catalog.json` | Gateway 工作流、节点、模型文件和参数目录 |
| `gateway-catalog-index.json` | 工作流合同摘要 |
| `plugin-video-catalog.json` | 影策视频插件 Provider 目录 |
| `local-comfyui-video-provider.json` | 当前原生视频 Provider 详情 |
| `installed-native-plugin.json` | 已安装插件版本和摘要 |

这些快照是生产时间点，不是运行时动态代理。重新导出：

```bash
PLATFORM_COOKIE_FILE=/path/to/admin.cookies \
GATEWAY_URL=http://127.0.0.1:8188 \
GATEWAY_TOKEN=... \
PLATFORM_BASE_URL=http://127.0.0.1:3000 \
./scripts/export-contracts.sh
```

离线审计：

```bash
./scripts/audit-contracts.py \
  contracts/platform-model-catalog.json \
  contracts/gateway-catalog.json
```
