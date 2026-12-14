<p align="center">
  <img alt="VSVE Logo" src="./frontend/public/brand/vsve-logo-light.png" width="88" />
</p>

<h1 align="center">VSVE（<code>sub2apipro</code>）</h1>

<p align="center">
  <strong>极简生产级统一 AI 大模型 API 网关平台 — v2.1.0 独立二开版</strong><br />
  原生兼容 OpenAI · Anthropic · Gemini 协议 · 全局多币种展示 · 支持宝塔面板一键更新镜像
</p>

<p align="center">
  <a href="./README.md"><strong>English Documentation</strong></a> ·
  <a href="./deploy/MANUAL_DEPLOY.md"><strong>详细手动部署与宝塔更新教程</strong></a> ·
  <a href="./DEV_GUIDE.md"><strong>开发者架构指南</strong></a>
</p>

---

## 一、项目简介

**VSVE（仓库名 `sub2apipro`，版本 `v2.1.0`）** 是一套面向生产环境的独立二开统一大模型 API 网关。后端采用 **Go（Gin + Ent ORM + PostgreSQL 16/18 + Redis 7/8）**，前端采用 **Vue 3（TypeScript + Tailwind CSS + Vite）**，通过 `go:embed` 编译为单文件可执行程序与多架构精简 Docker 镜像，容器名、数据卷与数据库默认与上游项目完全隔离。

### 核心功能一览

| 模块 | 核心特性 |
| --- | --- |
| **多协议统一网关** | 原生兼容 **OpenAI**（`/v1/chat/completions`、`/v1/responses`）、**Anthropic**（`/v1/messages`）与 **Google Gemini** 协议；内置多上游账号池智能调度、会话保持（Sticky Session）、提示词缓存折扣、复合分组倍率与实时 Token 精准计费。 |
| **极简门户与模型广场** | 首页（`/`）、可筛选搜索的模型广场（`/pricing`）、快速接入（`/quickstart`）、接口文档（`/docs`）、实时服务状态（`/status`）。所有动效（`Line Spiral` 螺旋背景、`Pattern Waves` 黑曜石丝绸页脚、`Meta Balls` 液态融球、`TrueFocus`、`TechText`）均为**纯本地原生 WebGL2/WebGL/CSS 实现，零外部线上依赖**。 |
| **用户与管理控制台** | 在线 **Playground**（SSE 流式输出 + 多模态图片内存透传、灯箱预览与本地一键下载，**服务端不落盘保存媒体**）、API Key 管理、使用日志、渠道状态、**钱包管理**（首屏一屏完整呈现：30 天余额走势 + 充值 + 账单 + 兑换码 + 邀请）、以及完整的管理员运营与 Ops 监控后台。 |
| **全局多币种展示（后端 USD 账本隔离）** | 数据库余额、额度与消费日志 100% 严格按 **USD** 记账结算；管理员可在后台「系统设置」配置默认展示币种（如 USD/CNY）及汇率，前端顶栏支持 11 种币种实时切换，绝不影响后端账务精度。 |
| **认证弹层、内置头像与人机验证** | 前端弹层式登录/注册/找回密码（`?auth=login` / `?auth=register`）；内置 5 款系统头像（注册随机分配，个人中心可自由切换）；后台支持灵活切换 **Cloudflare Turnstile**、**极验行为验证第四代（GT4）** 与 **极验一键认证（OneLogin）**。 |
| **弱网加载与专属错误页** | 首屏零 JS 过渡动画 + 超过 260ms 自动触发的毛玻璃 `Meta Balls` 弱网加载遮罩 + 无卡片全屏毛玻璃错误状态页（`/error/403`、`/error/404`、`/error/500`、`/error/503` 与 `/loading`）+ 右下角带滚动进度环的「返回顶部」悬浮按钮。 |

---

## 二、`v2.1.0` 发布包清单

每个正式版本均同时提供以下全套压缩包，并附带 `checksums.txt`（SHA-256 校验）：

