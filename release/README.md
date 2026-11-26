# 发布物

## 原生插件

| 项目 | 值 |
| --- | --- |
| 文件 | `yingce-comfyui-gateway.yingce-plugin` |
| 插件 ID | `yingce-comfyui-gateway` |
| 版本 | `1.0.1` |
| Provider | `local-comfyui-video` |
| SHA-256 | `99e8c8020d245c0916447e17c47e4a71181304cf2986af9ae5ce1707b250679b` |

安装方式：影策管理端 → 插件中心 → 上传插件。

安装后需要将使用该 Provider 的模型重新绑定到此 SHA。Gateway 结果下载依赖
`YINGCE_COMFY_PUBLIC_BASE_URL` 返回绝对签名 URL。

## 源码

插件源码位于：

```text
gateway/integrations/yingce-comfyui-gateway
```

重新构建：

```bash
./scripts/package-plugin.sh
```
