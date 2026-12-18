# VSVE 开发与架构指南 (DEV_GUIDE)

> 本文档说明 VSVE 的目录、构建与开发约定。v2.1.3 与 v2.1.4 的修复范围、本地验证结果和待验证事项见[上线反馈评审与回归记录](./docs/ONLINE_FEEDBACK_REVIEW_CN.md)。历史记录见[文档索引](./docs/README.md)。每次发布以待发布版本的复跑结果为准。

---

## 一、技术栈与仓库结构

| 层级 | 技术选型 | 目录 |
|---|---|---|
| **后端服务** | Go + Gin + Ent ORM + Wire 依赖注入 | `backend/` |
| **前端应用** | Vue 3 (`<script setup>`) + TypeScript + Pinia + Vue I18n + Tailwind CSS + Vite | `frontend/` |
| **嵌入式分发** | 前端编译产物输出至 `backend/internal/web/dist`，通过 `-tags embed` 打入单文件 | `backend/internal/web/` |
| **持久化与缓存** | PostgreSQL 16 + Redis | `backend/migrations/` |
| **品牌资产脚本** | 从源 Logo 生成裁切透明底图标与 `.ico` | `tools/brand-assets/main.go` |

---

## 二、VSVE 核心定制模块索引

### 1. 前端门户与布局
- **门户总框架与黑曜石页脚**：`frontend/src/components/layout/PortalLayout.vue`
  - 顶栏导航：`frontend/src/components/navigation/VsveTopNavbar.vue`（导航项绝对居中 `xl:left-1/2 xl:-translate-x-1/2`，主题切换 `VsveThemeSwitcher.vue`）
  - 页脚动效：`frontend/src/components/common/VsvePatternWaves.vue`（原生 WebGL2 3-Pass 丝绸波纹 + 烟熏玻璃）
- **首页**：`frontend/src/views/portal/PortalHomeView.vue`
  - 第一张黑色 Hero 卡背景：`frontend/src/components/common/VsveLineSpiral.vue`（原生 WebGL2 6-Pass 螺旋隧道）
  - 标题与副标题：`frontend/src/components/portal/VsveTrueFocus.vue`、`VsveTechText.vue`
  - 底部无缝滚动生态栏：`frontend/src/components/portal/VsveEcosystemMarquee.vue`
- **模型广场**：`frontend/src/views/portal/PortalPricingView.vue`、`frontend/src/components/modelPlaza/VsveModelPlazaCatalog.vue`
  - 子组件：`PlazaHeroBanner.vue`、`PlazaSidebarFilters.vue`、`PlazaToolbar.vue`、`PlazaModelCard.vue`、`PlazaModelCompactTable.vue`、`PlazaModelDetailDrawer.vue`、`catalogUtils.ts`
  - 厂商彩色 SVG 图标：`frontend/src/components/icons/ModelVendorIcon.vue`
- **其他门户页**：`PortalQuickstartView.vue`（`/quickstart`）、`PortalDocsView.vue`（`/docs`）、`PortalStatusView.vue`（`/status`）

### 2. 控制台与核心交互页面
- **控制台框架**：`frontend/src/components/layout/AppLayout.vue`（支持 `compact-top` 与 `full-bleed`）、`AppHeader.vue`、`AppSidebar.vue`
- **Playground（在线对话实验室）**：`frontend/src/views/user/PlaygroundView.vue`
  - 参数抽屉默认收起（`showParamsDrawer = ref(false)`）
  - 请求直连 `/v1/chat/completions`；支持流式 SSE / 非流式 JSON 多模态图片解析、灯箱预览与本地一键下载；**后端仅内存透传，不落盘存储生成图片/文件**
- **钱包管理**：`frontend/src/views/user/WalletView.vue` + `frontend/src/views/user/PaymentView.vue` + `frontend/src/components/payment/AmountInput.vue`
  - 启用 `compact-top` 首屏单视口构图，集成余额走势图、充值、账单记录、兑换码、邀请好友四标签页
- **个人资料与内置头像**：
  - 静态资源：`frontend/public/avatars/tx01.jpg` ~ `tx05.jpg`
  - 前端选择组件：`frontend/src/constants/builtinAvatars.ts`、`frontend/src/components/user/profile/ProfileAvatarCard.vue`
  - 后端白名单与注册随机分配：`backend/internal/service/builtin_avatars.go`、`user_service.go`、`auth_service.go`