| 发布文件 | 包含内容与适用场景 |
| --- | --- |
| `sub2apipro_2.1.0_linux_amd64.tar.gz`<br>`sub2apipro_2.1.0_linux_arm64.tar.gz` | **Linux 预编译单文件部署包**（x86_64 / ARM64）：含内嵌前端的 `sub2apipro` 单文件程序、备用价表、`config.example.yaml`、`sub2apipro.service`（Systemd 守护模板）、宝塔 Nginx 配置模板与手动部署教程。 |
| `sub2apipro_2.1.0_darwin_arm64.tar.gz`<br>`sub2apipro_2.1.0_windows_amd64.zip` | **macOS（Apple Silicon）/ Windows（x64）单文件部署包**：开箱即用，适合本地调试与私有环境部署。 |
| `sub2apipro_2.1.0_docker_deploy.tar.gz`<br>`sub2apipro_2.1.0_docker_deploy.zip` | **Docker / 宝塔面板编排部署包**：含 `docker-compose.bt.yml`（宝塔专用）、`docker-compose.yml`（标准命名卷）、`docker-compose.local.yml`（本地目录挂载）、`.env.example`、`Caddyfile`、`baota/` 反代配置与 `MANUAL_DEPLOY.md`。 |
| `sub2apipro_2.1.0_source.tar.gz`<br>`sub2apipro_2.1.0_source.zip` | **纯净源代码压缩包**：已剔除 `.git`、`node_modules`、编译缓存与本地敏感配置，适合独立二次开发、安全审计与自行构建镜像。 |
| **GitHub 容器镜像（GHCR）** | 多架构镜像（`linux/amd64` + `linux/arm64`）：`ghcr.io/<你的GitHub用户名>/sub2apipro:2.1.0` 及 `:latest`。 |

---

## 三、手动部署教程总览

> 更详尽的故障排查、密钥生成、数据备份/恢复与回滚操作，请查阅 **[deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md)**。

### 方式一：宝塔面板极简单容器部署与一键更新（推荐，零 `.env`、零手工密钥）

镜像采用 **All-in-One 智能单容器架构**，内置 **VSVE + PostgreSQL 17 + Redis**，首次启动自动生成并持久化 `JWT_SECRET` / `TOTP_ENCRYPTION_KEY` / `POSTGRES_PASSWORD` 到 `/data/app/.secrets`，所有数据集中在宿主机单个目录，**迁移只需打包一个文件夹，更新只需在宝塔点一下更新镜像**。

#### 第 1 步：生成 GitHub 访问令牌（PAT）
1. 登录 GitHub，打开令牌创建页：https://github.com/settings/tokens/new （或 `Settings → Developer settings → Personal access tokens → Tokens (classic) → Generate new token (classic)`）。
2. 权限必须勾选 **`read:packages`（读取：包）**（不勾无法拉取私有镜像）；如需后台检测更新可顺手勾选 **`repo`（仓库）**，生成后立刻复制保存 `ghp_...` 令牌：

![GitHub 生成 Classic PAT 权限勾选示意](./docs/screenshots/baota/01-github-pat-scopes.jpg)

#### 第 2 步：在宝塔添加私有仓库并完成系统 Docker 登录（必看避坑！）
1. **添加宝塔仓库**：打开宝塔面板 **Docker → 仓库 → 添加仓库**，按下方填写（`命名空间` 填你的 GitHub 小写用户名，如 `vliso`）：

![宝塔 Docker 添加 GHCR 私有仓库界面](./docs/screenshots/baota/02-baota-add-registry.png)

2. **关键必做 — 宝塔终端登录系统 Docker**：
   > 宝塔 UI 里添加的「仓库」仅存储在宝塔自身配置中，而 **容器编排（Docker Compose）** 读取的是系统 `/root/.docker/config.json`。**如果不执行下面这行命令，容器编排拉取镜像会报 `unauthorized`！**

   打开宝塔左侧 **「终端」**，执行（将 `vliso` 替换为你的 GitHub 用户名）：
   ```bash
   docker login ghcr.io -u vliso
   ```
   提示 `Password:` 时粘贴真实 `ghp_...` 令牌并回车（Linux 输密码不显示星号属正常现象），看到 **`Login Succeeded`** 即永久生效：

