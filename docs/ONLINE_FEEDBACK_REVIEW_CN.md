# 上线反馈评审与回归记录

记录 v2.1.3 在 v2.1.2（fb1e090eb）基础上的改动（含迁移 256），以及 v2.1.4 ~ v2.1.6 追加功能、上游核心吞并与本地验证结果。此记录不证明线上已更新。部署办法以 [部署手册](../deploy/MANUAL_DEPLOY.md) 为准。账号、密码、实际订单和密钥不得放进本文件。

## 网站优化与首屏验收

1. 在通用设置保存站名与副标题。默认门户展示副标题，使用自定义 HTML 或外部首页时仍由该内容控制页面正文。浏览器首页标题优先使用首页单页覆盖，其次使用 SEO 首页标题，否则显示「站名 - 副标题」，显式清空副标题后仅显示站名。其他页面保留各自标题。
2. 在网站优化中填写公开规范域名，例如 `https://www.example.com`。留空时依次使用前端地址和服务器配置的前端地址。管理站与公开站相同时可以选择「使用当前域名」并保存。管理站独立部署时请填写真正的公开域名。服务端不从任意请求头推断域名。
3. 关闭仅后台模式，允许索引并启用网站地图。确认至少一个公开页面允许索引且已加入地图。匿名访问 `/sitemap.xml` 应返回 XML 和绝对网址。关闭发布或索引时返回 404，缺少有效公开域名时返回 503。启用 `/robots.txt` 后核对其中的 Sitemap 地址。按需检查 `/llms.txt` 和 `/llms-full.txt`。这些地址由服务端动态生成，无需创建同名静态文件。
4. 在公开域名查看首页源代码，核对 title、description、canonical、分享标签、验证标签和 JSON-LD。结构化数据受域名、页面索引和所选类型限制。禁用脚本后可索引页仍提供标题、描述和允许跟随的公开链接。管理后台及需登录的定价页不提供该摘要。能读取不等于搜索引擎已收录。
5. 后台概览只自动读取当前实例。若公开域名不同，另行访问公开站确认。若返回 SPA HTML、旧标题或重定向，请核对实际镜像摘要与反向代理的根路径转发，并清理相关 CDN 缓存。多副本部署逐实例复核。保存后本进程清除旧 HTML 和公开文件的在途请求复用。

## v2.1.6 同版本更新补充（2026-12-30）

- 基线 `150c43c22` 新增迁移 `261_payment_order_currency_precision.sql`。从旧镜像升级前，确认数据库备份可恢复并保留 `/data/app/.secrets`。退款规则和备份恢复流程见[操作说明](operations/REFUND_BACKUP_USAGE.md)。
- 内容审核的直连模式不再继承进程的 `HTTP_PROXY` 或 `HTTPS_PROXY`。依赖代理的部署需要在审核配置中显式选择代理，升级后分别验证直连与所选代理的可用性。
- 后续修正覆盖网站优化与模型品牌读取、备份恢复错误处理及 CI 静态检查。未新增迁移。仅凭版本号无法区分同版本镜像，部署时请同时核对发布提交和镜像摘要。

## v2.1.6 同版本更新与复审

本轮以 `6a06d0151` 为基线，覆盖工作区已有的 EasyPay V2、多支付实例和站内变动改动。部署及开发约定见 [开发指南](../DEV_GUIDE.md)。

| 优先级与原编号 | 修复和复审结果 |
| --- | --- |
| P0 01、02、03 | 全清需要明确确认，删除已关联历史订单的实例改为停用，保留原订单快照和退款渠道。恢复时合并可核对的本地清单，保护孤立归档和活跃临时文件。 |
| P1 04、05 | 渠道额度在事务内复核，统计失败时中止下单。前端按每种币种计算含手续费总额，超过上限时切换到可用渠道。 |
| P1 06、07、08 | 微信支付恢复上下文保留实例，EasyPay V2 校验支付金额和支付入口。新配置加密写入，读取失败时中止合并。 |
| P2 09、10、11、12、13 | 卡片与汇总源自同一组候选项。复用渠道配置，减少页面查找与模型排序的重复计算。清理参数错误和存储故障分别处理。 |
| P3 14、15 | 删除空的支付冲突校验及手工主键重置逻辑，补齐格式检查和 CI 约束。 |

