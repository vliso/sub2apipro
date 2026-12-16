# VSVE 上线前代码评审与本地验收

> 历史验收记录。适用范围仅限下述测试环境与构建，不能作为当前版本的上线结论。

本次检查基于 `b0d971761` 及本地工作区中的 VSVE 定制。统计仅适用于本轮构建。后续发布应以待发布提交重新运行，避免将这里的数量当作固定门槛。

**发布判断为暂缓生产放行。** 首轮本地回归测试无失败。后续价格联网复测出现间歇超时，详见[宝塔验收记录](./BAOTA_RELEASE_CHECK_CN.md)。普通用户注册、登录、密钥管理、模型列表和用量查询已在本机联通。真实模型生成、支付渠道回调和外部身份服务尚未完成联调。安全相关工作覆盖日志最小化、测试数据隔离和现有回归测试。本次未做渗透测试、生产压测或生产部署。

## 验收记录

| 检查 | 通过 | 跳过 | 说明 |
|---|---:|---:|---|
| 前端全量 | 3,352 | 0 | 402 个文件 |
| 前端关键回归 | 688 | 0 | 36 个文件，属于全量子集 |
| Go 默认 | 8,078 | 4 | 顶层用例 |
| Go `unit` | 14,282 | 8 | 顶层用例，包含专用 PostgreSQL 和 Redis 测试 |
| Go `integration` | 8,347 | 5 | 顶层用例，使用本机数据库及临时 Go overlay |
| 真实 HTTP `e2e` | 2 | 9 | 两项顶层流程通过，另含通过的 `ModelList` 子测试 |
| Chrome 页面 | 44 | 0 | 11 条路由 × 2 种视口 × 模型广场开关两种状态 |
| Chrome 再检查 | 20 | 0 | 等待看板请求结束再导航，观察期服务端无新 ERROR 日志 |

Go 三组测试有重叠。跳过数按各组顶层用例分别计算。`go vet ./...`、E2E 包的 `go vet`、golangci-lint v2.14.0、ESLint、Vue 类型检查、双语键检查、Vite 构建和 `CGO_ENABLED=0 go build -tags embed -trimpath` 均通过。首轮本地可执行文件的 SHA-256 为 `6bd9cb8cc7e938dd08826e06d35e81cca392e5847d20a4d2c1cb78997ae9989c`。此哈希只用于识别本轮测试对象。

- 本机使用 Go 1.27.5、PostgreSQL 16.6 和 Redis 7.4.2。Docker 不可用，临时 overlay 将三处 Testcontainers 启动步骤改为连接本机专用库和隔离的 Redis 数据库，保留业务断言。标准容器启动流程仍需 CI 验证。额外的管理和审计测试使用独立数据库，审计 Redis 使用独立套接字。
- 启动和多次重启后均有 308 条迁移记录。工作目录缺少价格文件时首次初始化失败，补齐资源后先加载 225 个模型，最终两次重启从本地数据文件加载 373 个模型。观察到远端哈希请求超时，数量仅能证明本地数据成功加载，不能证明价格已与目标生产版本一致。
- Chrome 使用 1440 × 950 和 390 × 844 两种视口。检查 `/`、`/pricing`、`/quickstart`、`/docs`、`/status`、`/dashboard`、`/wallet`、`/playground`、`/keys`、`/usage`、`/profile`。通过桌面注册、移动视口登录后检查路由、内容、横向溢出、控制台和 HTTP 错误。模型广场关闭时预期跳转首页，开启时验证空目录。移动视口使用 Chrome 模拟，未覆盖真机 Safari。
- 临时实例开放注册，关闭邮箱和交互验证，后续为新测试用户配置 10 USD 测试余额并绑定可用分组。初始无分组时模型列表返回 403，配置后返回 200 并通过 JSON 结构检查。测试结束时活跃密钥为 0，临时设置已恢复，隔离服务均已停止。未改写已应用的 SQL 迁移。

## 逐项评审

以下代码为修复后的关键片段。优先级按用户影响排序，P1 直接影响金额、请求归属或运行可靠性，P2 影响性能、展示或排障，P3 影响维护效率。

### 01 · P1 · 充值手续费与订单金额不一致

**问题**　[支付页](../frontend/src/views/user/PaymentView.vue)曾固定按分向上取整。100 JPY、费率 1.1% 时页面显示 101 JPY，实际应收 102 JPY。二进制浮点误差也会使整分边界多收一分的预览出现。

