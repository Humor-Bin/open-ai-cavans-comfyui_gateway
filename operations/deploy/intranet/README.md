# 内网影策与 FRP 部署

本目录记录 `dt-pve1` VM `306` 上的新平台部署。

```text
新平台本地入口：http://10.0.20.36:3000
新平台公网入口：http://39.97.254.223:3100
旧实例公网入口：http://39.97.254.223:3000
FRP 控制端口：39.97.254.223:6000
```

新平台当前不占用 `dt-net1` 原实例容器端口，也不依赖域名和 TLS。6000 是 Chromium 受限端口，只用于 FRP 控制，不用于浏览器访问。

## 组件

| 位置 | 组件 | 作用 |
| --- | --- | --- |
| 内网 VM | `docker-compose.yml` | PostgreSQL、Redis、Agent、Backend、Gateway、Web |
| 内网 VM | `open-ai-canvas-comfyui-tunnel.service` | 通过 SSH 访问 `comfyui:127.0.0.1:18188` |
| 内网 VM | `open-ai-canvas-frpc.service` | 通过 TCP+TLS 连接公网 6000 |
| `dt-net1` | `open-ai-canvas-frps.service` | FRP server，监听公网 `6000` 控制端口 |

## FRP 控制

FRP client 连接：

```text
39.97.254.223:6000
```

- FRP remote proxy 绑定 `dt-net1:0.0.0.0:3100`，不占用原实例端口。
- 新平台内网入口：`http://10.0.20.36:3000`。
- 新平台公网入口：`http://39.97.254.223:3100`。

因此安全组需要额外开放 TCP 6000；原实例的 3000 端口继续保留。

## 环境文件

运行时文件保留在 VM：

```text
/srv/open-ai-canvas/.env
/srv/open-ai-canvas/deploy/gateway.env
/etc/open-ai-canvas-frp/frpc.toml
```

前两个权限为 `0600`。FRP token 通过模板替换生成，不提交仓库。

## 启动顺序

```bash
sudo systemctl start open-ai-canvas-comfyui-tunnel
cd /srv/open-ai-canvas/deploy
sudo docker compose --env-file /srv/open-ai-canvas/.env -f docker-compose.yml up -d
sudo systemctl start open-ai-canvas-frpc
```

在 `dt-net1`：

```bash
sudo systemctl start open-ai-canvas-frps
```

## 检查

```bash
ssh ubuntu@10.0.30.26 \
  'curl -fsS http://10.0.20.36:3000/api/health'
curl -fsS http://39.97.254.223:3100/api/health
curl -fsS http://39.97.254.223:3000/api/health
```

真实生成还必须验证：

- 图片任务成功。
- H3 文生视频成功。
- 参考图上传后可提交 R2V 任务。
- 任务事件流无需刷新即可更新。
- 结果文件可下载且媒体元数据正确。

