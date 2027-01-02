# VSVE (`sub2apipro`) 手动部署与宝塔更新教程 / Manual Deployment Guide

> **独立版本说明**：`sub2apipro` 默认采用 **All-in-One 智能单容器架构**（内置 VSVE + PostgreSQL 17 + Redis，零 `.env`、零手工密钥、单目录 `/data` 持久化），同时支持通过 `DATABASE_HOST` / `REDIS_HOST` 自动切换至外部独立数据库与 Redis 集群。

---

以下命令仅适用于命令行部署和源码构建。只使用宝塔面板时，请直接跳到 [宝塔面板可视化部署教程](BAOTA_VISUAL_TUTORIAL.md)，无需执行下面的命令。命令行章节中的 VERSION 指已下载发布包的版本号，不带 v 前缀，源码构建时从 backend/cmd/server/VERSION 读取。

## 目录 / Table of Contents
1. [方式一：宝塔 UI 面板极简单容器部署与一键更新（推荐，含实操截图）](#1-方式一宝塔-ui-面板极简单容器部署与一键更新推荐含实操截图)
2. [方式二：标准多容器 Docker Compose 命令行部署](#2-方式二标准多容器-docker-compose-命令行部署)
3. [方式三：Linux 单文件二进制 + Systemd 手动部署](#3-方式三linux-单文件二进制--systemd-手动部署)
4. [方式四：从源码手动编译与构建私有镜像](#4-方式四从源码手动编译与构建私有镜像)
5. [必改安全配置清单与备份恢复](#5-必改安全配置清单与备份恢复)
6. [English Quick Reference](#6-english-quick-reference)

---

## 1. 方式一：宝塔 UI 面板极简单容器部署与一键更新（推荐，含实操截图）

> **全程可视化入口**：如果你不想使用终端或粘贴 Compose 文件，请直接按 [宝塔面板可视化部署教程](BAOTA_VISUAL_TUTORIAL.md) 操作。那份教程通过宝塔的镜像、容器、网站、文件和浏览器页面完成同一套部署，并固定使用 `open.vsve.cn` 与 `0.2.34`。

### 步骤 1：生成 GitHub 访问令牌（PAT，仅首次）
1. 登录 GitHub，打开令牌创建页：https://github.com/settings/tokens/new
   （路径：右上角头像 → **Settings → Developer settings → Personal access tokens → Tokens (classic) → Generate new token (classic)**）
2. 勾选权限：
   - ✅ **`read:packages`（读取：包）** —— **必选！** 不勾无法拉取 `ghcr.io` 私有镜像
   - 不需要勾选 `repo`。本项目排除软件中心更新检测，镜像拉取只需要 `read:packages`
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

3. *（可选验证）* 可在宝塔 **Docker → 本地镜像 → 从仓库中拉取** 填 `sub2apipro:0.2.34` 验证拉取（**拉取后请勿点右侧「创建容器」，直接进入步骤 3 用容器编排启动**）：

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
    image: ghcr.io/vliso/sub2apipro:0.2.34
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

      # 管理员邮箱仅首次启动生效。留空会生成随机登录邮箱，填写时必须使用合法邮箱格式。
      - ADMIN_EMAIL=

      # 管理员密码仅首次启动生效。留空会生成随机密码，填写时须满足后端密码校验规则。
      - ADMIN_PASSWORD=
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
   > 教程截图或排障截图必须遮住管理员密码、GHCR PAT、JWT 密钥和数据库口令。编排编辑器中的环境变量可能以明文显示，截图前先移出敏感字段。

### 步骤 4：宝塔「反代容器」一步绑定域名与 HTTPS
1. 打开宝塔 **Docker → 网站 → 创建网站 → 反代容器**：
   - **域名**：填入 `open.vsve.cn`（需提前在 DNS 解析到服务器 IP）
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

### 步骤 4A：现场核对清单（宝塔面板）

完成反代后，在宝塔「终端」执行以下只读检查，确认当前入口和容器没有串线：

```bash
# 站点配置必须命中正确域名和应用端口
grep -nE 'server_name|proxy_pass|proxy_read_timeout|proxy_buffering|client_max_body_size' \
  /www/server/panel/vhost/nginx/open.vsve.cn.conf

# 容器必须绑定本机 8080，避免直接暴露应用端口
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}' | grep sub2apipro

# 本机健康检查
curl -fsS http://127.0.0.1:8080/health
```

预期结果如下：

```text
server_name open.vsve.cn;
proxy_pass http://127.0.0.1:8080;
proxy_read_timeout 600s;
127.0.0.1:8080->8080/tcp
{"status":"ok"}
```

公开版本验收使用固定镜像标签核对，不要把 `/health` 当版本接口。`/health` 只返回服务状态，版本应在登录后台后查看系统版本页。

### 步骤 5：日常运维 — 一键更新、单目录迁移与常见报错速查
- 更新前保存镜像摘要与编排参数，按第 5 节验证备份。安排停机窗口，重建后检查 /health、登录、价格及业务数据。
- 单容器迁移应在停机后复制完整挂载目录，保留权限和隐藏文件。先以相同版本在隔离环境恢复。外置数据库和 Redis 需另行迁移。

#### 固定版本切换与回滚

在宝塔「Docker → 容器编排 → sub2apipro → 编辑」中执行：

1. 复制并保存当前编排内容，记录当前镜像摘要：
   ```bash
   docker inspect --format '{{.Config.Image}} {{.Image}}' sub2apipro
   ```
2. 备份数据目录 `/www/wwwroot/sub2apipro`，保留备份时间和校验值。
3. 将镜像行改为 `ghcr.io/vliso/sub2apipro:0.2.34`，保存并点击「重建」。
4. 重建完成后检查容器状态、`/health`、登录页、模型调用和 SSE 首字响应。
5. 如果新容器异常，恢复原编排内容并重新「重建」，再执行同一组检查。

不要直接使用 `latest` 作为生产版本。固定标签便于回溯、备份和问题定位。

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
# 1. 解压 ZIP 部署包
unzip sub2apipro_${VERSION}_docker_deploy.zip
cd sub2apipro_${VERSION}_docker_deploy
cp .env.example .env && chmod 600 .env
nano .env   # 核对 IMAGE_REPO 和 IMAGE_TAG，配置密码、JWT_SECRET 和 TOTP_ENCRYPTION_KEY

# 2. 登录私有 GHCR
echo "<GITHUB_PAT>" | docker login ghcr.io -u <你的GitHub用户名> --password-stdin

# 3. 启动服务（命名卷模式）
docker compose up -d
# 或本地目录挂载模式（更方便整目录迁移）：
# docker compose -f docker-compose.local.yml up -d

# 4. 查看日志与健康检查
docker compose logs -f sub2apipro
curl -s http://127.0.0.1:8080/health

# 5. 后续升级前先备份，在原 .env 中将 IMAGE_TAG 改为已发布的目标版本号，保留原密钥
docker compose pull sub2apipro && docker compose up -d sub2apipro
```

---

## 3. 方式三：Linux 单文件二进制 + Systemd 手动部署

适用于已独立安装 PostgreSQL 16+ 与 Redis 7+ 的 Linux 服务器：

```bash
# 1. 创建独立目录与专用非 root 用户
sudo mkdir -p /opt/sub2apipro/data
sudo tar -xzf sub2apipro_${VERSION}_linux_amd64.tar.gz -C /opt/sub2apipro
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

## 4. 方式四：从仓库源码手动编译与构建私有镜像

环境要求：**Go 1.27+**、**Node.js 20+**、**pnpm 9+**。

```bash
git clone --branch v${VERSION} --depth 1 https://github.com/vliso/sub2apipro.git sub2apipro-${VERSION}-src
cd sub2apipro-${VERSION}-src

VERSION=$(cat backend/cmd/server/VERSION)
# 1. 编译前端（自动执行中英文 i18n 完整性校验 + TypeScript 类型检查 + Vite 打包）
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build

# 2. 编译内嵌前端的单文件服务端（目标 Linux amd64）
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -tags embed -trimpath \
  -ldflags="-s -w -X main.Version=${VERSION} -X main.BuildType=release -X main.UpdateRepo=vliso/sub2apipro" \
  -o bin/sub2apipro ./cmd/server

# 3. 可选：在有 Docker 的机器上直接构建并推送多架构镜像
cd ..
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-arg VERSION=${VERSION} \
  --build-arg UPDATE_REPO=vliso/sub2apipro \
  -t ghcr.io/vliso/sub2apipro:${VERSION} \
  -t ghcr.io/vliso/sub2apipro:latest \
  --push .
```

---

## 5. 必改安全配置清单与备份恢复

1. 单容器会在 /data/app/.secrets 保存自动生成的密钥。备份整个 /data，并单独保管编排中显式设置的密钥。标准 Compose 请固定 .env 中的 JWT_SECRET 和 TOTP_ENCRYPTION_KEY。
2. 将数据库和 Redis 保留在内网。备份文件和运行配置应存放在网站无法访问的位置。
3. 单容器使用内置服务时，先停止容器并确认数据库已停止，再完整备份宿主机挂载目录。多容器或外置服务需分别备份应用卷、PostgreSQL 和 Redis。备份工具应匹配数据库版本。
4. 在隔离环境用原版本恢复，核对 /health、账号、账单和价格，再试升级。若涉及数据库迁移，回退时需使用原版本兼容的数据快照。

## 6. English Quick Reference

Use docker-compose.bt.yml for Baota. Replace the initial admin placeholders, persist /data and proxy HTTPS to 127.0.0.1:8080. Standard Compose uses separate database and Redis services. Native Linux bundles include deploy/sub2apipro.service. Keep the exact image digest and test a full restore before upgrading.