**建议与处理**　[统一报价函数](../frontend/src/components/payment/currency.ts)按[后端规则](../backend/internal/payment/fee.go)用十进制先向上取手续费，再计算合计。充值、订阅和渠道预览复用，订单仍提交用户原始输入。将锁文件中已有的 `decimal.js` 10.6.0 声明为直接依赖。

```ts
const amount = new Decimal(base)
const fee = amount.times(feeRate).div(100).toDecimalPlaces(digits, Decimal.ROUND_UP)
return { fee: fee.toNumber(), total: amount.plus(fee).toDecimalPlaces(digits, Decimal.ROUND_HALF_UP).toNumber() }
```

### 02 · P1 · 切换支付币种后输入精度失效

**问题**　[金额输入框](../frontend/src/components/payment/AmountInput.vue)固定两位小数，日元允许输入小数，KWD 第三位被拒绝。独立的符号表还将部分币种显示成美元。

**建议与处理**　复用币种符号和精度，匹配[后端货币表](../backend/internal/payment/currency.go)。切换币种后清空不兼容数值，保留仍然有效的整数。测试覆盖 KWD 转 JPY、MGA、UGX 和 USD 边界。

```ts
const currencySymbol = computed(() => symbolFor(currencyCode.value))
const currencyDigits = computed(() => paymentCurrencyFractionDigits(currencyCode.value))
const amountPattern = computed(() => currencyDigits.value === 0
  ? /^\d*$/
  : new RegExp(`^\\d*(\\.\\d{0,${currencyDigits.value}})?$`))
```

### 03 · P1 · 从链接进入 Playground 可能使用另一把密钥

**问题**　[Playground](../frontend/src/views/user/PlaygroundView.vue)仅加载前 50 项。指定密钥不在第一页时，旧逻辑默选第一项，导致用量记入其他密钥。

**建议与处理**　只在链接未指定密钥时默认选第一项。指定项缺失就按 ID 补查，失败、停用或 ID 无效时禁止发送并提示重新选择。已覆盖跨页和无效参数。

```ts
if (!activeKeys.value.some((k) => k.id === id)) {
  const key = await keysAPI.getById(id).catch(() => null)
  if (key?.id !== id || key.status !== 'active') return
  activeKeys.value.push(key)
}
selectedKeyId.value = id
```

### 04 · P1 · 请求过程中切换流式开关会用错解析器

**问题**　请求发送后重新读取页面开关，用户在响应头到达前切换设置会造成 SSE 与 JSON 解析混用。

**建议与处理**　保存请求发出时的设置，优先识别明确的响应类型。用延迟响应和服务端回退 JSON 两种场景做[回归](../frontend/src/views/user/__tests__/PlaygroundView.spec.ts)。

```ts
const stream = params.stream
// 发送请求时将 stream 写入请求体。
const mime = res.headers?.get('content-type')?.split(';')[0].trim().toLowerCase()
const isSSE = mime === 'text/event-stream' || (stream && mime !== 'application/json')
```

### 05 · P1 · 手机号仓储类型断言缺少检查

**问题**　[登录服务](../backend/internal/service/auth_service.go)在多个分支直接断言 `PhoneLookupRepository`。替代仓储缺少该接口时会 panic。

**建议与处理**　手机号分支入口检查一次并复用结果。缺少能力时返回服务不可用。新增 `TestVerifiedPhoneRequiresPhoneRepository`。

```go
var phoneRepo PhoneLookupRepository
if verifiedPhone != "" {
    var ok bool
    phoneRepo, ok = s.userRepo.(PhoneLookupRepository)
    if !ok || phoneRepo == nil {
        return nil, nil, ErrServiceUnavailable
    }
    user, err = phoneRepo.GetByPhone(ctx, verifiedPhone)
}
```

### 06 · P1 · 第三方错误内容进入应用日志

**问题**　[行为验证](../backend/internal/repository/geetest_captcha_verifier.go)和[一键认证](../backend/internal/repository/geetest_onelogin_verifier.go)将外部非成功响应原文拼入错误，服务层还记录供应商自由文本，增加日志留存不必要数据的风险。

**建议与处理**　状态异常只保留操作名和状态码，业务失败移除原始描述。用本地模拟服务返回带标记的 502，断言错误中没有响应原文。

```go
if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("geetest validate unexpected status %d", resp.StatusCode)
}
```

### 07 · P2 · 用户名查询与部分索引不匹配

