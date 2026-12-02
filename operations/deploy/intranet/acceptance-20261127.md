# 2026-11-27 临时可用性验收

## 访问入口

| 入口 | 状态 |
| --- | --- |
| 新平台 `http://10.0.20.36:3000` | HTTP 200，登录成功 |
| 新平台公网 `http://39.97.254.223:3100` | HTTP 200，经 FRP 代理 |
| 原实例 `http://39.97.254.223:3000` | HTTP 200，原容器全部 healthy |
| FRP 控制 `39.97.254.223:6000` | 公网可达，frpc 已连接 |
| FRP remote proxy `dt-net1:0.0.0.0:3100` | 公网可达，不占用原实例端口 |

## 新平台

- VM 306：`10.0.30.26/24` 加未标记 VLAN 20 网卡地址 `10.0.20.36/24`。
- Web 监听 `0.0.0.0:3000`。
- Backend、Web、PostgreSQL、Redis、Agent、ComfyUI Gateway 均 healthy。
- schema：主线 `110`，扩展 `4`。
- 渠道：DeepSeek 与本地 ComfyUI Gateway。
- 媒体模型：40 个，全部进入目录。
- `autodl-comfyui`：`2.6.3 enabled`。
- `yingce-comfyui-gateway`：`1.0.1 enabled`。
- ComfyUI Gateway：41 个兼容工作流。
- 已真实完成图片和 H3 文生视频；视频为 480x864、24 fps、5.166688 秒、H.264+AAC。

## 暂缓项

- 资源文件不从旧实例全量搬运，等待空闲窗口执行增量同步。
- 新平台中的历史素材可能暂时显示加载失败。
- 公网 `6000` 仅用于 FRP 控制；Chrome 将 6000 标记为不安全端口，不能直接作为网页地址。
- 公网网页使用 `http://39.97.254.223:3100`。

## 数据快照

- 旧实例最终数据库：`/srv/open-ai-canvas/backups/cutover-20261127-clean.dump`
- 旧实例资源快照：`dt-net1:/shortdrama/backups/backend-current-20261127.tar.zst`
- 资源快照 SHA256：`ee7531526aebc6ae7016f35b5fd9b1ba9e61d5d6a5d1122cf6e237b9fc7167fa`
- 当前源码：`/srv/open-ai-canvas/source/current-dt-net1`