复审时同步调整自动路由对限额查询失败、候选耗尽和 EasyPay V2 来源的处理。部署准备脚本不再打印生成的连接密码和密钥。

- 本地 PostgreSQL 16.6 每轮混合 8 个指定和自动渠道的事务，每笔 25，限额 100。连续 3 轮均提交 4 笔，数据库合计 100。测试在独立 schema 内验证事务准入和写入，未调用第三方支付服务。
- Go 单元测试、`go vet`、Go 服务编译、前端类型检查、ESLint 和 Vite 生产构建通过。前端全量 417 个文件、3519 项通过，其中关键回归 36 个文件、714 项通过。Vite 仍提示部分压缩后资源超过 500 kB。
- 本地部署脚本检查覆盖 Compose 安全选项、网关环境、容器资源、Apple 容器生命周期和 Caddy 缓存规则。当前环境缺少可用 Docker CLI，简单模式 Compose 渲染与完整 Docker 集成测试待验证。真实支付、退款、微信授权、宝塔升级演练和容量压测仍需单独验收。
- 无生产数据改动。此前已经删除的支付实例、已归档的订单引用及缺失的备份文件均需按原始记录人工核对。现有旧 JSON 未批量重写。

## v2.1.6 上游 `v0.2.30` ~ `v0.2.32` 核心吞并记录

基于上游 `Wei-Shaw/sub2api` `v0.2.29 → v0.2.32` 全量核心能力吞并，严格保持我方 VSVE UI、交互逻辑（含 API Key 7 列极简表与「填入 CC Switch」弹窗）、多币种、站内变动与宝塔单容器单进程架构不变（跳过上游 Supervisor 子进程热升级模块）：

- **新模型与官方定价**：合入 Claude Opus 5.6 / Sonnet 5.6（含 1M 上下文、adaptive thinking、`output_config.effort`、Opus Fast 2×、Bedrock 全球推理配置与前端预设）、Kimi（K3.1 Pro / K3 / K2.7 Code）、智谱（GLM-4.5V / 4.6V / 5.3-FlashX / 5.4）、MiniMax（M4 / M4-Highspeed + 国内站 `api.minimax.cn` 新版 M Plan 额度查询）、Gemini Nano Banana 3（`POST /v1beta/interactions` 与分组 8K 图片单价，迁移重编号为 `259_group_image_price_8k.sql`）及 System One（Jev / Clef / Clef-2）。
- **网关稳定性、风控与媒体能力**：合入 Anthropic 非流式断连防漏记账（`gateway.non_stream_client_disconnect_timeout`）、GPT-6.2/6.3 提示词缓存优化与 Codex 基线 `0.177.3`、组合分组 `composite_no_available_accounts` 自定义错误透传、OpenAI / Claude Safeguard 同口径风控审计、`/v1/files` 与 `video_read` 内存抽帧桥接（默认关闭）、独立生图倍率修正、SearchApi 搜索提供商及一批 Codex / WebSocket / Anthropic / Antigravity 兼容性修复。
- **前端逻辑与后台字段对齐**：合入前端并发刷新用户信息防余额回退/串扰修复、用量预读下界分页修正、管理后台 8K 图片价 / `video_read` 开关 / 清空描述修复 / 用量清理预览与 `parse5` 安全依赖 override，完整保留我方所有 VSVE 前端视觉、交互与拖拽排序功能。
- **Playground 与 API Key 菜单精修**：Playground 改为按当前所选 API Key 实时调用 `GET /v1/models` 拉取最新可用模型（切换 Key 自动刷新并保留模型广场倍率信息与自定义模型 ID 兜底），移除顶部无用的「导出配置」与「+ 新对话」按钮；API Key 操作菜单完整定名为「导入 CC Switch」，同步包含上次未发镜像的 7 列极简表与「填入 CC Switch」弹窗精修。

## v2.1.5 改动与发布记录

