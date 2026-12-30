<p align="center">
  <img alt="VSVE Logo" src="./frontend/public/brand/vsve-logo-light.png" width="88" />
</p>

<h1 align="center">VSVE（<code>sub2apipro</code>）</h1>

<p align="center">
  <strong>极简生产级统一 AI 大模型 API 网关平台</strong><br />
  原生兼容 OpenAI · Anthropic · Gemini 协议 · 全局多币种展示 · 支持宝塔面板一键更新镜像
</p>

<p align="center">
  <a href="./README.md"><strong>English Documentation</strong></a> ·
  <a href="./deploy/MANUAL_DEPLOY.md"><strong>详细手动部署与宝塔更新教程</strong></a> ·
  <a href="./DEV_GUIDE.md"><strong>开发者架构指南</strong></a>
</p>

---

## 一、项目简介

**VSVE（仓库名 `sub2apipro`）** 是一套面向生产环境的独立二开统一大模型 API 网关。后端采用 **Go（Gin + Ent ORM + PostgreSQL + Redis）**，前端采用 **Vue 3（TypeScript + Tailwind CSS + Vite）**，通过 `go:embed` 编译为单文件可执行程序与多架构精简 Docker 镜像，容器名、数据卷与数据库默认与上游项目完全隔离。

### 核心功能一览

| 模块 | 核心特性 |
| --- | --- |
| **多协议统一网关** | 原生兼容 **OpenAI**（`/v1/chat/completions`、`/v1/responses`）、**Anthropic**（`/v1/messages`）与 **Google Gemini** 协议；内置多上游账号池智能调度、会话保持（Sticky Session）、提示词缓存折扣、复合分组倍率与实时 Token 精准计费。 |
| **极简门户、模型广场与站内变动** | 首页（`/`，含纯本地 `TextType` 代码打字机特效）、可筛选搜索的模型广场（`/pricing` 及控制台 6 列精简内嵌表，统一使用 1:1 本地官方品牌 SVG 图标、零外链 CDN）、**站内变动追踪**（顶栏快捷弹窗 + `/changes` 时间线 + 管理员清理工具）、快速接入（`/quickstart`）、接口文档（`/docs`）、实时服务状态（`/status`）。所有动效（`Line Spiral` 螺旋背景、`Pattern Waves` 黑曜石丝绸页脚、`Meta Balls` 液态融球、`TrueFocus`、`TechText`、`TextType`）均为**纯本地原生 WebGL2/WebGL/CSS 实现，零外部线上依赖**。 |
| **用户与管理控制台** | 在线 **Playground**（按当前 Key 实时拉取 `/v1/models`、SSE 流式输出 + 多模态图片内存透传与一键下载，**服务端不落盘保存媒体**）、全新 **API Key 表单与备注管理**、**CC Switch 跨平台模型级一键导入**（接入分组真实模型与 Claude 分层模型，兼容 Windows/macOS 与 v3.x/v4.x）、**钱包与多服务商支付系统**（易支付 V1 MD5 / 易支付 V2 RSA2 / 官方支付宝与微信 / Stripe / Airwallex 多实例并存拖拽排序、安全退役与事务级零负数扣款保护）、静默公告 60s 前台同步、后台全列表**拖拽排序**（账号、分组、用户、渠道、代理）、**本地/S3 自动备份与事务级 PostgreSQL 恢复**，以及完整的管理员运营与 Ops 监控后台。 |
| **全局多币种展示与多语言** | 数据库余额、额度与消费日志 100% 严格按 **USD** 记账结算；管理员可配置默认展示币种与人民币汇率，前端支持 11 种币种（外币自动拉取日参考汇率，仅作展示不参与支付结算）及简中/繁中/英/日/韩/德/俄/越按需切换。 |
| **认证弹层、内置头像与人机验证** | 前端弹层式登录/注册/找回密码（`?auth=login` / `?auth=register`）；内置 5 款系统头像（注册随机分配，个人中心可自由切换）；后台支持灵活切换 **Cloudflare Turnstile**、**极验行为验证第四代（GT4）** 与 **极验一键认证（OneLogin）**。 |
| **弱网加载与专属错误页** | 首屏零 JS 过渡动画 + 超过 260ms 自动触发的毛玻璃 `Meta Balls` 弱网加载遮罩 + 无卡片全屏毛玻璃错误状态页（`/error/403`、`/error/404`、`/error/500`、`/error/503` 与 `/loading`）+ 右下角带滚动进度环的「返回顶部」悬浮按钮。 |

---

## 部署和发布

推荐宝塔 Docker 单容器。按 [部署手册](deploy/MANUAL_DEPLOY.md) 配置镜像、管理员和反代。模板 deploy/docker-compose.bt.yml 默认将 /www/wwwroot/sub2apipro 挂到 /data，内置 PostgreSQL 17 和 Redis。升级前验证备份恢复，保留原镜像摘要和配置。多容器和 Linux 二进制所需的外部服务见 [部署方式](deploy/README.md)。

源码版本由 backend/cmd/server/VERSION 决定。使用 bash scripts/package-release.sh 生成平台二进制包、Docker 编排包及源码包。发布前对照 .github/workflows 核实版本标签、目标架构和镜像。开发与历史验收记录见 [文档索引](docs/README.md)。

## 文档索引

| 文档 | 说明 |
| --- | --- |
| [deploy/MANUAL_DEPLOY.md](./deploy/MANUAL_DEPLOY.md) | 中英双语完整手动部署手册（含宝塔 UI 面板更新、密钥配置、升级与备份） |
| [DEV_GUIDE.md](./DEV_GUIDE.md) | 开发者架构指南、定制模块清单、构建测试命令与防踩坑规范 |
| [UI 开发与多设备验收](./docs/UI_DEVELOPMENT.md) | 改界面前必读，覆盖既有组件复用、桌面、手机、平板与分屏回归 |
| [docs/PUSH_AND_RELEASE_SOP.md](./docs/PUSH_AND_RELEASE_SOP.md) | 独立推送与发布标准操作流程（多设备同步、冗余清理、文档整理、门禁与发版闭环） |
| [docs/README.md](./docs/README.md) | 全部专项文档、上线反馈与验收记录总索引 |
| [deploy/baota/README.md](./deploy/baota/README.md) | 宝塔 Nginx 反代性能调优与上线验收清单 |
| [deploy/DOCKER.md](./deploy/DOCKER.md) | Docker 镜像标签、环境变量与健康检查说明 |
| [docs/PAYMENT_CN.md](./docs/PAYMENT_CN.md) | 支付网关（含易支付 V1/V2、官方通道、Stripe、Airwallex）、服务商退役与订阅体系说明 |
| [docs/COMPOSITE_GROUPS.md](./docs/COMPOSITE_GROUPS.md) | 复合分组路由与权重调度说明 |
| [docs/mcp.md](./docs/mcp.md) | MCP 协议与 OAuth 授权文档 |
