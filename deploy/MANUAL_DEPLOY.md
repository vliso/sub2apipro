<p align="center">
  <img alt="VSVE Logo" src="../frontend/public/brand/vsve-logo-light.png" width="80" />
</p>

# VSVE (`sub2apipro`) v2.1.0 手动部署与宝塔更新教程 / Manual Deployment Guide

> **独立版本说明**：`sub2apipro` v2.1.0 默认采用 **All-in-One 智能单容器架构**（内置 VSVE + PostgreSQL 17 + Redis，零 `.env`、零手工密钥、单目录 `/data` 持久化），同时支持通过 `DATABASE_HOST` / `REDIS_HOST` 自动切换至外部独立数据库与 Redis 集群。

---

## 目录 / Table of Contents
1. [方式一：宝塔 UI 面板极简单容器部署与一键更新（推荐，含实操截图）](#1-方式一宝塔-ui-面板极简单容器部署与一键更新推荐含实操截图)
2. [方式二：标准多容器 Docker Compose 命令行部署](#2-方式二标准多容器-docker-compose-命令行部署)
3. [方式三：Linux 单文件二进制 + Systemd 手动部署](#3-方式三linux-单文件二进制--systemd-手动部署)
4. [方式四：从源码手动编译与构建私有镜像](#4-方式四从源码手动编译与构建私有镜像)
5. [必改安全配置清单与备份恢复](#5-必改安全配置清单与备份恢复)
6. [English Quick Reference](#6-english-quick-reference)

---

## 1. 方式一：宝塔 UI 面板极简单容器部署与一键更新（推荐，含实操截图）

### 步骤 1：生成 GitHub 访问令牌（PAT，仅首次）
1. 登录 GitHub，打开令牌创建页：https://github.com/settings/tokens/new
   （路径：右上角头像 → **Settings → Developer settings → Personal access tokens → Tokens (classic) → Generate new token (classic)**）
2. 勾选权限：
   - ✅ **`read:packages`（读取：包）** —— **必选！** 不勾无法拉取 `ghcr.io` 私有镜像
   - ✅ **`repo`（仓库）** —— 可选，如需在后台开启私有仓库版本更新提示可顺手勾选
3. 点击底部 **Generate token**，立即复制保存这串以 `ghp_` 开头的令牌（关闭页面后无法再次查看明文）。

![GitHub 生成 Classic PAT 权限勾选示意](../docs/screenshots/baota/01-github-pat-scopes.jpg)

### 步骤 2：在宝塔添加私有仓库并登录系统 Docker（必看避坑！）
1. **在宝塔 UI 添加仓库**：打开宝塔面板 **Docker → 仓库 → 添加仓库**：
   - **仓库地址**：`ghcr.io`
   - **仓库名**：`sub2apipro`（仅用于列表显示）
   - **用户**：`vliso`（你的 GitHub 小写用户名）
   - **密码**：步骤 1 生成的 `ghp_...` 令牌
   - **命名空间**：`vliso`（你的 GitHub 小写用户名）
   - **备注**：`GHCR-sub2apipro`

![宝塔 Docker 添加 GHCR 私有仓库界面](../docs/screenshots/baota/02-baota-add-registry.png)

2. **关键必做 — 在宝塔「终端」执行系统 Docker 登录**：
   > ⚠️ **常见坑提示**：宝塔 UI 里添加的「仓库」仅保存在宝塔自身配置中，而 **「容器编排（Docker Compose）」** 拉取和更新镜像时读取的是系统 `/root/.docker/config.json`。**如果不执行下面命令，容器编排会报 `unauthorized`！**

   打开宝塔左侧 **「终端」**，执行一次（将 `vliso` 替换为你的 GitHub 用户名）：
   ```bash
   docker login ghcr.io -u vliso
   ```
   提示 `Password:` 时粘贴真实 `ghp_...` 令牌再按回车（Linux 终端输入密码**不显示星号属正常现象**）。看到 **`Login Succeeded`** 即永久生效：

![宝塔终端执行 docker login ghcr.io 登录成功示意](../docs/screenshots/baota/03-baota-terminal-docker-login.png)

3. *（可选验证）* 可在宝塔 **Docker → 本地镜像 → 从仓库中拉取** 填 `sub2apipro:latest` 验证拉取（**拉取后请勿点右侧「创建容器」，直接进入步骤 3 用容器编排启动**）：

![宝塔拉取私有镜像弹窗](../docs/screenshots/baota/04-baota-pull-image.png)

![宝塔本地镜像列表确认已拉取成功](../docs/screenshots/baota/05-baota-local-images.png)

### 步骤 3：在宝塔「容器编排」粘贴极简模板一键启动
1. 打开宝塔 **Docker → 容器编排 → 添加容器编排**：
   - **编排名称**：`sub2apipro`
   - **来源**：选择 **「编辑」**（无需上传任何文件，下方 `.env内容` 保持空白）
   - **compose内容**：粘贴以下模板，修改最后两行邮箱与密码（或留空自动生成），点击 **确定**：

```yaml
services:
  sub2apipro:
    image: ghcr.io/vliso/sub2apipro:latest
    container_name: sub2apipro
    pull_policy: always
    restart: unless-stopped

    ports:
      # 默认仅本机监听，供宝塔反代；如需 IP 直连改为 "8080:8080"
      - "127.0.0.1:8080:8080"

    volumes:
      # 全部数据（应用/密钥/数据库/Redis）存放在此目录，冒号后 :/data 勿改
      - /www/wwwroot/sub2apipro:/data

    environment:
      - TZ=Asia/Shanghai

      # 管理员邮箱（仅首次启动生效；须含 @ 邮箱格式，不可填纯用户名/中文/空格；留空则自动生成）
      - ADMIN_EMAIL=管理员邮箱

      # 管理员密码（仅首次启动生效；8～72 位，建议英文+数字，勿用中文/空格/$；留空则自动生成）
      - ADMIN_PASSWORD=管理员密码
```

2. **如果留空了账号或密码，一行命令查看自动生成的初始账号密码**：
   打开宝塔左侧 **「终端」**，粘贴执行：
   ```bash
   docker logs sub2apipro 2>&1 | grep "Generated admin"
   ```
   终端会输出两行，**冒号后面**即为管理员账号和密码：
   ```text
   Generated admin email (login username): admin-xxxxxx@sub2api.local   <-- 管理员账号
   Generated admin password (one-time):    xxxxxxxxxxxxxxxxxxxxxxxx     <-- 管理员密码
   ```
   > 也可在宝塔 **Docker → 容器** 找到 `sub2apipro`，点击右侧 **「日志」** 查看同样两行。

### 步骤 4：宝塔「反代容器」一步绑定域名与 HTTPS
1. 打开宝塔 **Docker → 网站 → 创建网站 → 反代容器**：
   - **域名**：填入你的业务域名（需提前在 DNS 解析到服务器 IP）
   - **容器**：选择 **`sub2apipro`**
   - **端口**：选择 **`8080`**
   - 点击绿色 **「确认」** 一步完成建站与反代：

![宝塔 Docker 网站反代容器一键绑定域名](../docs/screenshots/baota/06-baota-reverse-proxy-container.png)

2. 进该站点设置 → **SSL** → 申请 Let's Encrypt 免费证书并开启 **强制 HTTPS**。
3. 进该站点 **配置文件**，在反代 `location` 块中补充以下 3 行后保存（防止 AI 对话 SSE 流式输出卡顿）：
   ```nginx
   proxy_buffering off;
   proxy_read_timeout 600s;
   client_max_body_size 256m;
   ```

### 步骤 5：日常运维 — 一键更新、单目录迁移与常见报错速查
- **一键更新镜像**：推送新版本标签待 GitHub Actions 绿灯后，在宝塔 **Docker → 容器编排** 点 `sub2apipro` 右侧 **「更新 / 拉取最新镜像并重建」**。容器会自动优雅关闭应用 → Redis 落盘 → PostgreSQL 停库，再用新镜像秒启，`/www/wwwroot/sub2apipro` 下全部数据与密钥零丢失。
- **整机极简迁移**：在旧服务器先停止 `sub2apipro` 容器 → 将 `/www/wwwroot/sub2apipro` 这 **1 个目录**打包下载 → 解压到新服务器同路径 → 执行一次 `docker login ghcr.io -u <用户名>` → 贴同样 YAML 启动即可原样恢复。
- **常见报错速查表**：

| 现象 / 报错信息 | 原因 | 解决方法 |
| :--- | :--- | :--- |
| `Head .../manifests/latest: unauthorized` | 仅在宝塔 UI 添加了仓库，未写入系统 Docker 登录态 | 在宝塔「终端」执行一次 `docker login ghcr.io -u <用户名>` 并粘贴真实 PAT |
| `denied: denied` | 令牌未勾选 `read:packages`，或粘贴了占位文字/多余空格 | 检查令牌权限含 `read:packages`，重新执行 `docker login ghcr.io -u <用户名>` |
| `invalid admin email` | `ADMIN_EMAIL` 填了不带 `@` 的纯用户名（如 `admin`） | 改成合法邮箱格式（如 `xxx@qq.com`）或直接删掉该行自动生成 |
| `invalid admin password` | 密码长度不足 8 位或超过 72 字节 | 设置 8～72 位英文+数字密码，避免使用 `$`、中文或空格 |
| `address already in use` | 宿主机 8080 端口被其他服务占用 | 只修改端口映射冒号左侧的宿主机端口，如 `"127.0.0.1:18080:8080"` |

---

## 2. 方式二：标准多容器 Docker Compose 命令行部署

```bash
# 1. 解压部署包
tar -xzf sub2apipro_2.1.0_docker_deploy.tar.gz
cd sub2apipro_2.1.0_docker_deploy
cp .env.example .env && chmod 600 .env
nano .env   # 填好 IMAGE_REPO / 密码 / JWT_SECRET / TOTP_ENCRYPTION_KEY

# 2. 登录私有 GHCR
echo "<GITHUB_PAT>" | docker login ghcr.io -u <你的GitHub用户名> --password-stdin

# 3. 启动服务（命名卷模式）
docker compose up -d
# 或本地目录挂载模式（更方便整目录迁移）：
# docker compose -f docker-compose.local.yml up -d

# 4. 查看日志与健康检查
docker compose logs -f sub2apipro
curl -s http://127.0.0.1:8080/health

# 5. 后续升级
docker compose pull sub2apipro && docker compose up -d sub2apipro
```

---

## 3. 方式三：Linux 单文件二进制 + Systemd 手动部署

适用于已独立安装 PostgreSQL 16+ 与 Redis 7+ 的 Linux 服务器：

```bash
# 1. 创建独立目录与专用非 root 用户
sudo mkdir -p /opt/sub2apipro/data
sudo tar -xzf sub2apipro_2.1.0_linux_amd64.tar.gz -C /opt/sub2apipro
sudo useradd -r -s /sbin/nologin sub2apipro || true
sudo chown -R sub2apipro:sub2apipro /opt/sub2apipro
sudo chmod 0755 /opt/sub2apipro/sub2apipro

# 2. 检查版本
/opt/sub2apipro/sub2apipro --version

# 3. 配置 Systemd 守护进程
sudo cp /opt/sub2apipro/deploy/sub2apipro.service /etc/systemd/system/sub2apipro.service
sudo systemctl daemon-reload
sudo systemctl enable --now sub2apipro

# 4. 首次初始化（通过 SSH 隧道安全完成 Setup 向导）
# 在本地电脑执行：
#   ssh -N -L 18080:127.0.0.1:8080 root@your-server
# 浏览器打开 http://127.0.0.1:18080 完成 PostgreSQL、Redis 与管理员账号初始化
```

---

## 4. 方式四：从源码手动编译与构建私有镜像

环境要求：**Go 1.27+**、**Node.js 20+**、**pnpm 9+**。

```bash
tar -xzf sub2apipro_2.1.0_source.tar.gz
cd sub2apipro-2.1.0-src

# 1. 编译前端（自动执行中英文 i18n 完整性校验 + TypeScript 类型检查 + Vite 打包）
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build

# 2. 编译内嵌前端的单文件服务端（目标 Linux amd64）
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -tags embed -trimpath \
  -ldflags="-s -w -X main.Version=2.1.0 -X main.BuildType=release -X main.UpdateRepo=<owner>/sub2apipro" \
  -o bin/sub2apipro ./cmd/server

# 3. 可选：在有 Docker 的机器上直接构建并推送多架构镜像
cd ..
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-arg VERSION=2.1.0 \
  --build-arg UPDATE_REPO=<owner>/sub2apipro \
  -t ghcr.io/<owner>/sub2apipro:2.1.0 \
  -t ghcr.io/<owner>/sub2apipro:latest \
  --push .
```

---

## 5. 必改安全配置清单与备份恢复

1. **务必固定 `JWT_SECRET` 与 `TOTP_ENCRYPTION_KEY`**：留空会导致容器每次重启重新随机生成密钥，造成用户登录态与已绑定 2FA 全部失效。
2. **禁止公网直连 PostgreSQL / Redis**：生产环境仅保留容器内网通信或绑定 `127.0.0.1`。
3. **在线更新检测（私有仓库）**：配置 `UPDATE_GITHUB_REPO=<owner>/sub2apipro` 与只读 `UPDATE_GITHUB_TOKEN` 后，后台可检测新版本；Docker 部署建议统一在宝塔面板拉取镜像升级。
4. **一键备份 PostgreSQL 与数据目录**：
   ```bash
   # 备份数据库
   docker exec sub2apipro-postgres pg_dump -U sub2apipro -Fc sub2apipro > backup_$(date +%F).dump
   # 备份配置与数据目录
   tar -czf sub2apipro_data_$(date +%F).tar.gz /opt/sub2apipro/data /opt/sub2apipro/.env
   ```

---

## 6. English Quick Reference

1. **Baota Panel (Docker UI + 1-Click Update)**:
   - Add private registry `ghcr.io` in Baota (`Docker → Registry`) using your GitHub username and a PAT with `read:packages`.
   - Extract `sub2apipro_2.1.0_docker_deploy.tar.gz` to `/opt/sub2apipro`, copy `.env.example` to `.env`, set `IMAGE_REPO=ghcr.io/<owner>/sub2apipro`, `IMAGE_TAG=latest`, strong `POSTGRES_PASSWORD`, `JWT_SECRET`, and `TOTP_ENCRYPTION_KEY`.
   - Import `docker-compose.bt.yml` in Baota (`Docker → Compose`) and start. On future releases, click **Update Image / Pull & Recreate** directly in Baota UI.
2. **Standard Docker Compose**:
   - `docker login ghcr.io -u <owner>`, configure `.env`, then `docker compose up -d`. Upgrade via `docker compose pull sub2apipro && docker compose up -d sub2apipro`.
3. **Linux Standalone Binary**:
   - Extract `sub2apipro_2.1.0_linux_amd64.tar.gz` (or `arm64`) to `/opt/sub2apipro`, install `deploy/sub2apipro.service` to `/etc/systemd/system/`, and start with `systemctl enable --now sub2apipro`.
4. **Build from Source**:
   - Extract `sub2apipro_2.1.0_source.tar.gz`, run `pnpm --dir frontend install --frozen-lockfile && pnpm --dir frontend run build`, then `(cd backend && CGO_ENABLED=0 go build -tags embed -trimpath -o bin/sub2apipro ./cmd/server)`.