**问题**　[用户仓储](../backend/internal/repository/user_repo.go)对列执行 `LOWER(TRIM(username))`，再排序取首行。真实 PostgreSQL 的 `EXPLAIN` 显示旧查询扫描邮箱索引后过滤。

**建议与处理**　写入时去首尾空白并回填持久化结果，查询复用与迁移 253 匹配的条件和 `Only(ctx)`。新计划使用 `users_username_lower_unique_active` 的 `Index Cond`。已验证改名、大小写、软删除和重用。未测生产数据量的耗时百分比。

```go
col := s.C(dbuser.FieldUsername)
s.Where(entsql.P(func(b *entsql.Builder) {
    b.Ident(col).WriteString(" <> '' AND LOWER(").Ident(col).WriteString(") = ").Arg(normalized)
}))
```

### 08 · P2 · 长流式消息反复扫描旧文本

**问题**　[SSE 解析器](../frontend/src/utils/playgroundStream.ts)每次读取后从缓冲区开头搜索换行，长单行拆成小块时重复扫描。

**建议与处理**　每次只扫描新解码内容，缓存未终止的行片段，跨块保留 CR 状态。保留 8 Mi 个字符的事件上限、UTF-8 解码和取消读取。新增 512 KiB 长行、128 字节分块回归。

```ts
const skipLF = previousCR && char === '\n'
previousCR = char === '\r'
if (skipLF) { start = i + 1; continue }
if (char !== '\n' && char !== '\r') continue
```

### 09 · P2 · 生成过程中反复处理历史 Markdown 和滚动

**问题**　增量响应触发父组件渲染，旧消息重复执行 Markdown 解析和净化，滚动更新也随分块频率增加。

**建议与处理**　[独立消息正文组件](../frontend/src/components/playground/PlaygroundMarkdown.vue)使用计算属性，保留 DOMPurify。滚动合并到每帧一次，卸载时取消。

```ts
const props = defineProps<{ content: string }>()
const html = computed(() => renderMarkdown(props.content))
```

### 10 · P2 · 指针静止后仍持续读布局和写样式

**问题**　[全局光标](../frontend/src/components/common/VsveTargetCursor.vue)挂载后不断调度下一帧，即便页面没有交互也保持循环。

**建议与处理**　移动、按压、滚动或尺寸变化时唤醒，位置收敛后停止。移除未使用的根元素引用。测试确认同帧合并、静止停止、再次唤醒和卸载清理。

```ts
function requestTick(): void {
  if (!rafId && isVisible.value && !document.hidden) rafId = window.requestAnimationFrame(tick)
}
```

### 11 · P2 · 钱包稀疏日期和请求失败都可能画成零消费

**问题**　[钱包](../frontend/src/views/user/WalletView.vue)直接按返回行画图，只有一天消费时替换为六个零点。接口失败时也显示零金额，首尾日期可能错位。

**建议与处理**　按本地日历生成连续 30 日，优先使用 `actual_cost`，只对缺失日期补零。区分加载、失败和真实零消费。[测试](../frontend/src/utils/__tests__/walletTrend.spec.ts)覆盖跨年、闰日、乱序、单日和零实际扣费。

```ts
const costs = new Map(rows.map((row) => [row.date, row.actual_cost ?? row.cost]))
return dates.map((date) => costs.get(date) ?? 0)
```

### 12 · P2 · 模型广场关闭后继续请求目录

**问题**　真实浏览器在两个视口都观察到 Playground 请求已关闭的模型目录并收到 404。

**建议与处理**　根据公共设置跳过请求，停用选择按钮并给出中英文说明。关闭时复查跳转及提示，开启时复查目录加载。

```ts
const catalogDisabled = computed(() => appStore.cachedPublicSettings?.model_plaza_enabled === false)
const [plazaRes, keysRes] = await Promise.allSettled([
  catalogDisabled.value ? null : getModelPlaza(),
  keysAPI.list(1, 50, { status: 'active' }),
])
```

### 13 · P2 · 模型厂商被兼容协议覆盖

**问题**　[厂商识别](../frontend/src/components/modelPlaza/catalogUtils.ts)过早匹配平台名，经 OpenAI 兼容渠道提供的 DeepSeek、Qwen 等显示错误品牌。

**建议与处理**　优先使用明确的模型名称特征，未知名称再查平台映射。新增六组用例。

```ts
if (n.includes('deepseek')) return 'deepseek'
if (n.includes('qwen') || n.includes('qwq') || n.includes('wanx')) return 'qwen'
// 其余名称规则也在平台映射之前。
return platformVendors.get(platform.trim().toLowerCase()) ?? 'other'
```

