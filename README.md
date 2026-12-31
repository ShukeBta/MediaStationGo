# MediaStationGo

<p align="center">
  <img src="web/public/brand/mgo-emby-icon.svg" width="96" height="96" alt="MediaStationGo Logo" />
</p>

<h3 align="center">适合 NAS、家庭共享和多端播放的私人媒体中心</h3>

<p align="center">
  <strong>Docker 一键部署 · PostgreSQL 主库 · Redis 热缓存 · OpenSearch 搜索增强 · Emby 协议兼容 · Bot 通知</strong>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#三挡部署">三挡部署</a> ·
  <a href="#路径映射">路径映射</a> ·
  <a href="#旧-sqlite-迁移">旧 SQLite 迁移</a> ·
  <a href="#开发构建">开发构建</a> ·
  <a href="CONTRIBUTING.md">贡献规范</a> ·
  <a href="https://mgo.3jzs.com">在线演示</a>
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="React" src="https://img.shields.io/badge/React-18-61DAFB?style=flat-square&logo=react&logoColor=111827" />
  <img alt="Docker" src="https://img.shields.io/badge/Docker-ready-2496ED?style=flat-square&logo=docker&logoColor=white" />
  <img alt="License: MIT + NO CLAUDE" src="https://img.shields.io/badge/License-MIT%20%2B%20NO%20CLAUDE-blue?style=flat-square" />
</p>

---

## 项目简介

MediaStationGo 是一个自托管媒体管理系统，面向 NAS、小主机、家庭影音和多用户共享场景。它把媒体库、刮削、下载整理、订阅、网盘播放、Emby 协议兼容、用户权限和 Bot 通知放在一个后台里，目标是让用户只维护一套服务，就能给网页端、手机端、电视端和第三方播放器使用。

核心能力：

- **媒体库管理**：电影、电视剧、动漫、综艺、音乐和自定义媒体库统一管理。
- **Emby 协议兼容**：Infuse、VidHub、SenPlayer、Fileball 等客户端可按 Emby/Jellyfin 方式添加服务器。
- **本地 + 网盘**：支持本地硬盘、下载目录、OpenList、CloudDrive2、WebDAV、STRMURL 和 302 反代播放。
- **订阅下载入库**：连接 qBittorrent 后支持搜索、订阅、下载完成整理、刮削和入库通知。
- **多用户与权限**：管理员/普通用户、有效期、成人内容开关、设备管理、注册码和 Telegram Bot 绑定。
- **灵活部署**：单镜像 SQLite 一键起步，或按规模选择 PostgreSQL、Redis、OpenSearch，低配 NAS 到大库检索都能覆盖。