**站内变动（Site Changes）全栈功能（迁移 `257_site_model_changes.sql`）**：
- 新增目录快照对比引擎与持久化表 `site_model_changes`（含复合索引 `idx_site_model_changes_order_group` 与事务咨询锁 `pg_advisory_xact_lock`），自动记录各分组的新增模型、下线模型与价格变动（涨价 / 降价 / 综合调整），并通过实时 `JOIN groups` 返回最新分组名与平台。
- 读路径采用后台 SWR 非阻塞刷新机制（`TriggerBackgroundRefresh`），普通读请求不阻塞；仅管理员可通过 `?refresh=1` 触发 5 秒限频强制同步。
- 顶部导航栏新增单实例「站内变动」快捷弹窗（`SiteChangesPopover`），控制台新增 `/changes` 时间线页（`SiteChangesView`），共用共享未读状态（`useSiteChangesState`）并全面接入 `AbortController` 取消过时请求；后台系统设置支持开关控制 `site_changes_enabled`。

**API Key 表单 / 列表改版与 CC Switch 升级（迁移 `258_api_key_notes.sql`）**：
- 新增 `api_keys.notes` 备注字段并纳入 Ent 原生模型；列表名称列下方展示备注摘要，操作列收拢为极简图标与 `...` 悬浮菜单（支持 Escape、滚动与窗口缩放自动关闭）。
- 拆分并重构 `ApiKeyFormModal.vue` 与 `ApiKeyGroupPicker.vue`（复用共享 `Toggle` 组件）：名称、消费上限与有效期直达操作，备注/分组路由/速率限制/IP 黑白名单/自定义 Key 收纳至可折叠「高级设置」，底部展示实时摘要。非 USD 币种下编辑采用脏标记保留底层 USD 精确值，弹窗内切换币种实时换算；支持编辑无分组或原专属分组被撤销的 Key。
- 升级 `CcSwitchImportModal.vue` 与 `ModelCombobox.vue`：接入模型广场真实分组模型列表（带 60s TTL 缓存），支持 Claude Haiku / Sonnet / Opus 分层模型与多自定义端点切换，超长 URL 自动精简以兼容 Windows 深度链接上限。

**上线反馈（12-17）修复与安全加固**：
- 修正窄屏/弹窗响应式细节、验证码组件尺寸观察与门户/控制台页面标题及交互一致性。
- 后端 `POST /api/v1/keys` 拒绝过去时间与非法格式的 `expires_at`；搜索关键词统一按 Unicode rune 截断防止多字节 UTF-8 乱码；统一 API Key 名称与备注纯文本清洗，避免 `&` / `"` / `'` HTML 实体双重转义；前端 `keysAPI.createWithPayload` 改用具名对象入参与 `catch (error: unknown)` 类型安全错误处理。

本轮验证通过：后端 `go vet ./...`、`go vet -tags=unit`、相关包单元测试（`migrations`、`handler/...`、`server/...`、`cmd/server/...`、`service`、`repository`）与 `go build -mod=readonly ./cmd/server` 全部通过；前端针对性单测（7/7 文件，75/75 用例）、`make test-frontend-critical`（36/36 文件，691/691 用例）、`pnpm run check:i18n`、`vue-tsc --noEmit`、ESLint 与 `pnpm run build` 全部通过。

## v2.1.4 改动与发布前加固

**本地备份与管理后台修复（`33a493928`）**：
- 未配置 S3 时自动降级至应用数据目录 `backups/` 进行本地备份（统一通过 `config.GetDataDir()` 解析），新增 `GET /api/v1/admin/backups/:id/download` 本地流式下载（需 step-up 2FA）；S3 仅填写部分字段时拒绝创建并返回 `BACKUP_S3_CONFIG_INCOMPLETE`；`GET /api/v1/admin/backups/s3-config` 返回 `secret_configured` 状态。
- 移除已废弃的旧版分组排序接口 `PUT /api/v1/admin/groups/sort-order` 及分组弹窗排序组件，分组列表统一使用 `PUT /api/v1/admin/groups/display-order`；`UsersView` 非手动排序态新增一键「开启拖拽排序」按钮（配合 `DataTable.resetSort`）。
- 公告标题校验改为按 UTF-8 字符数 `MaxRuneLen(200)`，`AnnouncementsView` 内联展示校验与接口错误。
- 新增 `PortalCode.vue` 本地词法高亮组件（用于门户首页、快速开始与接口文档）；将参考汇率日期/离线估算提示从顶栏 `CurrencySwitcher` 移至后台 `SettingsView`；修正 `AppSidebar` 运维监控图标与 `.vsve-target-cursor` 引导层叠顺序。