### 14 · P2 · 浏览器禁止存储时币种偏好初始化异常

**问题**　[展示货币](../frontend/src/composables/useSiteCurrency.ts)在 `try` 之前读取 `window.localStorage`，浏览器禁用存储时 getter 本身就可能抛错。

**建议与处理**　读、写、清除都将属性访问纳入异常处理。持久化失败时保留内存中的用户选择，并测试 getter 抛错。

```ts
if (typeof window === 'undefined') return null
try {
  const stored = window.localStorage.getItem(STORAGE_KEY)
  return isSupportedSiteCurrencyCode(stored) ? (stored.trim().toUpperCase() as SiteCurrencyCode) : null
} catch {
  return null
}
```

### 15 · P2 · 端到端测试入口和接口契约过时

**问题**　[后端 Makefile](../backend/Makefile)引用不存在的脚本。旧用例使用过时路径，辅助文件还宣称支持未实际接入的 Mock 模式。

**建议与处理**　合并测试入口并关闭测试结果缓存。[用户流程](../backend/internal/integration/e2e_user_flow_test.go)使用一次性普通用户、随机测试密码和真实 `/api/v1` 响应结构，测试结束删除密钥。模型列表独立为子测试，受限时明确跳过。

```makefile
test-e2e: test-e2e-local

test-e2e-local:
	go test -count=1 -tags=e2e -v -timeout=300s ./internal/integration/...
```

### 16 · P2 · 配置契约遗漏与长期跳过的占位测试

**问题**　[设置契约](../backend/internal/server/api_contract_test.go)未随品牌默认值、币种和验证设置更新，首轮单元测试失败。钉钉关闭状态测试无条件跳过。

**建议与处理**　更新两组完整 JSON 期望，分别保留显式品牌和默认品牌场景。把钉钉用例移入共享测试环境所在的 [unit 测试文件](../backend/internal/handler/auth_oauth_captcha_start_test.go)，验证实际跳转。

```go
handler.DingTalkOAuthStart(c)
require.Equal(t, http.StatusFound, recorder.Code)
require.Equal(t, dingTalkOAuthDefaultFrontendCB+"#error=dingtalk_not_enabled", recorder.Header().Get("Location"))
```

### 17 · P3 · 迁移指南和开发命令互相矛盾

**问题**　[迁移指南](../backend/migrations/README.md)提到不存在的 `migrate-down`，与启动时执行整个 SQL 文件的行为冲突。旧 README 的单元命令未打开 `unit` 标签，关键用例数量也会过期。

**建议与处理**　改为一次性测试库启动、核对记录、再次启动和恢复演练。已经执行的迁移保持原样。更新中英文 README、开发指南和关键回归清单。

```sh
make test-frontend-critical
(cd backend && go test -count=1 -tags=unit ./...)
```

### 18 · P1 · 价格缓存写入中断或替换失败

**问题**　直接覆盖目录文件在写入过程中会截断旧内容。写入失败后继续更新内存会导致重启前后价格不同。

**建议与处理**　[价格服务](../backend/internal/service/pricing_service.go)使用同目录临时文件，写完后同步、关闭并重命名。已有价格时正文保存失败保留旧目录。首次无快照时允许仅内存加载并告警。正文与摘要分别替换，启动按正文重算摘要。

    if err := replacePricingFile(pricingFile, body); err != nil {
        // 已有快照时终止本次替换
        if hasPrices { return fmt.Errorf("save pricing catalog: %w", err) }
    }

### 19 · P1 · 远端刷新可能跳过损坏的本地定价层

**问题**　热重载与远端刷新原先分别构建目录。若刷新时覆盖文件正在写入，可能暂时丢失覆盖价格。备用文件也曾在解析前被复制到缓存。

**建议与处理**　串行更新，共用结构校验和前后指纹检查。校验失败时停止替换，备用文件成功解析后再保存。冷启动保留原有兼容行为，损坏的可选层可能被跳过，运营需核对生效价。见[回归测试](../backend/internal/service/pricing_service_hot_reload_test.go)。

    s.updateMu.Lock()
    defer s.updateMu.Unlock()
    data, fingerprint, err := s.buildPricingDataWithStableLayers(body)
    if err != nil { return err }

### 20 · P2 · 同一轮价格刷新重复请求摘要

**问题**　启动检查和定时检查发现变化后，下载方法会再次请求哈希端点。远端超时时额外消耗下载时间，大小写差异也会导致重复下载。

