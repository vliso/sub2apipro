# VSVE 开发与架构指南 (DEV_GUIDE)

> 本文档说明 VSVE 的目录、构建与开发约定。当前升级步骤见 [版本与网站优化](./docs/UPGRADE.md)。**代码推送与发布必须严格执行 [推送与发布标准操作流程（SOP）](./docs/PUSH_AND_RELEASE_SOP.md)**；分组/渠道/账号命名与智能体对接上游遵循 [平台命名规范与智能体上游对接手册](./docs/operations/NAMING_AND_UPSTREAM_SPEC.md)；完整索引见 [文档索引](./docs/README.md)。

---

## 涉及界面时从这里开始

所有可见变更默认执行 [UI 开发与多设备验收规范](./docs/UI_DEVELOPMENT.md)，包括新组件、交互修复和文案调整。先选同区域参照，再确定各端布局与状态，最后用实际操作和截图验收。设备覆盖 Windows、macOS、Android、iPhone、iPad 及窄窗分屏。无需等待需求方逐次提醒。

## 一、技术栈与仓库结构

| 层级 | 技术选型 | 目录 |
|---|---|---|
| **后端服务** | Go + Gin + Ent ORM + Wire 依赖注入 | `backend/` |
| **前端应用** | Vue 3 (`<script setup>`) + TypeScript + Pinia + Vue I18n + Tailwind CSS + Vite | `frontend/` |
| **嵌入式分发** | 前端编译产物输出至 `backend/internal/web/dist`，通过 `-tags embed` 打入单文件 | `backend/internal/web/` |
| **持久化与缓存** | PostgreSQL 16/17（单容器默认内置 PostgreSQL 17）+ Redis | `backend/migrations/` |
| **品牌资产脚本** | 从源 Logo 生成裁切透明底图标与 `.ico` | `tools/brand-assets/main.go` |

---

## 二、VSVE 核心定制模块索引

### 1. 前端门户与布局
- **门户总框架与黑曜石页脚**：`frontend/src/components/layout/PortalLayout.vue`
  - 顶栏导航：`frontend/src/components/navigation/VsveTopNavbar.vue`（三列 Grid 为品牌和操作区预留实际宽度，空间足够时居中，窄屏切换抽屉，主题切换 `VsveThemeSwitcher.vue`）
  - 页脚动效：`frontend/src/components/common/VsvePatternWaves.vue`（原生 WebGL2 3-Pass 丝绸波纹 + 烟熏玻璃）
- **首页**：`frontend/src/views/portal/PortalHomeView.vue`
  - 第一张黑色 Hero 卡背景：`frontend/src/components/common/VsveLineSpiral.vue`（原生 WebGL2 6-Pass 螺旋隧道）
  - 标题与副标题：`frontend/src/components/portal/VsveTrueFocus.vue`、`VsveTechText.vue`
  - 底部无缝滚动生态栏：`frontend/src/components/portal/VsveEcosystemMarquee.vue`
