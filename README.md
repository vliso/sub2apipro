<p align="center">
  <img alt="VSVE Logo" src="./frontend/public/brand/vsve-logo-light.png" width="88" />
</p>

<h1 align="center">VSVE (<code>sub2apipro</code>)</h1>

<p align="center">
  <strong>Minimalist, Production-Grade Unified AI Model API Gateway</strong><br />
  Native OpenAI · Anthropic · Gemini Protocols · Multi-Currency Display · Baota &amp; Docker Ready
</p>

<p align="center">
  <a href="./README_CN.md"><strong>中文完整说明</strong></a> ·
  <a href="./deploy/MANUAL_DEPLOY.md"><strong>Manual Deployment &amp; Baota Guide</strong></a> ·
  <a href="./DEV_GUIDE.md"><strong>Developer Guide</strong></a>
</p>

---

## 1. Overview

**VSVE (`sub2apipro`)** is an independent, production-hardened AI API Gateway built with **Go (Gin + Ent ORM + PostgreSQL + Redis)** and **Vue 3 (TypeScript + Tailwind CSS + Vite)**. The frontend is embedded into the Go binary via `go:embed`, enabling single-binary or Docker deployment.

### Key Capabilities

| Module | Highlights |
| --- | --- |
| **Unified Multi-Protocol Gateway** | Native compatibility for **OpenAI** (`/v1/chat/completions`, `/v1/responses`), **Anthropic** (`/v1/messages`), and **Google Gemini** APIs with multi-upstream load balancing, sticky sessions, prompt-cache discounts, and transparent token billing. |
| **Minimalist Portal, Model Plaza & Site Changes** | Public landing page (`/`) with local `TextType` SDK code typewriter, searchable Model Plaza (`/pricing` & streamlined embedded 6-column console view) backed by unified 1:1 local official brand SVGs (zero CDN), automated **Site Changes** tracker (navbar popover + `/changes` timeline + admin cleanup), Quickstart (`/quickstart`), API Docs (`/docs`), and Live Service Status (`/status`). All visual effects (`Line Spiral`, `Pattern Waves`, `Meta Balls`, `TrueFocus`, `TechText`, `TextType`) are 100% locally implemented in native WebGL2/WebGL/CSS with zero external runtime dependencies. |
| **User & Admin Consoles** | Online **Playground** (live key-scoped `/v1/models`, SSE streaming + in-memory multimodal image passthrough, lightbox preview & 1-click download without server disk storage), redesigned **API Key Management** (notes, quick quota/expiry presets, collapsible advanced routing) with model-aware cross-OS **CC Switch** deep-link import (real group models, Claude tiers, Windows/macOS, v3.x/v4.x), **Wallet & Multi-Provider Checkout** (EasyPay V1 MD5, EasyPay V2 RSA2, direct Alipay/WeChat, Stripe, Airwallex with concurrent drag-order cards, safe provider retirement, and transactional zero-negative billing), live silent announcement sync, drag-and-drop admin ordering (accounts, groups, users, channels, proxies), **Local/S3 Backup & Transactional PostgreSQL Restore**, and full **Admin Ops & System Settings**. |
| **Multi-Currency Display & Multi-Locale** | All database balances, quotas, and token costs remain strictly settled in **USD**. Admins configure the default display currency (`site_currency`) & CNY rate (`site_currency_rate`); users switch among 11 display currencies (backed by cached reference FX rates, display-only) and on-demand regional locales without affecting backend ledger math. |
| **Auth, Avatars & Anti-Bot** | Modal login/registration (`?auth=login` / `?auth=register`), 5 built-in randomized avatars (`/avatars/tx01.jpg`–`tx05.jpg`) with profile picker, plus configurable **Cloudflare Turnstile**, **Geetest v4 Behavioral Captcha**, and **Geetest OneLogin**. |
| **Navigation & error pages** | The homepage skips loading effects. Other pages retain the startup animation and slow-network indicator. Preview at `/loading`. |

---

## Deployment and releases

The source version is **v0.2.34**. Back up the database and configuration and explicitly select the matching image tag. See the [upgrade and site verification guide](docs/UPGRADE.md) (Chinese).

Use the [deployment guide](deploy/MANUAL_DEPLOY.md) with deploy/docker-compose.bt.yml for Baota. The default container includes PostgreSQL 17 and Redis and mounts /www/wwwroot/sub2apipro at /data. Keep a tested backup and record the running image digest before upgrading. Standard Compose and native binaries use separate services.

The source version comes from backend/cmd/server/VERSION. Run bash scripts/package-release.sh to package binaries, Compose templates and sources. Match release tags to the source version and check .github/workflows for current build targets. See the [documentation index](docs/README.md) for development and release guides.

## Documentation Index

- **[README_CN.md](./README_CN.md)** — 完整中文项目说明与部署总览
- **[deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md)** — 详细手动部署教程（宝塔 Docker / 标准 Docker / Linux 二进制 / 源码编译）
- **[DEV_GUIDE.md](./DEV_GUIDE.md)** — VSVE 架构索引、定制模块清单、测试与开发防踩坑规范
- **[UI development and device checks](./docs/UI_DEVELOPMENT.md)** — Required workflow for UI changes, component reuse and cross-device verification (Chinese).
- **[docs/PUSH_AND_RELEASE_SOP.md](./docs/PUSH_AND_RELEASE_SOP.md)** — 标准推送与发布操作流程（SOP）
- **[docs/README.md](./docs/README.md)** — 完整项目文档与验收记录索引
- **[deploy/baota/README.md](./deploy/baota/README.md)** — 宝塔 Nginx 反代调优与生产验收清单
- **[docs/PAYMENT.md](./docs/PAYMENT.md)** / **[docs/PAYMENT_CN.md](./docs/PAYMENT_CN.md)** — 支付渠道（含 EasyPay V1/V2、官方通道、Stripe、Airwallex）与充值订阅体系说明
- **[docs/COMPOSITE_GROUPS.md](./docs/COMPOSITE_GROUPS.md)** — 复合分组调度说明
- **[docs/mcp.md](./docs/mcp.md)** — MCP 集成与 OAuth 授权文档

## License

See [LICENSE](./LICENSE).
