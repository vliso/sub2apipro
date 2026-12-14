<p align="center">
  <img alt="VSVE Logo" src="./frontend/public/brand/vsve-logo-light.png" width="88" />
</p>

<h1 align="center">VSVE (<code>sub2apipro</code>)</h1>

<p align="center">
  <strong>Minimalist, Production-Grade Unified AI Model API Gateway — v2.1.0</strong><br />
  Native OpenAI · Anthropic · Gemini Protocols · Multi-Currency Ledger · Baota &amp; Docker Ready
</p>

<p align="center">
  <a href="./README_CN.md"><strong>中文完整说明</strong></a> ·
  <a href="./deploy/MANUAL_DEPLOY.md"><strong>Manual Deployment &amp; Baota Guide</strong></a> ·
  <a href="./DEV_GUIDE.md"><strong>Developer Guide</strong></a>
</p>

---

## 1. Overview

**VSVE (`sub2apipro`)** is an independent, production-hardened AI API Gateway built with **Go (Gin + Ent ORM + PostgreSQL + Redis)** and **Vue 3 (TypeScript + Tailwind CSS + Vite)**. The frontend is embedded into the Go binary via `go:embed`, enabling zero-dependency single-binary or Docker container deployment.

### Key Capabilities

| Module | Highlights |
| --- | --- |
| **Unified Multi-Protocol Gateway** | Native compatibility for **OpenAI** (`/v1/chat/completions`, `/v1/responses`), **Anthropic** (`/v1/messages`), and **Google Gemini** APIs with multi-upstream load balancing, sticky sessions, prompt-cache discounts, and transparent token billing. |
| **Minimalist Portal & Model Plaza** | Public landing page (`/`), searchable Model Plaza (`/pricing`), Quickstart (`/quickstart`), API Docs (`/docs`), and Live Service Status (`/status`). All visual effects (`Line Spiral`, `Pattern Waves`, `Meta Balls`, `TrueFocus`, `TechText`) are 100% locally implemented in native WebGL2/WebGL/CSS with zero external runtime dependencies. |
| **User & Admin Consoles** | Online **Playground** (SSE streaming + in-memory multimodal image passthrough, lightbox preview & 1-click download without storing media on server disk), **API Key Management**, **Usage Logs**, **Channel Status**, **Wallet Management** (balance sparkline, recharge, billing history, redeem codes, referrals), and full **Admin Ops & System Settings**. |
| **Multi-Currency Display (USD-Ledger Safe)** | All database balances, quotas, and token costs remain strictly settled in **USD**. Admins configure the default display currency (`site_currency`) & rate (`site_currency_rate`); users switch among 11 currencies in the navbar without affecting backend ledger math. |
| **Auth, Avatars & Anti-Bot** | Modal login/registration (`?auth=login` / `?auth=register`), 5 built-in randomized avatars (`/avatars/tx01.jpg`–`tx05.jpg`) with profile picker, plus configurable **Cloudflare Turnstile**, **Geetest v4 Behavioral Captcha**, and **Geetest OneLogin**. |
| **Resilient Loading & Error UX** | Zero-JS pre-mount splash loader, slow-network frosted-glass `Meta Balls` route loader, dedicated cardless frosted-glass error pages (`/error/403`, `/error/404`, `/error/500`, `/error/503`, `/loading`), and floating Back-to-Top button with scroll progress ring. |

---

## 2. Release Packages (`v2.1.0`)

Each release ships complete archives for every deployment scenario plus SHA-256 verification (`checksums.txt`):

| Archive | Contents & Target Scenario |
| --- | --- |
| `sub2apipro_2.1.0_linux_amd64.tar.gz`<br>`sub2apipro_2.1.0_linux_arm64.tar.gz` | Pre-built Linux single binary (`sub2apipro` with embedded UI), fallback pricing JSON, `config.example.yaml`, `sub2apipro.service` (Systemd), Baota Nginx configs, and manual deployment guide. |
| `sub2apipro_2.1.0_darwin_arm64.tar.gz`<br>`sub2apipro_2.1.0_windows_amd64.zip` | Pre-built macOS (Apple Silicon) and Windows (x64) single binaries + configuration templates. |
| `sub2apipro_2.1.0_docker_deploy.tar.gz` / `.zip` | Ready-to-run Docker & Baota Panel Compose bundle (`docker-compose.yml`, `docker-compose.bt.yml`, `docker-compose.local.yml`, `.env.example`, `Caddyfile`, `baota/` Nginx configs, `MANUAL_DEPLOY.md`). |
| `sub2apipro_2.1.0_source.tar.gz` / `.zip` | Clean full source code archive (excludes `.git`, `node_modules`, build caches, and local secrets) for custom builds or auditing. |
| **Container Image (GHCR)** | Multi-arch (`linux/amd64` + `linux/arm64`): `ghcr.io/<owner>/sub2apipro:2.1.0` and `:latest`. |

