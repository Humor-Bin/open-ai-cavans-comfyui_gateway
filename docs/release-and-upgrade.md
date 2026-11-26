# 发布与升级

## 组件版本

平台、Gateway 和插件独立发布。一个组件升级不要求同时替换另外两个组件。

### 平台升级

1. 将官方新版本作为新的基线。
2. 对比 `docs/change-surface.md` 中列出的本地改动。
3. 只重放仍然需要的通用能力改动。
4. 运行前端、后端和生产 Compose 验证。
5. 固化 backend/web 镜像摘要和回滚标签。

### Gateway 升级

1. 在 `gateway/` 修改 workflow 或 sidecar。
2. 运行 Gateway 全量测试和 `/v1/catalog` 预检。
3. 发布新二进制，保留旧二进制和 workflows 备份。
4. 验证 `/models`、`/v1/tasks`、结果下载和取消路径。

### 插件升级

1. 修改 `gateway/integrations/yingce-comfyui-gateway/manifest.json`。
2. 提升版本号。
3. 更新契约测试。
4. `./scripts/package-plugin.sh`。
5. 管理端上传插件。
6. 将所有依赖该 Provider 的模型重新绑定新的 `protocolRelease`。
7. 执行一条真实任务。

## 发布顺序

```text
Gateway 兼容性验证
  -> 插件打包和上传
  -> 渠道模型能力与发行摘要更新
  -> 平台目录审计
  -> 真实生成验收
  -> 记录镜像、插件和二进制摘要
```

## 回滚

每次发布至少保留：

- 上一版 Gateway 二进制。
- 上一版 workflows 目录。
- 上一版插件包。
- 渠道模型表/模型能力配置备份。
- 平台 backend/web 回滚镜像标签。

数据库回滚前必须确认没有新任务、资源和计费记录只存在于新 schema。

## 版本固定

生产模型必须固定插件 `protocolRelease`。不要永久依赖“自动使用当前发行版”，否则插件更新会在不知情时改变历史任务恢复或取消语义。