![宝塔终端执行 docker login ghcr.io 登录成功示意](./docs/screenshots/baota/03-baota-terminal-docker-login.png)

3. *（可选验证）* 在宝塔 **Docker → 本地镜像 → 从仓库中拉取** 填 `sub2apipro:latest` 测试拉取（**拉取后勿点右侧「创建容器」，直接走第 3 步容器编排**）：

![宝塔拉取私有镜像弹窗](./docs/screenshots/baota/04-baota-pull-image.png)

![宝塔本地镜像列表确认已拉取成功](./docs/screenshots/baota/05-baota-local-images.png)

#### 第 3 步：在宝塔「容器编排」粘贴模板一键启动（无需上传压缩包、无需 `.env`）
1. 打开宝塔 **Docker → 容器编排 → 添加容器编排**，编排名称填 `sub2apipro`，**来源选「编辑」**，下方 `.env内容` 留空，粘贴以下模板（仅需修改最后两行邮箱与密码）点 **确定**：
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
   输出结果里 **冒号后面** 就是你的管理员账号和密码：
   ```text
   Generated admin email (login username): admin-xxxxxx@sub2api.local   <-- 管理员账号
   Generated admin password (one-time):    xxxxxxxxxxxxxxxxxxxxxxxx     <-- 管理员密码
   ```
   > 也可在宝塔 **Docker → 容器** 找到 `sub2apipro`，点右侧 **「日志」** 查看同样两行。

#### 第 4 步：宝塔「反代容器」一步绑定域名与 HTTPS
1. 打开宝塔 **Docker → 网站 → 创建网站 → 反代容器**，填入域名，容器选 **`sub2apipro`**、端口选 **`8080`**，点 **确认** 一步到位：

![宝塔 Docker 网站反代容器一键绑定域名](./docs/screenshots/baota/06-baota-reverse-proxy-container.png)

2. 进该站点 **SSL** 申请 Let's Encrypt 免费证书并开启 **强制 HTTPS**。
3. 进该站点 **配置文件**，在反代 `location` 块中补充以下 3 行后保存（防止 AI 流式输出卡顿）：
   ```nginx
   proxy_buffering off;
   proxy_read_timeout 600s;
   client_max_body_size 256m;
   ```

#### 日常运维：一键更新、极简迁移与外置库扩展
- **一键更新**：推送新版本标签待 GitHub Actions 完成后，在宝塔 **Docker → 容器编排** 点 **「更新 / 拉取最新镜像并重建」**，容器优雅落盘停库后无缝启动新版本，数据零丢失。
- **极简迁移**：停止容器 → 打包 `/www/wwwroot/sub2apipro` 这 **1 个目录**拷到新服务器 → 执行一次 `docker login ghcr.io -u <用户名>` → 贴同样 YAML 启动即可原样复活。
- **外置数据库扩展**：如需连接外部 PostgreSQL / Redis，只需在 `environment` 中补充 `DATABASE_HOST` / `REDIS_HOST`，容器会自动跳过内置库并直连外部集群。
- **常见报错速查**：详见 **[deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md)**。

---

### 方式二：标准 Docker Compose 手动部署（命令行）

```bash
tar -xzf sub2apipro_2.1.0_docker_deploy.tar.gz
cd sub2apipro_2.1.0_docker_deploy
cp .env.example .env && chmod 600 .env
# 编辑 .env，填入 IMAGE_REPO、数据库密码、JWT_SECRET、TOTP_ENCRYPTION_KEY 等

# 登录私有 GHCR（仅首次）
echo "<GITHUB_PAT>" | docker login ghcr.io -u <你的GitHub用户名> --password-stdin

# 启动（命名卷模式使用 docker-compose.yml；本地目录模式加 -f docker-compose.local.yml）
docker compose up -d
docker compose logs -f sub2apipro

# 后续升级镜像
docker compose pull sub2apipro && docker compose up -d sub2apipro
```

---

### 方式三：Linux 单文件二进制 + Systemd 手动部署（无需 Docker）

适用于已有 PostgreSQL 16+ 和 Redis 7+ 的 Linux 服务器或宝塔进程守护：