- **模型广场与全站品牌图标**：`frontend/src/views/portal/PortalPricingView.vue`、`frontend/src/components/modelPlaza/VsveModelPlazaCatalog.vue`
  - 子组件：`PlazaHeroBanner.vue`、`PlazaSidebarFilters.vue`、`PlazaToolbar.vue`、`PlazaModelCard.vue`、`PlazaModelCompactTable.vue`、`PlazaModelDetailDrawer.vue`、`catalogUtils.ts`（覆盖 33+ 模型厂商识别）
  - 品牌图形由 [本地注册表](frontend/src/components/icons/brandIcons.ts) 和 [BrandSvg](frontend/src/components/icons/BrandSvg.ts) 渲染，涵盖 SVG、PNG 与中性标识。图形来源和新增内置品牌流程见 [UI 开发规范](docs/UI_DEVELOPMENT.md#模型与品牌标识)。
  - 本站模型图标和匹配规则可在 [渠道管理 → 品牌管理](frontend/src/views/admin/ModelBrandsView.vue) 维护。修改前阅读 [品牌维护](frontend/src/components/icons/BRAND_SOURCES.md#品牌维护)，接口校验见 [后端设置服务](backend/internal/service/setting_model_brands.go)。
  - 控制台内嵌入口：复用 `/pricing?embedded=1`，嵌入态采用 `VsvePageHeader`、合并单行 `⌘K` 工具栏、`2xl` 以下抽屉筛选与 6 列无横向滚动精简表，并遵守模型广场开关
- **其他门户页与代码展示**：`PortalQuickstartView.vue`（`/quickstart`）、`PortalDocsView.vue`（`/docs`）、`PortalStatusView.vue`（`/status`）；示例请求代码统一通过 `frontend/src/components/portal/PortalCode.vue` 本地词法高亮渲染，首页 SDK 示例卡开启可选的纯本地 `TextType` 打字机模式（`typewriter` + 居中触发 + 占位锁高 + 预分词无闪烁高亮 + 细竖线滑行光标）

### 2. 控制台与核心交互页面
- **控制台框架**：`frontend/src/components/layout/AppLayout.vue`（支持 `compact-top` 与 `full-bleed`）、`AppHeader.vue`、`AppSidebar.vue`
- **站内变动（Site Changes）**：`backend/migrations/257_site_model_changes.sql`、`backend/internal/service/site_change_service.go`、`backend/internal/repository/site_change_repo.go`、`backend/internal/handler/site_change_handler.go`、`frontend/src/composables/useSiteChangesState.ts`、`frontend/src/components/common/SiteChangesPopover.vue`、`frontend/src/components/common/SiteChangesFeed.vue`、`frontend/src/views/user/SiteChangesView.vue`
  - 后端通过目录快照 diff 与 `pg_advisory_xact_lock` 自动落库模型新增/下线/调价记录，读路径采用后台 SWR 非阻塞刷新，仅管理员支持 `?refresh=1`（5s 限频）及清理接口 `DELETE /api/v1/admin/site-changes`、`DELETE /api/v1/admin/site-changes/:id`（支持按天/分类/全量清理与可选基线重置）；顶栏 `VsveTopNavbar.vue` 单实例挂载 `SiteChangesPopover` 并与 `/changes` 页共享未读状态与 `AbortController`，后台系统设置同步提供快捷清理入口
- **公告同步**：`frontend/src/composables/useAnnouncementSync.ts` 按登录用户管理刷新。可见页面每 60 秒刷新，回到前台和打开铃铛时主动拉取。静默公告只出现在铃铛和未读状态，弹窗模式才进入弹窗队列。切换账号时清空旧状态。
- **API 密钥与 CC Switch 导入**：`backend/migrations/258_api_key_notes.sql`、`frontend/src/views/user/KeysView.vue`、`frontend/src/components/keys/ApiKeyFormModal.vue`、`frontend/src/components/keys/ApiKeyGroupPicker.vue`、`frontend/src/components/keys/ModelCombobox.vue`、`frontend/src/components/keys/CcSwitchImportModal.vue`、`frontend/src/utils/ccswitchImport.ts`
  - API Key 支持 Ent 原生 `notes` 备注字段、创建/编辑分层表单（非 USD 编辑采用脏标记保留精确 USD 限额）、`keysAPI.createWithPayload` 具名入参与 `...` 悬浮操作菜单（分组下拉滚轮仅在外部滚动/点击外部/Esc 时关闭）
  - CC Switch 导入接入模型广场分组真实模型（可搜索下拉 + Claude Haiku/Sonnet/Opus 分层模型 + 多端点切换），内置精简版用量脚本以控制深度链接长度低于 Windows `ShellExecute` 2,048 字符上限，采用纯 `%20` 编码与同步 `<a>` 标签跨平台唤起，拦截 Claude Desktop 代理卡片误带 `enabled=true`，并在弹窗顶部常驻展示目标标签页引导与复制兜底
- **Playground（在线对话实验室）**：`frontend/src/views/user/PlaygroundView.vue`、`frontend/src/composables/usePlaygroundSession.ts`
  - 仅用于端到端实验对话与生图预览/下载（不提供生视频切换与文件上传）；参数抽屉默认收起（`showParamsDrawer: false`），跨页面切换自动保持对话、已选模型、草稿与滚动位置且后台 SSE 流不中断
  - 会话按用户作用域暂存于浏览器 `sessionStorage`（最多 40 条消息、2 MB UTF-8 预算、24 小时闲置自动过期、绝不持久化 API Key 明文），退出登录或切换账号时经 `stores/auth.ts` 自动中止并清空；按所选 API Key 实时调用 `GET /v1/models` 加载可用模型（切 Key 期间禁用发送，尊重空列表），请求直连 `/v1/chat/completions`，**后端仅内存透传，不落盘存储生成图片/文件**
- **管理后台经营概览、定价健康与运维异常**：
  - 经营分析面板：`frontend/src/components/admin/dashboard/BusinessOverviewPanel.vue` + `backend/internal/service/dashboard_business_overview.go` + `backend/internal/repository/usage_log_repo_business_overview.go`（独立区分今日充值现金流、已确认消费、账号统计成本、估算毛利、免费补贴、异常漏收与待结算订单）
  - 渠道定价健康检查：`frontend/src/components/admin/channel/PricingHealthPanel.vue` + `backend/internal/handler/admin/channel_pricing_health.go` + `ModelPricingResolver.ResolveChannelTokenRates`（按渠道实际 token 阶梯价卡与全局价卡离线核验缺价、倒挂、低于目录价、未核验通配符及 7 天全量核价周期，支持手动核价、差异对比与下钻编辑）
  - 商业运维异常：`frontend/src/views/admin/ops/components/OpsBusinessAnomaliesCard.vue` + `backend/internal/service/ops_business_anomalies.go` + `backend/internal/repository/ops_repo_business_anomalies.go`（聚合 P0/P1 未定价流量、成本倒挂、疑似重复扣款、核价逾期、计费口径缓存命中下降与待发货积压，点击可直达对应页面）
  - 账号质量诊断与连通性探测：`AccountStatsModal.vue`（只读 30 天质量诊断）+ `AccountTestModal.vue`（可选二次请求缓存命中探测）+ 通用组件 `CopyableText.vue`、`InlineErrorRetry.vue`、`useListViewState.ts`
- **钱包管理与支付网关**：`frontend/src/views/user/WalletView.vue` + `frontend/src/views/user/PaymentView.vue` + `frontend/src/components/payment/` + `backend/internal/payment/provider/easypay_v2.go` + `backend/migrations/260_payment_provider_retirement.sql`
  - 启用 `compact-top` 首屏单视口构图，集成余额走势图、充值、账单记录、兑换码、邀请好友四标签页；充值页采用首行「快捷金额 + 订单摘要」底部对齐、次行整宽支付方式卡（最多 3 列，纯按服务商排序展示，不显示服务商名称）
  - 同时支持易支付 V1（MD5）、易支付 V2（`easypay_v2`，SHA256WithRSA）、支付宝/微信官方、Stripe 与 Airwallex 多服务商并存，详见 [支付配置指南](./docs/PAYMENT_CN.md)
- **个人资料与内置头像**：
  - 静态资源：`frontend/public/avatars/tx01.jpg` ~ `tx05.jpg`
  - 前端选择组件：`frontend/src/constants/builtinAvatars.ts`、`frontend/src/components/user/profile/ProfileAvatarCard.vue`
  - 后端白名单与注册随机分配：`backend/internal/service/builtin_avatars.go`、`user_service.go`、`auth_service.go`
- **后台拖拽排序体系（双路径，避免混淆）**：
  - 通用表格拖拽能力：`frontend/src/components/common/DataTable.vue`（`rowDraggable` / `dragHandleSelector` / `@reorder` / `resetSort`）
  - **账号列表**（`AccountsView.vue`）：使用独立字段 `accounts.sort_order`（迁移 `255_add_account_sort_order.sql`）与接口 `PUT /api/v1/admin/accounts/sort-order`，首列展示连续序号与 `⋮⋮` 手柄，默认隐藏真实数据库 `账号ID`（列设置中仍可勾选排查）；自动刷新菜单通过 `Teleport` 与视口边界定位防遮挡
  - **分组 / 用户 / 渠道 / 代理列表**（`GroupsView.vue`、`UsersView.vue`、`ChannelsView.vue`、`ProxiesView.vue`）：共用 `frontend/src/composables/useDisplayOrder.ts`，调用 `PUT /api/v1/admin/{groups|users|channels|proxies}/display-order`（`backend/internal/handler/admin/display_order.go`、`backend/internal/repository/display_order.go`）；分组沿用 `groups.sort_order`，其余三表使用迁移 `256_admin_display_order.sql` 的 `display_order`，仅在可见行槽位间交换并校验过期顺序（409）；`UsersView.vue` 在非手动排序态提供一键「开启拖拽排序」按钮。**旧版 `PUT /api/v1/admin/groups/sort-order` 及分组排序弹窗已移除**
- **备份管理与恢复加固**：`backend/internal/service/backup_service.go`、`backend/internal/handler/admin/backup_handler.go`、`backend/internal/repository/backup_pg_dumper.go`、`frontend/src/views/admin/BackupView.vue`、`frontend/src/api/admin/backup.ts`
  - 未配置 S3 时自动回退至 `config.GetDataDir()/backups` 本地存储（`GET /api/v1/admin/backups/:id/download`，需 step-up 2FA）；S3 配置不完整时拒绝创建备份并返回 `BACKUP_S3_CONFIG_INCOMPLETE`；S3 接口通过 `secret_configured` 明确告知前端密钥状态
  - PostgreSQL 恢复强制 `--single-transaction -v ON_ERROR_STOP=1`，SQL 报错即完整回滚；备份与恢复互斥，重启自动清理本地临时文件与孤立归档；前端 `frontend/src/api/client.ts` 支持解析 Blob 响应中的 JSON 错误信封以识别 `STEP_UP_REQUIRED`
- **公告管理校验**：`backend/ent/schema/announcement.go` 与 `backend/internal/service/announcement_service.go` 按 UTF-8 字符数 `MaxRuneLen(200)` 校验标题，`frontend/src/views/admin/AnnouncementsView.vue` 内联展示校验与接口错误

### 3. 动效、首屏与错误状态页（全部纯本地实现，零外部依赖）
- **设计令牌、全局海绵宝宝指针与 Apple HIG 动效系统**：`frontend/src/styles/tokens.css`（定义 15 态 `--vsve-cursor-*` PNG 指针令牌，资源位于 `frontend/public/cursors/spongebob/*.png`，`.vsve-target-cursor` 仅在细指针设备悬停交互控件时渲染四角锁定准星，设为 `z-index: 2147483647` 高于所有浮层与引导气泡）、`frontend/src/style.css`（零权重 `:where(...)` 全局指针映射，不覆盖 Tailwind `cursor-*` 工具类）、`frontend/src/components/common/VsveTargetCursor.vue`、`frontend/src/composables/useJellyScroll.ts`
- **Meta Balls 液态融球**：`frontend/src/components/common/VsveMetaBalls.vue`（原生 WebGL + SVG 降级）
- **启动与导航**：首页及其别名跳过首屏加载与导航指示。其他页面保留原有启动动画、弱网遮罩、顶部进度条和 `/loading` 预览。
- **网站优化**：生产入口由 Go 嵌入服务按访问路径写入初始 HTML，`App.vue` 在前端导航和设置刷新时同步元信息。首页标题统一使用通用设置里的站名和非空副标题，其他公开页使用标题模板。分享标题独立配置。公开页的无脚本摘要取自同一份公开元数据。仅发布静态 dist 不会生成这些动态响应，反向代理应将 HTML 和公开文件路径交给应用。[配置与验收](docs/UPGRADE.md#网站优化与首屏验收)
- **专属无卡片毛玻璃错误页**：`frontend/src/views/ErrorStatusView.vue` + `NotFoundView.vue`（路由 `/error/:code(403|404|500|503)` 与 `/:pathMatch(.*)*`，均设为 `requiresAuth: false`）
- **悬浮返回顶部**：`frontend/src/components/common/VsveBackToTop.vue`（同时挂载在 `PortalLayout.vue` 与 `AppLayout.vue`，自动避让设置页底部保存栏与客服按钮）

### 4. 全局多币种展示、参考汇率与多地区语言（后端 USD 账本绝对隔离）
- **核心原则**：数据库余额、消费日志、额度、模型单价**全部保持 USD 存储与计算**；多币种仅作用于展示换算，切换币种不会影响任何后端账务数据。
- **后端配置与参考汇率**：`backend/internal/service/setting_vsve.go`（`site_currency`、`site_currency_rate`）、`setting_parse.go`、`setting_update.go`、`setting_public.go`、`handler/dto/settings.go`；公开接口 `GET /api/v1/settings/exchange-rates`（`backend/internal/handler/exchange_rates.go`）提供 9 种非 CNY 外币美元参考价（进程缓存 6 小时、失败 10 分钟重试、超期/缺项拒绝，禁止用于支付结算）
- **前端换算与顶栏切换器**：`frontend/src/composables/useSiteCurrency.ts`、`frontend/src/components/common/CurrencySwitcher.vue`（汇率日期或离线估算提示位于后台 `SettingsView.vue`）
- **多地区语言按需加载**：`frontend/src/i18n/index.ts`、`frontend/src/i18n/locales/regional.ts`（简中、繁中通过 `opencc-js` 本地转换简中语言包、英文，以及日/韩/德/俄/越常用短语映射，未覆盖文案回退英文）

### 5. 认证弹层与人机验证
- **认证弹层**：`frontend/src/components/auth/AuthModalHost.vue`、`AuthLoginPane.vue`、`AuthRegisterPane.vue`、`AuthResetPane.vue`、`frontend/src/composables/useAuthModal.ts`（区分登录 401 与会话失效，弹窗内原位展示错误提示）
- **人机验证**：
  - Cloudflare Turnstile：`frontend/src/components/CaptchaChallenge.vue`、`TurnstileWidget.vue`（窄屏 `< 300px` 自动切换 `compact` 尺寸并重置校验结果）
  - 极验 v4 行为验证：`frontend/src/components/GeetestCaptchaWidget.vue` + `backend/internal/service/geetest_captcha_service.go` + `backend/internal/repository/geetest_captcha_verifier.go`
  - 极验一键认证：`frontend/src/utils/geetestOneLogin.ts` + `backend/internal/handler/auth_geetest_onelogin.go` + `backend/internal/service/geetest_onelogin_service.go`
  - 数据库迁移：`backend/migrations/253_users_username_unique_active.sql`、`254_users_phone_unique_active.sql`

### 6. 钱包资金安全与统一数据目录
- **零负数扣款保护**：`backend/internal/repository/usage_billing_repo.go`、`usage_billing_batch_repo.go`、`billing_cache.go`、`backend/internal/service/gateway_usage_billing.go`
  - 单笔与批量钱包扣款在事务内锁行并使用 `LEAST($1::numeric, GREATEST(balance, 0))`，实扣额回写 `usageLog.ActualCost = result.BalanceCharged`，保留历史欠款且不再扣出新负数；Redis 缓存同步使用 `math.max(0, ...)` 并在余额归零后失效，促使下次请求回源校验
- **统一持久化数据目录**：`backend/internal/config/config.go` 中的 `config.GetDataDir()`（优先级：`DATA_DIR` > 可写 `/app/data` > `.`），`backend/internal/setup/setup.go` 中的 `setup.GetDataDir()` 已委托至该函数，供初始化配置、密钥与本地备份目录共享

---

## 三、常用构建、测试与开发命令

### 前端（必须使用 `pnpm`）

前端、CI 和两个 Docker 构建统一使用 pnpm 9.15.9。安装前用 `corepack enable` 和 `corepack prepare pnpm@9.15.9 --activate` 选择版本，再在 frontend 内确认 `pnpm --version`。若已有全局版本优先于 Corepack，可在 frontend 内用 `corepack pnpm` 运行下列命令。升级时同步维护 packageManager、工作流与 Dockerfile，保留冻结锁文件校验。

```bash
# 安装依赖
pnpm --dir frontend install --frozen-lockfile

# 生产构建（按顺序执行：i18n 完整性测试 -> vue-tsc 类型检查 -> vite build 输出至 backend/internal/web/dist）
pnpm --dir frontend run build

# 仅执行关键回归测试（清单见根目录 Makefile）
make test-frontend-critical

# 仅检查中英文 i18n 键一致性
pnpm --dir frontend run check:i18n
```

### 后端（Go）

离线运行时，工作目录下应保留 `resources/model-pricing/model_prices_and_context_window.json`。发布前核对价格初始化日志、实际加载的模型数量及价格版本。

```bash
cd backend

# 编译内嵌前端的单文件服务端（需先完成前端 build）
CGO_ENABLED=0 go build -tags embed -o bin/sub2apipro ./cmd/server

# 全量单元测试和集成测试，标准集成测试需要 Docker
go test -count=1 -tags=unit ./...
go test -count=1 -tags=integration ./...

# 只在隔离测试实例运行。需开放注册、关闭邮箱验证及交互验证，会写入临时用户。
# 以下端口按实际测试实例调整。真实上游测试需单独配置相应服务。
BASE_URL=http://127.0.0.1:8080 make test-e2e

# 运行 VSVE 定制模块单元测试
go test -tags=unit -v ./internal/service -run "TestBuiltin|TestGeetest|TestSettingVsve|TestVSVEAuth|TestValidateRegistrationUsername"
go test -v ./internal/repository -run "TestGeetest"

# 如修改了依赖注入 provider，重新生成 wire
go run github.com/google/wire/cmd/wire ./cmd/server
```

---

## 四、后续开发防踩坑规范（必读）

1. **i18n 中英双语严格同步**
   - `pnpm --dir frontend run build` 会强制运行 `src/i18n/__tests__/localeKeyCompleteness.spec.ts`。
   - 新增任何 `t('xxx.yyy')` 键时，**必须同时、同结构**写入 `frontend/src/i18n/locales/zh/` 与 `frontend/src/i18n/locales/en/` 对应文件，否则构建直接失败。
2. **CSP Nonce 约束**
   - `backend/internal/web/embed_on.go` 会在请求时把 HTML 中所有 `__CSP_NONCE_VALUE__` 替换为当次请求的随机 Nonce。
   - 任何写入 `frontend/index.html` 的内联 `<script>` 或 `<style>` 都必须携带 `nonce="__CSP_NONCE_VALUE__"`。
3. **USD 账本与钱包资金安全不可破坏**
   - 切勿在后端数据库字段或计费计算中混入人民币/多币种换算值；仅在前端使用 `formatSiteMoney` / `useSiteCurrency` 做显示层格式化，`GET /api/v1/settings/exchange-rates` 禁止用于支付或计费结算。
   - 钱包扣款 SQL 与 Redis 缓存必须保留可用余额封顶（零新负数保护）与 `usageLog.ActualCost = result.BalanceCharged` 实扣回写，切勿改回可把余额扣成负数的逻辑。
4. **备份、恢复与数据目录红线**
   - `BackupService` 读取 S3 设置时仅将 `ErrSettingNotFound` 视为未配置，其他读取错误必须向上返回；部分填写 S3 字段时必须返回 `BACKUP_S3_CONFIG_INCOMPLETE`，不得静默回退本地备份。
   - PostgreSQL 恢复命令必须保留 `--single-transaction -v ON_ERROR_STOP=1`；数据目录统一通过 `config.GetDataDir()` 获取，不要各处手写 `/app/data` 探测逻辑。
   - 恢复旧快照后保留未登记的本地归档。仅补登记恢复前已知、仍在磁盘且大小匹配的完整备份。自动回收临时文件必须同时核对中断任务 ID 和文件年龄，无法确认归属时保留。
   - 站内变动清理必须指定 `mode`。按天清理使用 `before` 和 1～3650 的 `before_days`。不限定分组和类型的全量清理需要 `mode=all` 和 `confirm_all=true`。请求体与查询参数只能选用一种，基线重置另行指定。
5. **后台排序 API 约定**
   - 账号列表排序走 `PUT /api/v1/admin/accounts/sort-order`（维护 `accounts.sort_order`，严禁修改不可变主键 `accounts.id`）；分组、用户、渠道、代理列表统一走 `PUT /api/v1/admin/{groups|users|channels|proxies}/display-order`。不要重新引入已删除的 `PUT /api/v1/admin/groups/sort-order` 或分组独立排序弹窗。
6. **视觉与风格红线（VSVE Kumo 极简单色体系）**
   - 下面是项目视觉基线。具体的设计比对、组件复用、屏幕矩阵、交互验证和交付记录统一维护在 [UI 开发与多设备验收规范](./docs/UI_DEVELOPMENT.md)。改动设计系统时同步校准两处。
   - 保持 VSVE 极简黑白 + 苹果毛玻璃审美，避免彩虹渐变和过重阴影；所有视觉特效必须本地原生实现，不得引入第三方外部脚本或在线动画 CDN。
   - **单层 1px 细线，禁止双层套娃边框**：控制台面板统一复用 `VsveLayerCard` / `VsveMetricStrip` 与 `--vsve-kumo-base` / `--vsve-kumo-elevated` / `--vsve-kumo-hairline` 令牌；卡片内嵌指标网格须使用 `body-class="p-0"` + `gap-px bg-[var(--vsve-kumo-hairline)]` 与外框无缝贴合，不在卡片内部再套带内边距的圆角边框。
   - **整卡禁染红与语义色克制**：`VsveLayerCard` 的 `danger` 仅用于不可逆危险操作区（如删除账号/清空数据）；高频查看的健康检查、经营分析与监控面板始终保持单色表面，仅在异常数值、状态点（dot）或 `.badge-*` 上克制点缀红/琥珀/绿。
   - **按钮、徽章与数字规范**：按钮统一使用 `.btn` + `.btn-xs` / `.btn-sm` / `.btn-md`（`.btn` 自带 `gap-2`、`.btn-xs` 自带 `gap-1.5`，按钮内图标勿再叠加 `mr-*`）；徽章统一使用 `.badge` + `.badge-primary/success/warning/danger/gray`；数据指标统一 `.vsve-mono-num font-mono tracking-tight`；可点击指标格子须配轻量化 `chevronRight` 提示可下钻。
   - 门户页保持平滑极细实线分割，不要重新引入 `border-dashed` 锯齿虚线或外框小方框锚点。
7. **支付与测试兼容性**
   - 修改 `PaymentView.vue`、`SettingsView.vue`、`KeysView.vue`、`ProfileInfoCard.vue` 等核心页面后，务必执行 `make test-frontend-critical` 确认全部关键测试通过。
   - 支付实例主键不可回收。管理列表按 `sort_order, id` 排列，隐藏行号，拖拽只更新排序值。迁移 260 引入 `retired_at`，手动停用和关停渠道类型仍可见，禁止把已停用实例批量当成已删除。进行中订单阻止删除，无订单时物理删除，有历史订单时退役并隐藏，退款继续读取原绑定（含仅快照绑定）。不得把旧的 `archived:` 引用直接指派给新实例。
   - 充值单笔上限按候选渠道币种、折扣及手续费后的实付金额计算。日额度按实例、支付方式和 UTC 自然日统计，自动与指定渠道都要在创建订单的同一事务中锁定实例、复核额度。微信授权前后保持同一实例，渠道失效时重新选择。
   - 新写入的非空支付配置需要固定的 `TOTP_ENCRYPTION_KEY`。旧 JSON 在下次保存配置时迁移，恢复数据库需保留对应密钥。宝塔单卷部署默认由入口脚本将自动生成的密钥持久化至 `/data/app/.secrets`。若显式设置了环境变量，应分别备份实际生效的密钥，勿写入仓库或日志。
   - 执行 `TestProviderLimitConcurrentPostgres` 时用 `SCOPED_ADMIN_TEST_DSN` 指向可创建隔离 schema 的本地 PostgreSQL 测试库。未设置时该测试会跳过。发布前确认测试输出包含通过记录。
8. **避免提交临时构建产物**
   - 服务端二进制统一输出到 `backend/bin/sub2apipro`，勿在 `backend/` 根目录遗留临时编译文件（如 `backend/server`）或旧命名产物（如 `backend/bin/sub2api*`）。

---

### 模型与定价维护（上线必检，每 7 天全量更新）

每次上线前按[发布 SOP 第 3.4 节](docs/PUSH_AND_RELEASE_SOP.md#model-pricing-gate)核对待发布镜像和目标环境实际生效价格。同版本更新、热配置和回滚重新接流同样适用。每 7 天内至少完成一次模型与价格全量同步、核价、更新和验证。没有发布也要执行，刚做过周检也不能跳过上线检查。

新增模型、别名、服务档位、供应池和供应商调价立即触发专项复核。开发改动须同步检查模型发现、计费名、分组/渠道价、价格目录、覆盖文件、内置价与实际扣费，补充缺价拒绝和正确金额回归。禁止将自动下载成功、文件哈希相同或测试仅返回成功作为核价结论。

定价目录与 `pricing.override_file` 均支持 `alias_of` 链式继承目标模型价卡及策略（如 DeepSeek 峰谷倍率）。配置项 `pricing.unpriced_fallback_*`（默认开启 `$3/$15/$0.30/$3.75` per 1M）仅作为**记账阶段**防静默 `$0` 漏收的保守兜底，严禁将其接入 `GetModelPricing` / `HasIdentifiedTokenPricing` / `BillingAdmissionService` 或后台「模型定价健康检查」，确保前置准入拦截与缺价告警保持严格 fail-closed。

## 五、提交、推送与发布规范（强制执行独立 SOP）

> **完整标准流程见独立文档：[推送与发布标准操作流程（SOP）](./docs/PUSH_AND_RELEASE_SOP.md)**。无论人工操作还是 AI 协助，每次推送均须严格按 `Stage 0` ～ `Stage 6` 顺序执行，核心要点如下：

1. **先确认、后推送，主分支禁强推**：严禁未经明确放行擅自执行 `git push` 或推 Tag；`main` 分支永久禁止强推，换设备开发须先 `git fetch` 同步校验。
2. **推前必清冗余、必整文档（防误导红线）**：每次推送前必须先完成**冗余代码残留清理**（废弃文件、死代码、无用 i18n 键、调试打印、过期注释）与**项目文档整理校准**（确保 `DEV_GUIDE.md`、`docs/`、`deploy/` 与最新代码 100% 一致），防止误导后续开发。
3. **禁止入库与迁移不可变红线**：严禁提交临时构建产物（`backend/server`、`backend/bin/`）、本地运维笔记（`/docs-local/`）、运行期数据（`backend/data/`）以及真实密钥/配置（`.env`、`backend/config.yaml`、`JWT_SECRET`、`TOTP_ENCRYPTION_KEY`、支付私钥等）；严禁修改已上线的历史迁移文件。
4. **本地全量门禁与三种推送模式分流**：
   - 清理与文档整理完成后，按变更范围跑通与 `.github/workflows/` 对齐的前后端门禁（含 `gofmt -l internal`、`check:i18n`、`typecheck`、`lint:check`、单测、生产构建与 `-tags=embed` 编译校验；支付额度变更需配置 `SCOPED_ADMIN_TEST_DSN` 跑通并发 PostgreSQL 测试）。
   - 推送前通过「确认卡」明确区分 **模式 A（仅推 `main` 代码，不改版不发镜像）**、**模式 B（同版本热更新刷镜像）** 与 **模式 C（升级 `VERSION` 与 `package.json` 并推附注 Tag 正式发版）**。
   - 推送后须盯盘确认 `CI`、`Security Scan`（及模式 B/C 的 `Release`）全部绿灯才算闭环完成。