---

## 3. Manual Deployment Quickstart

> For complete step-by-step instructions (including Baota private GHCR auth, Nginx SSE reverse proxy, backups, and troubleshooting), see **[deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md)** and **[README_CN.md](./README_CN.md)**.

### Method A: All-in-One Single-Container (Recommended — Zero `.env`, Baota Panel 1-Click Update)

The container image bundles **VSVE + embedded PostgreSQL 17 + embedded Redis** and automatically generates & persists `JWT_SECRET`, `TOTP_ENCRYPTION_KEY`, and `POSTGRES_PASSWORD` in `/data/app/.secrets` on first run. All state lives in one mounted folder (`/data`).

1. **Create a GitHub Personal Access Token (PAT)** (first time only):
   - Open https://github.com/settings/tokens/new (`Tokens (classic)`) and check **`read:packages`** (required to pull private GHCR images; optionally check `repo` for private release update checks).

   ![GitHub Classic PAT Scopes](./docs/screenshots/baota/01-github-pat-scopes.jpg)

2. **Add Private GHCR Registry in Baota UI & Login via Terminal**:
   - Open Baota Panel → **Docker → Registry (仓库) → Add Registry**: set URL `ghcr.io`, Username & Namespace `vliso` (your GitHub username), Password `<your-ghp-token>`.

   ![Baota Add GHCR Registry](./docs/screenshots/baota/02-baota-add-registry.png)

   - **Important (avoids `unauthorized` in Compose)**: Baota's UI registry credentials are not always synced to `/root/.docker/config.json`. Open Baota **Terminal** and run once:
     ```bash
     docker login ghcr.io -u vliso
     ```
     Paste your `ghp_...` PAT when prompted for `Password:` (input is hidden on Linux) until you see **`Login Succeeded`**:

   ![Baota Terminal Docker Login](./docs/screenshots/baota/03-baota-terminal-docker-login.png)

   - *(Optional)* Test pulling `sub2apipro:latest` in Baota **Local Images → Pull from Registry** (do not click "Create Container" — proceed to Step 3 Compose):

   ![Baota Pull Image Modal](./docs/screenshots/baota/04-baota-pull-image.png)

   ![Baota Local Images List](./docs/screenshots/baota/05-baota-local-images.png)

3. **Paste Compose YAML in Baota UI (`Docker → Compose → Edit`)**:
   ```yaml
   services:
     sub2apipro:
       image: ghcr.io/vliso/sub2apipro:latest
       container_name: sub2apipro
       pull_policy: always
       restart: unless-stopped

       ports:
         # Loopback only for Nginx/Baota reverse proxy; use "8080:8080" for direct IP access
         - "127.0.0.1:8080:8080"

       volumes:
         # All persistent data (app, secrets, PostgreSQL, Redis); keep ":/data" unchanged
         - /www/wwwroot/sub2apipro:/data

       environment:
         - TZ=Asia/Shanghai

         # Admin email (first boot only; valid email format required, no spaces; omit to auto-generate)
         - ADMIN_EMAIL=admin@example.com

         # Admin password (first boot only; 8-72 chars, ASCII letters/digits recommended, avoid "$"; omit to auto-generate)
         - ADMIN_PASSWORD=ChangeMe123456
   ```
   - **Auto-generated credentials**: If you omit `ADMIN_EMAIL` or `ADMIN_PASSWORD`, run this single command to retrieve them:
     ```bash
     docker logs sub2apipro 2>&1 | grep "Generated admin"
     ```
     ```text
     Generated admin email (login username): admin-xxxxxx@sub2api.local   <-- Admin email
     Generated admin password (one-time):    xxxxxxxxxxxxxxxxxxxxxxxx     <-- Admin password
     ```

4. **Bind Domain & HTTPS via Baota Reverse Proxy Container**:
   - Open Baota **Docker → Website → Create Site → Reverse Proxy Container (反代容器)**, enter your domain, select container **`sub2apipro`** and port **`8080`**:

   ![Baota Reverse Proxy Container](./docs/screenshots/baota/06-baota-reverse-proxy-container.png)

   - Enable Let's Encrypt **SSL** (Force HTTPS), and add `proxy_buffering off;`, `proxy_read_timeout 600s;`, and `client_max_body_size 256m;` in the site's Nginx config for smooth AI SSE streaming.
   - **Upgrade**: click **Update / Pull & Rebuild** in Baota UI — graceful shutdown flushes Redis & PostgreSQL cleanly with zero data loss.
   - **Migration**: archive `/www/wwwroot/sub2apipro`, move to any new server, run `docker login ghcr.io`, paste the same YAML, done.
   - **External DB/Redis**: set `DATABASE_HOST` and/or `REDIS_HOST` to automatically bypass the embedded instances.