**备份恢复与安全加固（`ddfb4ed8e`）**：
- PostgreSQL 恢复命令启用 `ON_ERROR_STOP=1`。SQL 失败会返回错误，事务保持回滚状态。
- S3 设置读取只把“未找到”视为未配置。其他存储读取错误会向上返回，更新配置时不会用空密钥覆盖旧密钥。
- S3 客户端缓存按完整连接配置复用。端点、桶、区域、密钥或前缀改变后会创建新客户端。
- 拒绝负数备份过期天数，备份与恢复互斥，清理逻辑同时检查记录中的 `expires_at`。
- 清理重启后的本地临时文件及无记录归档，失败本地记录即使没有 `local_key` 也可以删除。
- 下载接口返回 Blob JSON 错误时继续识别 `STEP_UP_REQUIRED`，管理员可以正常重新验证。

本轮定向验证通过。验证包含 Go 备份服务与 `pg_dump`/`psql` 测试、真实 PostgreSQL 17.12 迁移和恢复回滚测试、前端 Blob 错误解析测试、ESLint 与 Vue TypeScript 类型检查。生产发布仍以标签工作流结果和部署后的镜像摘要为准。

## 问题、处理建议与实现摘录

| 范围 | 问题与影响 | 处理建议和本次实现摘录 |
| --- | --- | --- |
| 资金安全 | 余额不足时继续全额扣款，并发结算会产生负数 | 在事务中锁定钱包，只扣可用资金。单笔及批量共用 `LEAST($1::numeric, GREATEST(wallet.balance, 0))`，保留原有欠款 |
| 计费一致性 | 实扣低于标价时，日志和余额通知可能仍按原价计算 | 用 `usageLog.ActualCost = result.BalanceCharged`，按实扣重建原余额。上游成本、密钥配额和速率消耗仍按实际服务量计算 |
| 缓存 | Redis 单独扣款可能产生新负数 | 使用 `math.max(0, balance - tonumber(ARGV[1]))`。余额耗尽后使缓存失效，下一次钱包计费请求重新检查余额 |
| 钱包 | 历史欠款可能产生负的预计天数 | 展示前使用 `Math.max(0, availableBalance.value)`，不改动账本 |
| 登录 | 登录接口返回 401 时页面跳转，弹窗内错误消失 | 区分认证请求和会话失效，在表单 `role="alert"` 区域展示 `errors.login = message` |
| 布局 | 设置页的悬浮按钮遮住底部保存操作 | 为设置页预留底部空间，返回顶部采用 `footerClearance + (contactInfo ? 76 : 24)`，客服按钮同步上移 |
| 窄屏 | 注册窗口过窄时强制拉伸验证框会裁切组件 | 观察容器尺寸，使用 `width > 0 && width < 300 ? 'compact' : props.size`。切换尺寸后废弃原验证结果，卸载时断开观察器 |
| 首屏性能 | 加载层延迟淡入，Vue 挂载会提前清空占位内容 | 加载层移至应用根节点外，挂载后在 `requestAnimationFrame` 中淡出。保留按需加载路由与语言资源 |
| 外币 | 日元等显示汇率长期使用固定值 | 公开接口 `GET /api/v1/settings/exchange-rates` 读取 currency-api 的美元日参考价，进程缓存 6 小时，失败后 10 分钟再试，服务端拒绝超期或缺项数据。参考汇率日期或离线估算提示已于 v2.1.4 移至后台系统设置页（`SettingsView`）。CNY 沿用站点汇率，USD 为 1，禁止用于支付结算 |
| 金额规范 | 在线分组列表选择人民币后仍能看到美元用量 | 用 `formatSiteMoney(usageMap.get(row.id)?.today_cost ?? 0)` 替代模板美元前缀。订阅、账号统计、分组价格预览和余额也接入公共格式化。支付原币和录入单位保留业务含义 |
| 排序 | 用户、渠道、IP 和分组列表无法直接拖拽 | 复用 `DataTable` 的 `@reorder`。按 # 升序启用，提交前后两组 ID。只交换选中记录的位置，服务端发现过期顺序返回 409。分组仍用既有 `sort_order`，另外三表使用迁移 256 的 `display_order`；v2.1.4 已移除旧版 `PUT /api/v1/admin/groups/sort-order` 及分组排序弹窗 |
| 模型广场 | 从控制台打开模型页面会离开控制台布局 | 复用 `/pricing?embedded=1`，按 `props.embedded ? 'table' : 'cards'` 决定默认视图，遵守模型广场开关 |
| 国际化 | 菜单和个人设置只接受中英文 | 共用 `availableLocales` 并按需加载。繁体使用本地 OpenCC 转换简中语言包，日、韩、德、俄、越仅覆盖部分常用短语，其他文案回退英文。组件内直接写入的双语文案尚需逐页迁移 |
| 部署 | 标准 Compose 挂载 /app/data 时，入口脚本可能将密钥写至卷外或尝试移除挂载目录 | 检测已挂载目录，选用 `APP_DATA_DIR=/app/data`。宝塔单卷仍以 /data/app 为准。旧部署更新前核对原配置和密钥实际位置并备份 |
| 维护 | 旧示例、版本记录和发布包中的图片路径容易误导后续开发 | 合并前端旧说明，入口见 [文档索引](README.md)。保留已应用迁移、真实代理管理和协议兼容名称。打包脚本复制 `docs/screenshots/baota` 并保留手册相对路径 |