```bash
# 1. 解压并创建专用运行用户
sudo mkdir -p /opt/sub2apipro/data
sudo tar -xzf sub2apipro_2.1.0_linux_amd64.tar.gz -C /opt/sub2apipro
sudo useradd -r -s /sbin/nologin sub2apipro || true
sudo chown -R sub2apipro:sub2apipro /opt/sub2apipro

# 2. 注册 Systemd 服务并启动
sudo cp /opt/sub2apipro/deploy/sub2apipro.service /etc/systemd/system/sub2apipro.service
sudo systemctl daemon-reload
sudo systemctl enable --now sub2apipro
sudo systemctl status sub2apipro
```
首次无 `config.yaml` 启动时会自动进入初始化向导，通过 SSH 端口转发 `ssh -N -L 18080:127.0.0.1:8080 user@server` 在本地访问 `http://127.0.0.1:18080` 完成数据库、Redis 与管理员初始化。

---

### 方式四：源码手动编译与自建镜像

```bash
# 依赖环境：Go 1.27+、Node.js 20+、pnpm 9+
tar -xzf sub2apipro_2.1.0_source.tar.gz
cd sub2apipro-2.1.0-src

# 1. 编译前端（自动执行 i18n 完整性校验 + TypeScript 类型检查 + Vite 打包）
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build

# 2. 编译内嵌前端的单文件 Go 服务端
cd backend
CGO_ENABLED=0 go build -tags embed -trimpath \
  -ldflags="-s -w -X main.Version=2.1.0 -X main.BuildType=release" \
  -o bin/sub2apipro ./cmd/server
./bin/sub2apipro --version

# 3. 或在本地/CI 直接构建你自己的 Docker 镜像并推送到 GHCR
cd ..
docker build \
  --build-arg VERSION=2.1.0 \
  --build-arg UPDATE_REPO=<你的GitHub用户名>/sub2apipro \
  -t ghcr.io/<你的GitHub用户名>/sub2apipro:2.1.0 \
  -t ghcr.io/<你的GitHub用户名>/sub2apipro:latest .
docker push ghcr.io/<你的GitHub用户名>/sub2apipro:2.1.0
docker push ghcr.io/<你的GitHub用户名>/sub2apipro:latest
```

---

## 四、推送到 GitHub 私有仓库并自动发布 `v2.1.0`

将本仓库关联到你自己的 GitHub 私有仓库 `sub2apipro` 后，只需打标签即可触发 `.github/workflows/release.yml` 全自动发布多架构 GHCR 镜像和全套 Release 压缩包：

```bash
# 1. 将 origin 切换为你自己的私有仓库
git remote set-url origin https://github.com/<你的GitHub用户名>/sub2apipro.git
git push -u origin main

# 2. 推送 v2.1.0 标签触发自动构建镜像与发布压缩包
git tag -a v2.1.0 -m "VSVE (sub2apipro) v2.1.0 独立生产版发布"
git push origin v2.1.0
```

> 本地也可以随时运行 `bash scripts/package-release.sh --version 2.1.0` 一键离线打包全部部署压缩包与源码包。

---

## 五、文档索引

| 文档 | 说明 |
| --- | --- |
| [deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md) | 中英双语完整手动部署手册（含宝塔 UI 面板更新、密钥配置、升级与备份） |
| [DEV_GUIDE.md](./DEV_GUIDE.md) | 开发者架构指南、定制模块清单、构建测试命令与防踩坑规范 |
| [deploy/baota/README.md](./deploy/baota/README.md) | 宝塔 Nginx 反代性能调优与上线验收清单 |
| [deploy/DOCKER.md](./deploy/DOCKER.md) | Docker 镜像标签、环境变量与健康检查说明 |
| [docs/PAYMENT_CN.md](./docs/PAYMENT_CN.md) | 支付网关、充值订单与订阅体系说明 |
| [docs/COMPOSITE_GROUPS.md](./docs/COMPOSITE_GROUPS.md) | 复合分组路由与权重调度说明 |
| [docs/mcp.md](./docs/mcp.md) | MCP 协议与 OAuth 授权文档 |