### 3. 动效、加载页与错误状态页（全部纯本地实现，零外部依赖）
- **设计令牌与 Apple HIG 动效系统**：`frontend/src/styles/tokens.css`、`frontend/src/style.css`、`frontend/src/composables/useJellyScroll.ts`
- **Meta Balls 液态融球**：`frontend/src/components/common/VsveMetaBalls.vue`（原生 WebGL + SVG 降级）
- **弱网加载**：
  - 首屏零 JS 过渡：`frontend/index.html` 内置 `#vsve-boot-loader`（注意所有内联 `<style>` / `<script>` 必须保留 `nonce="__CSP_NONCE_VALUE__"`）
  - 路由切换弱网遮罩：`frontend/src/components/common/VsveRouteLoader.vue`（挂载于 `App.vue`，超过 260ms 显示、超过 3.2s 切换弱网提示）
  - 实时预览页：`frontend/src/views/LoadingPreviewView.vue`（`/loading`）
- **专属无卡片毛玻璃错误页**：`frontend/src/views/ErrorStatusView.vue` + `NotFoundView.vue`（路由 `/error/:code(403|404|500|503)` 与 `/:pathMatch(.*)*`，均设为 `requiresAuth: false`）
- **悬浮返回顶部**：`frontend/src/components/common/VsveBackToTop.vue`（同时挂载在 `PortalLayout.vue` 与 `AppLayout.vue`）

### 4. 全局多币种展示（后端 USD 账本绝对隔离）
- **核心原则**：数据库余额、消费日志、额度、模型单价**全部保持 USD 存储与计算**；多币种仅作用于展示换算，切换币种不会影响任何后端账务数据。
- **后端配置**：`backend/internal/service/setting_vsve.go`（`site_currency`、`site_currency_rate`）、`setting_parse.go`、`setting_update.go`、`setting_public.go`、`handler/dto/settings.go`
- **前端换算与顶栏切换器**：`frontend/src/composables/useSiteCurrency.ts`、`frontend/src/components/common/CurrencySwitcher.vue`

### 5. 认证弹层与人机验证
- **认证弹层**：`frontend/src/components/auth/AuthModalHost.vue`、`AuthLoginPane.vue`、`AuthRegisterPane.vue`、`AuthResetPane.vue`、`frontend/src/composables/useAuthModal.ts`
- **人机验证**：
  - Cloudflare Turnstile：`frontend/src/components/CaptchaChallenge.vue`
  - 极验 v4 行为验证：`frontend/src/components/GeetestCaptchaWidget.vue` + `backend/internal/service/geetest_captcha_service.go` + `backend/internal/repository/geetest_captcha_verifier.go`
  - 极验一键认证：`frontend/src/utils/geetestOneLogin.ts` + `backend/internal/handler/auth_geetest_onelogin.go` + `backend/internal/service/geetest_onelogin_service.go`
  - 数据库迁移：`backend/migrations/253_users_username_unique_active.sql`、`254_users_phone_unique_active.sql`

---

## 三、常用构建、测试与开发命令

### 前端（必须使用 `pnpm`）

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
3. **USD 账本不可破坏**
   - 切勿在后端数据库字段或计费计算中混入人民币/多币种换算值；仅在前端使用 `formatSiteMoney` / `useSiteCurrency` 做显示层格式化。
4. **视觉与风格红线**
   - 保持 VSVE 极简黑白 + 苹果毛玻璃审美，避免彩虹渐变和过重阴影；所有视觉特效必须本地原生实现，不得引入第三方外部脚本或在线动画 CDN。
   - 门户页保持平滑极细实线分割，不要重新引入 `border-dashed` 锯齿虚线或外框小方框锚点。
5. **支付与测试兼容性**
   - 修改 `PaymentView.vue`、`SettingsView.vue`、`KeysView.vue`、`ProfileInfoCard.vue` 等核心页面后，务必执行 `make test-frontend-critical` 确认全部关键测试通过。
6. **避免提交临时构建产物**
   - 服务端二进制统一输出到 `backend/bin/sub2apipro`，勿在 `backend/` 根目录遗留临时编译文件（如 `backend/server`）。