## 验收范围

- 线上用邮箱分别进入普通用户与管理员控制台，查看钱包、使用日志、模型广场、分组、用户、IP、账号、渠道定价及设置，随后退出。没有执行生产压测、充值、调账、修改配置或发布。
- 本地为 macOS arm64，Go release 模式嵌入生产前端，PostgreSQL 16.6、Redis 7.4.2。集成测试以 Go overlay 替换测试容器的启动代码，连接隔离实例。单独的运行实例使用空库安装并重启核对。
- 后端默认、unit、integration 和 go vet 通过。覆盖 16 路并发扣款、零余额拒绝下一次密钥请求、筛选排序与过期请求。四类列表都通过本地管理 API 保存并回读顺序。使用本地零余额用户的有效密钥请求 /v1/responses，返回 HTTP 403 和 INSUFFICIENT_BALANCE。
- 集成套件有 14 项跳过，其中 9 项审计测试在另一套空库和 Redis 中单独补跑通过。余下 5 项依赖外部 TLS 采集服务、Linux x86_64 样本、TypeSafe 服务、OpenAI 计数 API 或本地插件包。已恢复并通过原先被跳过的 Redis 批量并发负载测试。
- 前端 ESLint、类型检查、生产构建、405 个测试文件共 3373 项及关键测试集通过。关键集 691 项与全量有重叠。窄屏组件测试覆盖 264 和 320 像素切换，仅使用 SDK 模拟对象。构建仍提示部分分块大于 500 kB。
- 空目录启动完成远程价格下载，合并 25 个兜底模型后共 373 个。渠道同步查询返回 OpenAI 156、Anthropic 34、Gemini 32。币种接口返回 9 种参考汇率。数量只说明这次数据快照，不应写死为后续验收标准。

## 本机容量抽测

用 Python 线程池在回环地址发起 HTTP 请求。每个接口分别以 8 和 32 并发执行 120 和 480 次，共 1800 次，无失败。没有经过公网、HTTPS 反代或模型推理。数据量为初始安装规模，数据库关闭了同步落盘，结果不能作为生产承诺。

| 路径 | 8 并发 P95 | 32 并发 P95 | 32 并发每秒成功数 |
| --- | --- | --- | --- |
| /health | 5.26 ms | 13.65 ms | 4039.5 |
| /api/v1/settings/public | 4.21 ms | 15.31 ms | 3272.4 |
| /api/v1/admin/groups | 5.85 ms | 20.66 ms | 2496.3 |

## 发布前仍需验证

1. 余额不足的最后一笔按可用余额收取。已被上游接受的并发请求可能产生无法收回的成本。真实 CC Switch 流式调用、订阅和免费模式应分开验收。
2. 需要夸克真机验证 Cloudflare 组件和窄屏保存操作。补全地区语言的业务说明及直接写入组件的文案。
3. 本机没有 Docker，尚未验证宝塔目标镜像、内置 PostgreSQL 17、Nginx 流式转发和备份恢复。发布前应在隔离副本核实镜像摘要、卷路径、迁移 256 和重启持久化。不要把 latest 当作已验证的镜像摘要。