## 社区与友链
- [爱发电](https://ifdian.net/a/shuke)
- [NodeSeek 社区](https://www.nodeseek.com/)
- [LINUX DO 社区](https://linux.do/)
- 
- [Telegram MediaStationGo交流群](https://t.me/MediaStationGo)

所有爱发电收益也将会拿来维持Mgo项目的维护与更新迭代以及招募更多想参与Mgo项目的技术大神们来参与

 禁止在国内任何平台对Mgo项目进行提起宣传

 如：抖音、快手、B站、其他内网论坛及平台

## 在线演示

- 地址：[演示站已关闭](http://mgo.3jzs.com)
- 账号：`admin`
- 密码：`admin123`

> 演示站只用于看功能，请不要填写私人 API Key、站点 Cookie 或真实隐私信息。

## 快速开始

自托管实例无需连接 MgoSever 或输入激活码，账号总数不设 20 人上限。用户仍须登录；管理员设置的注册开关、注册名额、注册码和媒体库权限继续生效。

最推荐使用 Docker Compose。仓库提供四份独立完整模板，全部不依赖 `.env`。想最省心就下载单镜像档（SQLite，只有一个镜像）；只需要按需修改访问端口、媒体目录、下载目录和可选硬件设备。需要多用户/高并发再选第一档起的 PostgreSQL 档位。

```bash
mkdir -p MediaStationGo
cd MediaStationGo
mkdir -p media downloads  # 使用模板的默认路径时；已有 NAS 目录请改挂载源
# 最省心：单镜像 + SQLite，只启动一个容器
curl -fsSL https://raw.githubusercontent.com/ShukeBta/MediaStationGo/main/docker-compose.simple.yml -o docker-compose.yml
# 或第一档：PostgreSQL（多用户/高并发更稳）
# curl -fsSL https://raw.githubusercontent.com/ShukeBta/MediaStationGo/main/docker-compose.yml -o docker-compose.yml
docker compose up -d
```

启动后访问：

```text
http://服务器IP:18080
```

默认账号：

```text
admin / admin123
```

首次登录后请立刻修改管理员密码。

镜像地址：

```text
GHCR：ghcr.io/shukebta/mediastation-go:latest
Docker Hub 备用：shukbet/mediastationgo:latest
```

### 容器文件权限

默认模板由入口脚本准备挂载目录权限，再按 `PUID` / `PGID` 运行。若 NAS 要求容器从启动时就是非 root，可在 `mediastation-go` 服务指定 `user: "1000:1000"`（按宿主机实际 UID:GID 修改）。此时请删除 `PUID`、`PGID` 或让它们与 `user` 一致；脚本不会遍历或更改目录所有权。请提前用该身份可访问的宿主机路径挂载：`data` 和 `cache` 必须可写；扫描和播放需要媒体目录可读，整理和下载功能还需要对应目录可写。不要靠开放所有目录权限来绕过配置问题。

## 部署档位

MediaStationGo 推荐按机器资源和用户规模选择部署档位。每份 Compose 文件都是完整文件，不需要再叠加多个 `-f`。想一个镜像跑起来就选单镜像档（SQLite）；需要多用户 / 高并发时再用 PostgreSQL 三档。Redis 和 OpenSearch 是增强组件，不替代 PostgreSQL。

| 档位 | 完整配置文件 | 组件 | 适合场景 |
| --- | --- | --- | --- |
| 单镜像档 | `docker-compose.simple.yml` | MediaStationGo + 内置 SQLite | 新手、单人使用、只想一个镜像跑起来的低配机器 |
| 第一档 | `docker-compose.yml` | MediaStationGo + PostgreSQL | 大多数 NAS、个人/家庭使用、低内存机器 |
| 第二档 | `docker-compose.standard.yml` | MediaStationGo + PostgreSQL + Redis | 多用户、Emby 客户端频繁刷新、首页/媒体列表访问较多 |
| 第三档 | `docker-compose.search.yml` | MediaStationGo + PostgreSQL + Redis + OpenSearch | 超大媒体库、复杂全文搜索、后续需要独立搜索索引 |

### 单镜像档：SQLite（最省心）

只启动 MediaStationGo 一个镜像，主数据库用内置 SQLite，不需要 PostgreSQL / Redis / `.env`。变量最少、资源占用最低，适合新手和单人使用。日后需要多用户或更高并发时，保留 `./data` 后切换到第一档的 PostgreSQL 即可。

```bash
mkdir -p MediaStationGo
cd MediaStationGo
mkdir -p media downloads  # 使用模板的默认路径时；已有 NAS 目录请改挂载源
curl -fsSL https://raw.githubusercontent.com/ShukeBta/MediaStationGo/main/docker-compose.simple.yml -o docker-compose.yml
docker compose up -d
```

第一次部署通常只需要改 `docker-compose.yml` 里的这几处：

```yaml
ports:
  - "18080:8080"          # 改左边 18080 即可
volumes:
  - ./data:/data          # 必须备份
  - ./media:/media        # 改左边为你的媒体目录，例如 /vol1/1000/Media:/media
  - ./downloads:/downloads # 改左边为你的下载目录，例如 /vol1/1000/Downloads:/downloads
  # - /dev/dri:/dev/dri   # Intel 核显硬解需要时取消注释
```

网页后台添加媒体库时填写容器内路径：

```text
/media
/media/电影
/media/电视剧
```

下载器保存目录建议也对齐到：

```text
/downloads
```

关键数据目录：

```text
./data       JWT 密钥、运行配置、SQLite 主数据库（mediastation.db）——必须备份
./cache      海报/临时缓存，可重建
./media      媒体库
./downloads  下载目录
```

> 单镜像模式请不要配置 `MEDIASTATION_DATABASE_DSN`；一旦填了 DSN 就会切回 PostgreSQL。

### 第一档：PostgreSQL

第一档是默认推荐部署。它只启动主服务和 PostgreSQL，资源占用最低，适合绝大多数 NAS。

```bash
mkdir -p MediaStationGo
cd MediaStationGo
mkdir -p media downloads  # 使用模板的默认路径时；已有 NAS 目录请改挂载源
curl -fsSL https://raw.githubusercontent.com/ShukeBta/MediaStationGo/main/docker-compose.yml -o docker-compose.yml
docker compose up -d
```

关键数据目录：

```text
./postgres   PostgreSQL 主数据库，必须备份
./data       JWT 密钥、运行配置、旧 SQLite 迁移源
./cache      海报、临时文件、转码缓存，可删除重建
```

### 第二档：PostgreSQL + Redis

第二档是独立完整文件，包含第一档全部配置并额外启用 Redis。Redis 用作热缓存，能减轻多用户和 Emby 客户端频繁刷新时的数据库压力。

```bash
mkdir -p MediaStationGo
cd MediaStationGo
mkdir -p media downloads  # 使用模板的默认路径时；已有 NAS 目录请改挂载源
curl -fsSL https://raw.githubusercontent.com/ShukeBta/MediaStationGo/main/docker-compose.standard.yml -o docker-compose.yml
docker compose up -d
```

Redis 数据目录是 `./redis`。它主要保存缓存，通常可重建；真正需要备份的仍然是 `./postgres` 和 `./data`。

### 第三档：PostgreSQL + Redis + OpenSearch

第三档是独立完整文件，包含第二档全部配置并额外启用 OpenSearch，用于大库全文搜索和独立搜索索引。OpenSearch 常驻内存明显更高，低配 NAS 不建议开启。

```bash
mkdir -p MediaStationGo
cd MediaStationGo
mkdir -p media downloads  # 使用模板的默认路径时；已有 NAS 目录请改挂载源
curl -fsSL https://raw.githubusercontent.com/ShukeBta/MediaStationGo/main/docker-compose.search.yml -o docker-compose.yml
docker compose up -d
```

OpenSearch 数据目录是 `./opensearch`。搜索索引可重建，但重建大库索引会花时间；机器资源足够时再开启第三档。

## 配置示例

仓库内提供四份推荐 Compose 文件：

```text
docker-compose.simple.yml     单镜像档：MediaStationGo + 内置 SQLite
docker-compose.yml            第一档：MediaStationGo + PostgreSQL
docker-compose.standard.yml   第二档：MediaStationGo + PostgreSQL + Redis
docker-compose.search.yml     第三档：MediaStationGo + PostgreSQL + Redis + OpenSearch
```

仓库只保留面向用户部署和项目维护的必要文件。旧的本地部署脚本、发包脚本、开发机辅助脚本、`.env` 示例和旧高级 Compose 模板已经移除；Linux / Docker 用户按上面四个 Compose 文件部署即可。开发者本地生成的 `bin/`、`data/`、`cache/`、`logs/`、`.tmp/`、`tools/` 等目录已列入 `.gitignore`，不应提交到仓库。

如果直接下载为 `docker-compose.yml`，启动命令统一是：

```bash
docker compose up -d
```

如果保留原始文件名，也可以这样启动：

```bash
docker compose -f docker-compose.simple.yml up -d
docker compose -f docker-compose.standard.yml up -d
docker compose -f docker-compose.search.yml up -d
```

常用配置片段如下，注释保留为中文，方便直接复制到 NAS 上调整：

```yaml
services:
  mediastation-go:
    image: ghcr.io/shukebta/mediastation-go:latest
    ports:
      # 左边是宿主机访问端口，右边是容器内端口。
      - "18080:8080"
    volumes:
      # 运行数据：JWT 密钥、配置、旧 SQLite 迁移源。
      - ./data:/data

      # 缓存目录：海报、临时文件、转码缓存，可删除重建。
      - ./cache:/cache

      # 媒体库目录：自动整理/重命名/入库需要写权限。
      - /vol1/1000/Media:/media

      # 下载目录：qBittorrent 保存目录和自动整理源目录。
      - /vol1/1000/Downloads:/downloads
    environment:
      TZ: Asia/Shanghai

      # PostgreSQL 主数据库。
      MEDIASTATION_DATABASE_TYPE: postgres
      MEDIASTATION_DATABASE_DSN: postgres://mediastation:mediastation@postgres:5432/mediastation?sslmode=disable

      # 旧 SQLite 迁移源：只在从旧版 data/mediastation.db 导入时使用。
      MEDIASTATION_DATABASE_DB_PATH: /data/mediastation.db

      # 路径换算：宿主机路径和容器路径必须一一对应。
      MEDIASTATION_MEDIA_DIR: /vol1/1000/Media
      MEDIASTATION_MEDIA_CONTAINER_DIR: /media
      MEDIASTATION_DOWNLOAD_DIR: /vol1/1000/Downloads
      MEDIASTATION_DOWNLOAD_CONTAINER_DIR: /downloads
```

## 路径映射

路径映射是 Docker 部署里最容易填错的地方。原则是：`volumes` 左边是宿主机真实路径，右边是容器内路径；环境变量里也要保持对应关系。

NAS 示例：

```yaml
volumes:
  - /vol1/1000/Docker/moviepilot-v2/media:/vol1/1000/Docker/moviepilot-v2/media
  - /vol1/1000/qBittorrent/downloads:/vol1/1000/qBittorrent/downloads
environment:
  MEDIASTATION_MEDIA_DIR: /vol1/1000/Docker/moviepilot-v2/media
  MEDIASTATION_MEDIA_CONTAINER_DIR: /vol1/1000/Docker/moviepilot-v2/media
  MEDIASTATION_DOWNLOAD_DIR: /vol1/1000/qBittorrent/downloads
  MEDIASTATION_DOWNLOAD_CONTAINER_DIR: /vol1/1000/qBittorrent/downloads
```

Windows Docker Desktop 示例：

```yaml
volumes:
  - D:/Media:/media
  - D:/Downloads:/downloads
environment:
  MEDIASTATION_MEDIA_DIR: D:/Media
  MEDIASTATION_MEDIA_CONTAINER_DIR: /media
  MEDIASTATION_DOWNLOAD_DIR: D:/Downloads
  MEDIASTATION_DOWNLOAD_CONTAINER_DIR: /downloads
```

如果后台添加媒体库时填的是 `/vol1/...`，Compose 里也建议把同一个 `/vol1/...` 挂进容器，避免自动整理和下载入库时路径不可访问。

## 旧 SQLite 迁移

新版推荐 PostgreSQL 作为主数据库。`MEDIASTATION_DATABASE_DB_PATH` 不是主库路径，而是旧 SQLite 数据的迁移源。

迁移步骤：

1. 把旧版 `mediastation.db` 放到 `./data/mediastation.db`。
2. 保持 `MEDIASTATION_DATABASE_DB_PATH: /data/mediastation.db`。
3. 启动一次，确认日志显示迁移完成，网页数据正常。
4. 备份 `./postgres` 和 `./data`。
5. 确认不再需要 SQLite 后，把迁移源改成不存在的路径，例如：

```yaml
environment:
  # 已完成 SQLite 迁移后，建议改成不存在的路径，避免下次启动重复检查旧库。
  MEDIASTATION_DATABASE_DB_PATH: /data/no-sqlite-migration.db
```

不要删除 `./postgres`。PostgreSQL 已经是主数据库，删除它会丢失账号、媒体库、订阅、配置和历史数据。

## 日志与 STRM 路径

Compose 模板默认把完整应用日志写入 `./data/logs/app.log`，同时拆分 `./data/logs/warn.log` 和 `./data/logs/error.log`。Docker 自身日志也会保留 10 个 50MB 文件：

```bash
docker compose logs -f mediastation-go
tail -f ./data/logs/app.log
tail -f ./data/logs/error.log
```

如果要排查订阅、站点搜索、自动整理或 STRM 生成问题，保持 `MEDIASTATION_LOGGING_LEVEL: info`；需要更细日志时临时改成 `debug`，确认后再改回 `info`。

STRM 输出目录请使用容器内可写路径，例如 `/data/strm`，或你已经挂载进容器的媒体目录。旧版本保存过 `/app/data/strm` 的部署会在生成时自动迁移到当前 `MEDIASTATION_APP_DATA_DIR`，默认就是 `/data`。

## 更新与备份

更新镜像：

```bash
docker compose pull mediastation-go
docker compose up -d --no-deps mediastation-go
```

不要执行裸 `docker compose pull` 做日常更新。PostgreSQL / Redis / OpenSearch 是数据与缓存基础组件，compose 已设置为 `pull_policy: missing`，首次部署缺镜像时会拉取，日常更新只建议拉取 `mediastation-go`。需要升级这些基础组件时，请先备份 `./postgres`，再手动修改镜像版本并单独拉取。

如果第二档或第三档保留了原始文件名，更新时指定对应完整文件：

```bash
# 第二档
docker compose -f docker-compose.standard.yml pull mediastation-go
docker compose -f docker-compose.standard.yml up -d --no-deps mediastation-go

# 第三档
docker compose -f docker-compose.search.yml pull mediastation-go
docker compose -f docker-compose.search.yml up -d --no-deps mediastation-go
```

必须备份：

```text
./postgres   PostgreSQL 主数据库
./data       JWT 密钥、运行配置、旧 SQLite 迁移源
```

可重建：

```text
./cache      图片缓存、临时文件、转码缓存
./redis      Redis 热缓存
./opensearch 搜索索引
```

Telegram 管理命令 `/backup_db` 和后台备份 API 会按当前主数据库创建原生快照，文件保存在 `data/backups/`：SQLite 为 `.db`，PostgreSQL 为 `pg_dump` 自定义格式的 `.dump`。Docker 镜像默认包含 PostgreSQL 16 客户端，与 Compose 的数据库版本一致；使用其他主版本时可通过构建参数 `POSTGRES_CLIENT_VERSION` 选择对应客户端。裸机部署需将与服务器主版本一致的 `pg_dump`、`pg_restore` 加入 `PATH`，保证生成的归档可以在当前服务器恢复。

使用 `/restore_from_db list` 查看备份，使用 `/restore_from_db 文件名 confirm` 恢复。PostgreSQL 在单个事务中恢复归档对象，失败会回滚；成功后重启 MediaStationGo 刷新连接和运行配置。SQLite 先校验并暂存备份，重启时再替换数据库，原数据库及其 WAL、回滚日志保留在相邻的 `.before-restore-*` 文件中。两种格式不能混用；数据库快照不包含 `data/` 中的 JWT 密钥等文件，仍需另外备份整个 `data/`。

备份 API：`POST /api/admin/backups` 创建，`GET /api/admin/backups` 列出，`POST /api/admin/backups/restore?filename=文件名` 恢复，`DELETE /api/admin/backups?filename=文件名` 删除，均要求管理员登录。请在无下载、整理、刮削等写入任务时恢复，并在恢复后重启服务。

## Bot 与通知

MediaStationGo 支持 Telegram Bot 绑定、用户菜单、群组管理菜单和事件通知。常见通知事件包括：

- 订阅命中新资源
- 下载任务完成
- 入库完成
- 刮削失败告警
- 系统异常通知

管理员可以在后台配置 Bot Token、Chat ID、通知频道和事件类型。群组里管理类命令只允许管理员执行，普通用户只能看到和使用用户命令。

## 常见问题

**启动后还是反复迁移 SQLite？**

确认旧数据已经迁移成功后，把 `MEDIASTATION_DATABASE_DB_PATH` 改成不存在的路径，例如 `/data/no-sqlite-migration.db`，然后重启容器。

**扫库或入库速度很慢？**

先确认数据库档位和路径映射正确。第一档已经足够大多数场景；第二档 Redis 能缓解频繁刷新造成的数据库压力；第三档主要增强搜索，不会替代媒体扫描本身。网盘扫描还会受网盘接口响应、目录数量和网络质量影响。

**qBittorrent 下载完成后无法整理？**

确认 qBittorrent 保存路径已经通过 `volumes` 挂载进 MediaStationGo 容器，并且 `MEDIASTATION_DOWNLOAD_DIR` 与 `MEDIASTATION_DOWNLOAD_CONTAINER_DIR` 对应正确。

**硬链接目录在 Docker / NAS 上看不到内容？**

硬链接不能直接链接“目录”本身，只能链接目录里的文件。文件管理器执行目录硬链接时会递归创建目标目录结构，并为每个文件创建硬链接。硬链接还要求源文件和目标文件在容器内属于同一个文件系统/子卷；如果下载目录和媒体目录是两个独立 bind mount、不同硬盘、不同 btrfs 子卷或网盘挂载，系统会返回 `invalid cross-device link`，此时可在媒体整理中选择“本地 STRM”，或按需使用“复制”“软链接”。

**多块硬盘如何统一整理并保种？**

在自动整理、手动整理或媒体详情的整理窗口中选择“本地 STRM（跨盘保留源文件）”。目标媒体库会按命名规则生成 `.strm`，指向源盘媒体的绝对路径；源媒体保留，NFO 复制到目标，支持整理后扫描和播放。API 对应 `transfer_mode: "strm"`。播放时源盘路径必须可访问；Docker 中需要挂载源盘目录，其他直接读取 STRM 的播放器也需要能访问文件中记录的路径。

**第三方播放器无法连接？**

确认播放器填写的是 `http://服务器IP:18080`，账号密码使用 MediaStationGo 用户账号。反代部署时需要正确设置外部访问地址和 HTTPS 头。

## 开发构建

本地开发需要 Go、Node.js 和 npm。

```bash
# 后端测试
go test ./...

# 前端依赖与构建
npm --prefix web install
npm --prefix web run build

# 本地运行后端
go run ./cmd/server

# 本地运行前端开发服务器
npm --prefix web run dev
```

前端开发服务器默认访问：

```text
http://127.0.0.1:3000
```

后端健康检查：

```text
http://127.0.0.1:8080/api/health
```

## 贡献与反馈

提交 Bug、功能建议或 Pull Request 前，请先阅读 [贡献规范](CONTRIBUTING.md)。

- Bug 反馈请使用 Issue 模板，并提供部署方式、复现步骤、日志和关键配置。
- 功能建议请说明使用场景、期望行为和可接受的替代方案。
- 安全漏洞请不要公开发 Issue，按 [安全策略](SECURITY.md) 使用私密渠道报告。
- Pull Request 请从独立分支或 fork 分支发起，不要直接向 `main` 推送。
- 分支名建议使用 `fix/...`、`feat/...`、`docs/...` 或 `test/...`，例如 `docs/contribution-guidelines`。
- 提交前按改动范围运行 `go test ./...`、`npm --prefix web run build` 或定向测试，并在 PR 中说明验证结果。

# 贡献者与来源

感谢以下贡献者对 MediaStationGo 的开发、维护和功能改进。
本名单依据保留的 Git 历史及项目文档整理，排序不代表贡献大小；
完整提交记录以 Git 历史为准。

## 主项目与已合入贡献

- [ShukeBta / Shuke](https://github.com/ShukeBta)：项目维护、功能集成及安全修复。
- [yebuwudong](https://github.com/yebuwudong)：Emby 兼容与性能、PT 中心及相关播放改进。
- soldosluka857：订阅规则、115 与云盘播放等功能。
- shuk shuk：媒体整理规则与路径配置改进。

## Fork 与功能来源致谢

- [timefunnel](https://github.com/timefunnel)：Fork 维护，以及已合入的
  Emby、播放、字幕、资源导入和媒体库相关改进。参见
  [Fork 维护记录](TIMEFUNNEL_FORK.md)。
- AceCandy：A2–A12 功能迁移的来源贡献，包括 NFO 元数据编辑、
  TMDb 元数据维护和启动状态等功能。参见
  [迁移与验证记录](docs/ace-a2-a12-validation.md)。

提交 Issue、修复或功能改进前，请阅读 [贡献规范](CONTRIBUTING.md)。

## 赞赏

如果这个项目节省了你的时间，欢迎请作者吃桶泡面。

<img width="200" height="200" alt="微信赞赏码" src="https://github.com/user-attachments/assets/d6077de5-8305-400d-8b82-470ef05d926e" />

## Star History

<a href="https://www.star-history.com/?repos=ShukeBta%2FMediaStationGo&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=ShukeBta/MediaStationGo&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=ShukeBta/MediaStationGo&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=ShukeBta/MediaStationGo&type=date&legend=top-left" />
 </picture>
</a>

## 许可证

本版本采用自定义许可证 **MIT + NO CLAUDE**。允许商业使用、修改和闭源分发。复制或分发软件或其实质性部分时，须保留版权声明和完整许可声明，包括 NO CLAUDE 条款。

禁止将本软件的任何部分提供给 Anthropic 的 Claude 模型用于训练、微调、评估或推理，包括通过 Claude Code、API 或第三方集成进行代码审查、分析或修改。

完整条款见 [LICENSE](LICENSE)。第三方组件和此前发布的版本仍适用各自的许可证。
