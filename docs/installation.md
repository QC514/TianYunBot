# SillyGirl 安装与部署指南

[![Version](https://img.shields.io/badge/version-v1.1.0-1677ff)](../VERSION)
[![Go](https://img.shields.io/badge/Go-1.18+-00ADD8?logo=go)](../go.mod)

[返回项目导航](../README.md) · [界面截图](screenshots.md) · [API 与存储](api-storage.md) · [插件编写](plugin-development.md) · [适配器](adapters.md)

> 本文只讲安装、升级和首次上线。  
> 插件写法见 [插件编写指南](plugin-development.md)，适配器接入见 [适配器指南](adapters.md)。  
> `v1.1.0` 已完整移除 SmallCat；容器面板仅保留青龙 / 呆呆，普通用户绑定仅保留 QQ / Telegram。

DOCKER 镜像加速地址查看：https://status.1panel.top/

默认镜像由 Secrets 决定：优先 `DOCKER_IMAGE`，否则 `<DOCKER_USERNAME>/tianyunbot:latest`（由本仓库 Release 工作流发布到 Docker Hub）。

## Docker 快速部署

```bash
mkdir -p sillygirl/data
docker run -d \
  --name sillygirl \
  --restart unless-stopped \
  -p 8080:8080 \
  -e SILLYGIRL_DATA_PATH=/data \
  -v $(pwd)/sillygirl/data:/data \
  qingyun197/tianyunbot:latest
```

访问 `http://localhost:8080/admin` 打开管理面板。`./sillygirl/data` 会映射到容器内 `/data`，用于持久化 BoltDB、插件和配置。

机器人里发送 `更新` 会通过 GitHub 加速地址从本仓库 `QC514/TianYunBot` 下载最新 Release 包并替换程序文件，不需要挂载 Docker socket。

## Docker Compose

创建 `docker-compose.yml`：

```yaml
services:
  sillygirl:
    image: qingyun197/tianyunbot:latest
    container_name: sillygirl
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      SILLYGIRL_DATA_PATH: /data
    volumes:
      - ./sillygirl/data:/data
```

启动：

```bash
mkdir -p sillygirl/data
docker compose up -d
docker compose logs -f
```


## 镜像发布

Docker Hub 发布的三项都由仓库 Secrets 控制，不再写死在代码里：

| Secret | 作用 | 示例 |
|------|------|------|
| `DOCKER_USERNAME` | Docker Hub 登录用户名 | `qingyun197` |
| `DOCKER_PASSWORD` | Docker Hub 密码 / Access Token | （仅放 Secret） |
| `DOCKER_IMAGE` | 完整镜像名（可选） | `qingyun197/tianyunbot` |

规则：

1. `DOCKER_USERNAME` + `DOCKER_PASSWORD` 必填
2. 若配置了 `DOCKER_IMAGE`，就推这个镜像名
3. 若没配 `DOCKER_IMAGE`，默认推 `docker.io/<DOCKER_USERNAME>/tianyunbot`

触发方式：

- 推送 `v1.1.0` 等 tag：发布 `:<version>` 和 `:latest`
- 手动 Run workflow 并填写 version：同上
- 仅 push `main`：发布 `:dev-<sha>` 和 `:latest`

部署时把镜像名换成你配置的值，例如：

```bash
docker pull qingyun197/tianyunbot:latest
```
## 升级前数据迁移

主程序启动前会自动执行一次旧字段迁移，把旧的容器面板、BOT 配置、插件配置、用户绑定等字段写入新版存储字段。

也可以在启动前单独运行迁移小程序：

```bash
# 只检查不写入
go run ./cmd/storage-migrate -dry-run

# 手动迁移
go run ./cmd/storage-migrate
```

Release 包内会附带同平台的 `storage-migrate_*` 小程序；二进制部署时也可以直接运行该文件。

## 首次进入后台

- 未设置 `sillyGirl.password` 时，首次打开后台会强制创建管理员账号和密码。
- 初始化成功后才会进入管理页面，并写入登录 Cookie。
- 初始化后可在 Admin 面板「基础设置」中修改后台账号名和密码。
- 建议优先配置：管理员密码、数据目录持久化、需要接入的 BOT、青龙 / 呆呆容器（如需）。

## 部署后建议检查

1. 打开 `/admin`，确认版本显示为 `v1.1.0`。
2. 在「BOT」页配置并确认需要的适配器在线。
3. 在「插件市场」安装或上传插件；插件目录对应 `/data/plugins`。
4. 如需青龙 / 呆呆，在容器面板添加后，再在插件中通过 `container.QingLong` / `container.DaiDai` 调用。
5. 普通用户仅支持 QQ / Telegram 绑定；`v1.1.0` 不再提供 SmallCat 授权或账号字段。

## 界面预览

![SillyGirl 管理概览](images/admin-overview.png)

更多页面截图见 [界面截图](screenshots.md)。

## 能力总览

| 能力 | 部署侧说明 | 详细文档 |
|------|------------|----------|
| 管理面板 | Vue 后台，首次访问初始化管理员 | 本页 |
| 插件市场 / 本地插件 | 插件落在 `/data/plugins`，支持 JS / Python | [插件编写指南](plugin-development.md) |
| 青龙 / 呆呆容器 | 后台添加面板后，插件通过 `container` 调用 | [插件编写指南](plugin-development.md) |
| 适配器 | 微信 ClawBot、QQ、Telegram、钉钉、QQ 频道、Web、Pagermaid | [适配器指南](adapters.md) |
| 存储 | BoltDB 默认，可切换 Redis | [API 与存储](api-storage.md) |
| 定时任务 | 支持 Cron 与脚本触发 | [插件编写指南](plugin-development.md) |
| 网络与镜像 | 可配置 GitHub 加速、pnpm / pipx 源 | 后台「基础设置」 |

## 相关文档

- [插件编写指南](plugin-development.md)：元数据、规则、SDK、`plugin.Form` / `user.Form`、青龙 / 呆呆客户端
- [适配器指南](adapters.md)：各平台接入地址、凭据和排查顺序
- [API 与存储](api-storage.md)：REST / gRPC 与存储引擎
- [界面截图](screenshots.md)：管理后台、插件市场、存储和 BOT 页面

## 本仓库说明

- 仓库：https://github.com/QC514/TianYunBot
- 版本：`v1.1.0`
- 相对上游部署说明的主要变更：安装文档只保留部署路径；完整移除 SmallCat；插件与适配器细节分别下沉到专项文档

## 致谢

本项目基于并延续了前作者 cdle 的 SillyGirl 项目思想与历史代码积累，感谢原项目作者及社区贡献者的长期工作。

- 原项目：https://github.com/cdle/sillyGirl

## 许可

[MIT](LICENSE)


