# VSVE 项目文档

源码版本以 `backend/cmd/server/VERSION` 为准。发布名为 `sub2apipro`。Go 模块路径、插件协议和历史迁移保留原名。线上版本请核对已部署的镜像摘要和服务版本，勿从源码或 latest 推断。

- 开发请先读 [开发指南](../DEV_GUIDE.md) 和 [前端入口与测试](../frontend/README.md)。
- 发布请读 [部署方式](../deploy/README.md)、[部署手册](../deploy/MANUAL_DEPLOY.md) 和 [宝塔反向代理](../deploy/baota/README.md)。
- 专项说明包括 [计费与支付](PAYMENT_CN.md)、[复合分组](COMPOSITE_GROUPS.md)、[插件](PLUGIN_DEVELOPMENT.md)、[MCP](mcp.md) 和 [异步图片任务](ASYNC_IMAGE_TASKS.md)。
- `legal/` 中的协议由前端加载，修改前应核对产品展示。
- [12 月 26 日上线反馈修复与验收](FEEDBACK_2026_12_26.md) 记录分组菜单、支付服务商、登录顶栏和静默公告的处理，以及迁移 260 的升级与回退注意事项。
- [上线反馈评审及本地验收范围](ONLINE_FEEDBACK_REVIEW_CN.md) 记录 v2.1.3（迁移 256、零负数扣款保护、外币参考汇率与多地区语言）及 v2.1.4（本地备份与恢复加固、管理后台修复）的改动与未验项。
- [历史发布评审](RELEASE_REVIEW_CN.md) 和 [历史宝塔验收](BAOTA_RELEASE_CHECK_CN.md) 仅记录当时的环境和结果。新版本需要重新检查配置、迁移、价格同步、容量和备份恢复。
