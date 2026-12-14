# VSVE (`sub2apipro`) v2.1.0 手动部署与宝塔更新教程 / Manual Deployment Guide

> **独立版本说明**：`sub2apipro` v2.1.0 默认使用独立的容器名（`sub2apipro`）、数据卷（`sub2apipro_*`）、数据库名（`sub2apipro`）与网络（`sub2apipro-network`），与原版或其它实例完全隔离，可安全独立部署与升级。

---

## 目录 / Table of Contents
1. [方式一：宝塔 UI 面板 Docker 编排部署与一键更新（推荐）](#1-方式一宝塔-ui-面板-docker-编排部署与一键更新推荐)
2. [方式二：标准 Docker Compose 命令行部署](#2-方式二标准-docker-compose-命令行部署)
3. [方式三：Linux 单文件二进制 + Systemd 手动部署](#3-方式三linux-单文件二进制--systemd-手动部署)
4. [方式四：从源码手动编译与构建私有镜像](#4-方式四从源码手动编译与构建私有镜像)
5. [必改安全配置清单与备份恢复](#5-必改安全配置清单与备份恢复)
6. [English Quick Reference](#6-english-quick-reference)

---

## 1. 方式一：宝塔 UI 面板 Docker 编排部署与一键更新（推荐）

### 步骤 1：在 GitHub 私有仓库发布镜像
将代码推送到你的 GitHub 私有仓库 `https://github.com/<OWNER>/sub2apipro` 后，推送 `v2.1.0` 标签：
```bash
git tag -a v2.1.0 -m "VSVE (sub2apipro) v2.1.0"
git push origin v2.1.0
```
GitHub Actions 会自动编译 `linux/amd64` + `linux/arm64` 双架构镜像并推送至：
- `ghcr.io/<owner>/sub2apipro:2.1.0`
- `ghcr.io/<owner>/sub2apipro:latest`

### 步骤 2：在宝塔面板配置 GHCR 私有镜像拉取凭据（仅首次）
1. 在 GitHub 右上角头像 → **Settings → Developer settings → Personal access tokens → Tokens (classic)** → **Generate new token**，勾选 **`read:packages`**，复制生成的 `ghp_...` Token。
2. 打开宝塔面板 → **Docker → 仓库 → 添加仓库**：
   - **仓库名称**：`GHCR-sub2apipro`
   - **仓库地址**：`ghcr.io`
   - **用户名**：你的 GitHub 用户名
   - **密码**：刚才生成的 GitHub PAT

### 步骤 3：上传部署包并填写 `.env`
1. 在服务器创建独立目录并解压 `sub2apipro_2.1.0_docker_deploy.tar.gz`：
   ```bash
   mkdir -p /opt/sub2apipro && cd /opt/sub2apipro
   tar -xzf sub2apipro_2.1.0_docker_deploy.tar.gz --strip-components=1
   cp .env.example .env && chmod 600 .env
   ```
2. 生成随机高熵密钥：
   ```bash
   openssl rand -hex 32   # 用于 JWT_SECRET
   openssl rand -hex 32   # 用于 TOTP_ENCRYPTION_KEY
   openssl rand -base64 24 # 用于 POSTGRES_PASSWORD / REDIS_PASSWORD
   ```
3. 编辑 `/opt/sub2apipro/.env`，重点修改：
   ```dotenv
   IMAGE_REPO=ghcr.io/<你的GitHub小写用户名>/sub2apipro
   IMAGE_TAG=latest
   BIND_HOST=127.0.0.1
   SERVER_PORT=8080
   POSTGRES_USER=sub2apipro
   POSTGRES_DB=sub2apipro
   POSTGRES_PASSWORD=<强密码>
   REDIS_PASSWORD=<强密码>
   JWT_SECRET=<64位十六进制密钥>
   TOTP_ENCRYPTION_KEY=<64位十六进制密钥>
   ADMIN_EMAIL=admin@yourdomain.com
   ADMIN_PASSWORD=<管理员强密码>
   # 可选：后台检查私有仓库新版本提示
   UPDATE_GITHUB_REPO=<你的GitHub用户名>/sub2apipro
   UPDATE_GITHUB_TOKEN=<具备私有仓库只读权限的 PAT>
   ```

### 步骤 4：在宝塔 UI 启动编排
1. 打开宝塔面板 → **Docker → 编排 → 添加编排**。
2. 编排名称填 `sub2apipro`，导入 `/opt/sub2apipro/docker-compose.bt.yml`（宝塔会自动识别同目录 `.env`），点击确定启动。
3. 验证健康检查：
   ```bash
   curl -s http://127.0.0.1:8080/health
   # 预期返回: {"status":"ok"}
   ```

### 步骤 5：配置宝塔 Nginx 站点 HTTPS 反向代理（关键：关闭流式缓冲）
1. 宝塔 **网站 → 添加站点**，绑定域名并申请 SSL 证书。
2. 参考 `baota/http.conf` 和 `baota/site.conf` 合并反向代理配置，确保包含以下核心指令（否则 Playground 和 API 的 SSE 流式响应会卡顿）：
   ```nginx
   proxy_http_version 1.1;
   proxy_set_header Host $host;
   proxy_set_header X-Real-IP $remote_addr;
   proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
   proxy_set_header X-Forwarded-Proto $scheme;
   proxy_set_header Upgrade $http_upgrade;
   proxy_set_header Connection $vsve_connection;
   proxy_buffering off;
   proxy_cache off;
   proxy_read_timeout 600s;
   proxy_send_timeout 600s;
   ```

### 步骤 6：后续在宝塔 UI 面板直接更新镜像
以后你每发布一个新版本（例如 `v2.2.0`）：
1. 推送新标签 `git tag -a v2.2.0 -m "..." && git push origin v2.2.0`，等待 GitHub Actions 构建推送完成。
2. 在宝塔面板 **Docker → 编排** 中找到 `sub2apipro`，点击 **「更新镜像 / 拉取并重建」**（或在容器列表中点击 **「更新镜像」**）。
3. 宝塔会自动拉取最新 `ghcr.io/<owner>/sub2apipro:latest` 并平滑重启，`/opt/sub2apipro/data`、`postgres_data`、`redis_data` 数据全部保留且数据库自动执行增量迁移。

---

## 2. 方式二：标准 Docker Compose 命令行部署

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