### Method B: Standard Docker Compose (CLI)

```bash
tar -xzf sub2apipro_2.1.0_docker_deploy.tar.gz
cd sub2apipro_2.1.0_docker_deploy
cp .env.example .env && chmod 600 .env
# Edit .env (set IMAGE_REPO, POSTGRES_PASSWORD, JWT_SECRET, TOTP_ENCRYPTION_KEY)

# Login once for private GHCR images
echo "<GITHUB_PAT>" | docker login ghcr.io -u <your-github-username> --password-stdin

docker compose up -d
docker compose logs -f sub2apipro
```

### Method C: Linux Single Binary + Systemd

```bash
sudo mkdir -p /opt/sub2apipro/data /opt/sub2apipro/resources/model-pricing
tar -xzf sub2apipro_2.1.0_linux_amd64.tar.gz -C /opt/sub2apipro
sudo useradd -r -s /sbin/nologin sub2apipro || true
sudo chown -R sub2apipro:sub2apipro /opt/sub2apipro
sudo cp /opt/sub2apipro/deploy/sub2apipro.service /etc/systemd/system/sub2apipro.service
sudo systemctl daemon-reload && sudo systemctl enable --now sub2apipro
```
> On first launch without `config.yaml`, open `http://127.0.0.1:8080` (via SSH tunnel) to complete the Setup Wizard and connect your PostgreSQL 16+ & Redis 7+ instances.

### Method D: Manual Build from Source

```bash
# Prerequisites: Go 1.27+, Node.js 20+, pnpm 9+, PostgreSQL 16+, Redis 7+
tar -xzf sub2apipro_2.1.0_source.tar.gz
cd sub2apipro-2.1.0-src

# 1. Build frontend (i18n check + typecheck + Vite bundle -> backend/internal/web/dist)
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build

# 2. Build embedded single binary
cd backend
CGO_ENABLED=0 go build -tags embed -trimpath \
  -ldflags="-s -w -X main.Version=2.1.0 -X main.BuildType=release" \
  -o bin/sub2apipro ./cmd/server

# 3. Run or build your own Docker image
./bin/sub2apipro --version
# Or build Docker image locally:
docker build -t ghcr.io/<your-github-username>/sub2apipro:2.1.0 --build-arg VERSION=2.1.0 .
```

---

## 4. Private GitHub Automated Release Workflow

This repository ships a ready-to-use GitHub Actions workflow (`.github/workflows/release.yml`):

1. Push this codebase to your private GitHub repository `https://github.com/<owner>/sub2apipro`.
2. Verify `backend/cmd/server/VERSION` matches the release tag (e.g. `2.1.0`).
3. Create and push an annotated tag:
   ```bash
   git tag -a v2.1.0 -m "VSVE (sub2apipro) v2.1.0 initial independent release"
   git push origin v2.1.0
   ```
4. GitHub Actions automatically:
   - Builds the frontend & multi-OS binaries (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`)
   - Builds and pushes multi-arch Docker images to `ghcr.io/<owner>/sub2apipro:2.1.0` & `:latest`
   - Packages `docker_deploy` and clean `source` archives + `checksums.txt` into the GitHub Release.

---

## 5. Documentation Index

- **[README_CN.md](./README_CN.md)** — 完整中文项目说明与部署总览
- **[deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md)** — 详细手动部署教程（宝塔 Docker / 标准 Docker / Linux 二进制 / 源码编译）
- **[DEV_GUIDE.md](./DEV_GUIDE.md)** — VSVE 架构索引、定制模块清单、测试与开发防踩坑规范
- **[deploy/baota/README.md](./deploy/baota/README.md)** — 宝塔 Nginx 反代调优与生产验收清单
- **[docs/PAYMENT_CN.md](./docs/PAYMENT_CN.md)** — 支付渠道与充值订阅体系说明
- **[docs/COMPOSITE_GROUPS.md](./docs/COMPOSITE_GROUPS.md)** — 复合分组调度说明
- **[docs/mcp.md](./docs/mcp.md)** — MCP 集成与 OAuth 授权文档

## License

See [LICENSE](./LICENSE).