**建议与处理**　复用本轮获取的非空摘要，忽略十六进制字母大小写。保留正文与远端摘要不匹配时告警并下轮重试的兼容行为。

    if localHash == "" || !strings.EqualFold(remoteHash, localHash) {
        return s.downloadPricingDataWithHash(remoteHash)
    }

### 21 · P1 · 两款 Gemini TTS 断网备用价格偏低

**问题**　[备用目录](../backend/resources/model-pricing/model_prices_and_context_window.json)中的 Pro 和 Flash 音频输出价分别为每百万 10 和 2.5 美元，低于同步目录中的 20 和 10 美元。Pro 还继承了文本模型的阶梯与不适用的能力标记。

**建议与处理**　按本次核对的标准目录修正两款备用价。保留渠道映射。已有同名缓存时需核对实际生效值。下例验证 1 倍费率下的 Pro 金额。

    cost, err := billing.CalculateCost("gemini-2.5-pro-preview-tts", UsageTokens{InputTokens: 1000, OutputTokens: 2000}, 1)
    require.NoError(t, err)
    require.InDelta(t, 0.041, cost.TotalCost, 1e-12)

### 22 · P2 · 门户示例仍引用退役模型

**问题**　首页、文档和快速开始中的 Sonnet 4.5 示例会让使用直连渠道的用户复制旧型号。

**建议与处理**　把公开示例改为同步目录中能查到的 Sonnet 5.5。实际使用以分组开放的模型为准，保留已有渠道配置。

    model: 'claude-sonnet-5-5',

## 生产放行前仍需验证

1. **模型与支付**　9 项外部 E2E 依赖真实 Claude、Gemini 配置或指定路由模式。模型列表成功未覆盖生成、流式计费、上游故障恢复。支付只验证本地逻辑，仍需在目标渠道沙箱确认下单、回调、重复回调、入账和退款。第三方验证码、短信、邮箱和 OAuth 的真实服务未联调。
2. **部署配置**　临时实例有自动生成加密材料、支付签名配置、代理和跨域配置等启动提示。生产应核对稳定密钥管理、代理和来源配置、目标价格文件及远端同步状态。未读取或更改生产配置。
3. **未运行的条件用例**　Go 各套件中仍有外部网络与采集服务、官方客户端样本、线上内容审核与令牌对比、可信插件包及历史 PostgreSQL 空字段场景。SQLite 测试结构无法复现该历史数据。跳过项目不能计作通过。
4. **可复现性与容量**　在确认的发布提交上运行标准 Docker 集成和目标环境构建。按实际流量目标验证并发、延迟、资源占用、备份恢复和回滚。当前工作区包含评审前已有的未提交定制，不应把基线提交直接视作发布包。
5. **非阻断提示**　构建存在 Node 弃用提示、Browserslist 数据过期和 Vite 同一模块同时静态与动态导入的警告。快速整页导航时后端会将请求取消记录为 ERROR，等待请求结束后复查未出现。后续可对明确的客户端取消单独分级并保留真实数据库异常。

## 复跑方式

本机隔离环境的价格同步、宝塔反代模板和容量测量记录见[宝塔预发布及上线验收记录](./BAOTA_RELEASE_CHECK_CN.md)。目标 Linux 主机与真实上游服务尚待验证。

从仓库根目录执行。标准集成套件需要 Docker。额外数据库用例按测试文件要求提供 `SCOPED_ADMIN_TEST_DSN`、`PROMPT_AUDIT_TEST_POSTGRES_DSN` 和 `PROMPT_AUDIT_TEST_REDIS_ADDR`，分别使用一次性测试资源。不要将其指向业务库。

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run lint:check
pnpm --dir frontend run typecheck
pnpm --dir frontend run test:run --maxWorkers=3 --minWorkers=1
make test-frontend-critical
pnpm --dir frontend run build
cd backend
go vet ./...
golangci-lint run --timeout=30m ./...
go test -count=1 ./...
go test -count=1 -tags=unit ./...
go test -count=1 -tags=integration ./...
CGO_ENABLED=0 go build -tags embed -trimpath -o bin/sub2api ./cmd/server
```

用专用数据库、Redis 和运行目录启动构建产物，确认临时用户可注册并拥有可用分组和测试额度。`BASE_URL` 对应本机测试实例，以下端口为示例。此命令会创建测试用户。如需运行外部测试，先确认供应商测试账号、费用和路由模式。

```sh
BASE_URL=http://127.0.0.1:8080 make test-e2e
```
