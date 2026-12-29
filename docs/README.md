# VSVE 项目文档索引

源码版本以 `backend/cmd/server/VERSION` 为准，发布名为 `sub2apipro`。Go 模块路径、插件协议和历史迁移保留原名。线上实际版本请核对已部署的镜像摘要与服务 `/health` 信息，勿直接从源码或 `latest` 推断。

## 开发与推送规范

- [模型定价上线必检与每 7 天全量更新](PUSH_AND_RELEASE_SOP.md#model-pricing-gate) — 适用于同版本更新、配置变更、回滚和无发布周。

- [开发指南](../DEV_GUIDE.md) — 整体架构、VSVE 定制模块清单、常用构建/测试命令与防踩坑红线
- [推送与发布标准操作流程（SOP）](PUSH_AND_RELEASE_SOP.md) — **每次推送强制执行**（多设备同步、冗余代码清理、文档整理校准、本地全量门禁、三种推送模式审批与远端绿灯闭环）
- [前端入口与测试](../frontend/README.md) — 前端目录入口、核心路由、测试与内嵌构建约定
- [数据库迁移规范](../backend/migrations/README.md) — 迁移命名、`_notx.sql` 并发索引与 SHA256 不可变原则

## 部署与运维

- [部署方式入口](../deploy/README.md) — 宝塔单容器 / 标准 Compose / Linux 二进制选型对比
- [完整手动部署与宝塔更新手册](../deploy/MANUAL_DEPLOY.md) — 含截图的宝塔实操步骤、Compose 模板、源码编译与备份恢复
- [宝塔反向代理调优](../deploy/baota/README.md) — Nginx SSE 流式反代与上线验收清单
- [Docker 镜像与环境说明](../deploy/DOCKER.md) — GHCR 私有镜像拉取、卷挂载与健康检查

## 平台运营与智能体对接规范

- [平台命名规范与智能体上游对接手册（Markdown 权威版）](operations/NAMING_AND_UPSTREAM_SPEC.md) — 分组/渠道/账号命名规则、三层计费倍率口径、AI 对接新上游 6 步 SOP、Prompt 与 YAML 草案模板及可持续更新约定
- [平台命名规范与上游对接手册（HTML 离线查阅版）](operations/naming-and-upstream-spec.html) — 支持本地浏览器离线打开、关键词搜索、深浅色切换与一键命名生成器

## 核心专项说明

- [计费与支付配置指南（中文）](PAYMENT_CN.md) / [Payment Guide (EN)](PAYMENT.md) — 易支付 V1/V2、官方支付宝与微信、Stripe、Airwallex、多服务商排序、迁移 260 退役与 Webhook 安全
- [后台支付集成 API](ADMIN_PAYMENT_INTEGRATION_API.md) — 支付接口与集成参考
- [复合分组](COMPOSITE_GROUPS.md) — 复合分组调度与倍率机制
- [插件开发](PLUGIN_DEVELOPMENT.md) — 插件协议、打包与安全约定
- [MCP 集成](mcp.md) — MCP 协议与 OAuth 授权流程
- [异步图片任务](ASYNC_IMAGE_TASKS.md) — 异步生图任务与批处理说明
- `legal/`（[中文](legal/admin-compliance.zh.md) / [English](legal/admin-compliance.en.md)）— 前端加载的合规协议文本，修改前需核对产品展示

## 上线反馈与历史验收记录

- [12 月 26 日上线反馈修复与验收](FEEDBACK_2026_12_26.md) — 分组菜单滚轮修复、迁移 260 支付服务商退役、顶栏防重叠、静默公告 60s 同步及全量安全复核
- [上线反馈评审及本地验收范围](ONLINE_FEEDBACK_REVIEW_CN.md) — v2.1.3 ～ v2.1.6 演进、上游核心吞并、零负数扣款保护、本地备份加固与多币种记录
- [历史发布评审](RELEASE_REVIEW_CN.md) 与 [历史宝塔验收](BAOTA_RELEASE_CHECK_CN.md) — 仅记录当时版本与环境的结果；后续新版本发布仍须按 SOP 重新核查配置、迁移、价格同步、容量与备份恢复
