# VSVE 前端开发

**每次改界面都从 [UI 开发与多设备验收规范](../docs/UI_DEVELOPMENT.md) 开始。** 开工前选定现有页面和共用组件，开发中同步处理桌面、手机、平板与分屏，完成后按文末模板记录测试结果。新组件需在真实页面内比对，尤其要检查 iPhone 键盘、iPad 分屏、Mac Safari 和 PC 键盘操作。

涉及模型、供应商或渠道标识时查阅 [品牌来源和待核清单](src/components/icons/BRAND_SOURCES.md)。同一模型切换接入渠道时应保留产品图标。

入口为 `src/main.ts`，全局弹层在 `src/App.vue` 挂载。修改路由前核对 `src/router/index.ts` 的路由表和导航守卫。以下路径相对于 frontend。

| 功能 | 实现 |
| --- | --- |
| 后台品牌管理 | [品牌管理页面](src/views/admin/ModelBrandsView.vue) 对应 `/admin/channels/brands`。匹配规则、素材和恢复流程见[品牌手册](src/components/icons/BRAND_SOURCES.md) |
| 系统设置 · 网站优化 | [网站优化面板](src/components/admin/settings/optimization/WebsiteOptimization.vue) 管理 SEO、GEO、分享、收录和验证。公开页面输出见[服务端渲染](../backend/internal/web/optimization.go) |
| 门户首页与代码高亮 | `src/views/portal/PortalHomeView.vue` 对应 `/`（`/home` 重定向到 `/`）；代码示例统一用 `src/components/portal/PortalCode.vue` 本地词法高亮渲染，首页 SDK 卡开启纯本地 `typewriter` 居中打字机模式 |
| 价格广场与品牌图标 | `src/views/portal/PortalPricingView.vue` 对应 `/pricing`（保留 `/model-plaza` 别名）；控制台通过 `/pricing?embedded=1` 嵌入 6 列精简表与抽屉筛选；全站品牌 Logo 统一复用 `src/components/icons/brandIcons.ts` + `BrandSvg.ts` |
| 登录、注册、找回密码 | 标准模式使用 `/?auth=login`、`/?auth=register`、`/?auth=reset`。检查 `AuthModalHost` 和 `src/components/auth`，后台模式和部分认证流程仍使用 `src/views/auth` |
| 布局与拖拽排序 | `PortalLayout` 负责门户，`AppLayout` 负责控制台。菜单和角色显示在 `AppSidebar`，路由访问条件还需检查守卫；分组/用户/渠道/代理拖拽共用 `src/composables/useDisplayOrder.ts`，账号排序与 Teleport 自动刷新菜单在 `AccountsView.vue` |
| 状态、接口、通知与文案 | `src/stores`、`src/api`（`client.ts` 支持 Blob 下载响应的 JSON 错误解包）、`usePlaygroundSession`（Playground 跨页持久化与 24h 闲置自动清理）、`useAnnouncementSync`（60s 可见轮询与前台刷新）、`useSiteChangesState`（含管理员清理接口）、`useListViewState`、`src/i18n`（多地区语言按需加载见 `src/i18n/locales/regional.ts`）。修改界面时须同步中英文及对应测试 |

在仓库根目录执行以下命令（提交推送前请遵守 [推送与发布 SOP](../docs/PUSH_AND_RELEASE_SOP.md)）：

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run lint:check
pnpm --dir frontend run typecheck
pnpm --dir frontend run test:run
pnpm --dir frontend run build
```

构建输出在 backend/internal/web/dist。修改前端后需要重新构建并编译带 embed 标签的后端。排查同名组件时，沿路由和实际 import 确认生产入口，并检查动态加载和测试引用。
