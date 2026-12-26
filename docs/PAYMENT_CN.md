# VSVE (`sub2apipro`) 支付系统配置指南

VSVE 内置完整支付系统，支持用户自助余额充值与订阅套餐购买，无需部署独立支付服务。

---

## 目录

- [支持的支付方式](#支持的支付方式)
- [快速开始](#快速开始)
- [系统设置](#系统设置)
- [服务商配置](#服务商配置)
- [服务商实例管理与退役机制](#服务商实例管理与退役机制)
- [Webhook 配置](#webhook-配置)
- [支付流程与限额校验](#支付流程与限额校验)
- [升级与密钥安全提示](#升级与密钥安全提示)

---

## 支持的支付方式

| 服务商 | 渠道标识 (`provider_key`) | 支持的支付方式 | 说明 |
| --- | --- | --- | --- |
| **易支付 V1（MD5）** | `easypay` | 支付宝、微信支付、自定义方式（如 `qqpay`） | 兼容传统 EasyPay MD5 签名协议的聚合支付 |
| **易支付 V2（RSA2）** | `easypay_v2` | 支付宝、微信支付、自定义方式（如 `qqpay`） | 兼容新版 EasyPay V2 API（`SHA256WithRSA` 签名与平台公钥验签） |
| **支付宝官方** | `alipay` | 桌面扫码 / 电脑网站支付 / 移动端 WAP 或当面付唤起 | 直连支付宝开放平台，手续费更低 |
| **微信官方** | `wxpay` | Native 扫码、H5、公众号 / JSAPI 支付 | 直连微信支付 APIv3，按终端环境自动分流 |
| **Stripe** | `stripe` | 银行卡、支付宝、微信支付、Link 等 | 国际支付平台，支持多币种 |
| **Airwallex（空中云汇）** | `airwallex` | Airwallex 收银台 | 国际收单与多币种结算 |

> **多服务商并存与纯排序展示**：
> - 后台支持**同时启用多个同类型或跨版本服务商**（例如同时启用多个易支付 V1、易支付 V2 以及官方支付宝/微信实例）。
> - 用户充值页（`/purchase`）将「快捷金额 + 订单摘要」并排对齐于首行，第二行铺满展示支付方式卡片（桌面端每行最多 3 列）。
> - 支付方式卡片严格按照后台服务商列表的**拖拽顺序（`sort_order, id`）**平铺展示，**不跨平台合并、不在卡片上暴露服务商名称**；每张卡片直接绑定对应 `provider_instance_id`，用户点选即精确路由至该实例。

---

## 快速开始

1. 进入管理后台 → **系统设置** → **支付设置** 标签页。
2. 开启 **启用支付**，并在顶部勾选需要开放的服务商类型。
3. 配置基本参数（金额范围、手续费率、充值倍率/赠金阶梯、订阅人民币汇率、订单超时时间等）。
4. 在 **服务商管理** 中添加至少一个服务商实例，启用并勾选支持的支付方式（易支付 V1/V2 可在弹窗中配置自定义方式如 `qqpay`）。
5. 拖拽服务商左侧 `⋮⋮` 手柄调整前台展示优先级，用户即可在前端充值页下单。

---

## 系统设置

### 基本设置

| 设置项 | 说明 | 默认值 |
| --- | --- | --- |
| **启用支付** | 支付系统总开关 | 关闭 |
| **商品名前缀 / 后缀** | 订单商品展示名称的前缀与后缀 | - |
| **最低 / 最高金额** | 全站单笔充值金额范围 | 最低 `1`，最高不限 |
| **每日限额** | 每用户每日累计充值上限（留空不限） | - |
| **余额充值倍率** | 充值支付币种到账户 USD 余额的换算倍率（后台账本始终以 USD 记账） | `1` |
| **订阅 USD→CNY 汇率** | 配置大于 0 时，CNY 支付订阅套餐按该汇率换算实付金额 | `0`（不换算） |
| **充值手续费率** | 全局手续费百分比，同时作用于卡片展示与订单摘要实付计算 | `0%` |
| **订单超时时间** | 未支付订单自动超时分钟数（至少 1 分钟） | `30` |
| **最大待支付订单数** | 同一用户最大并行待支付订单数 | `3` |
| **负载均衡策略** | 未指定实例时的自动路由策略：`round-robin`（轮询）或 `least-amount`（当日已用最少） | 轮询 |

### 支付宝移动端当面付唤起

`支付宝移动端当面付唤起` 默认关闭，仅对路由到 **支付宝官方** 的移动端订单生效。开启后调用 `alipay.trade.precreate` 获取动态二维码，前端优先尝试 Scheme 唤起支付宝 App，未切入后台时自动展示动态二维码备用页并轮询订单状态。

- 需在支付宝开放平台开通 **当面付**；未开通时保持关闭。
- 后台配置项对应 `ALIPAY_MOBILE_PRECREATE_DEEP_LINK`；部署环境变量 `ALIPAY_MOBILE_PRECREATE_DEEP_LINK=true` 可强制开启。

### 取消频率限制与帮助信息

- **取消频率限制**：支持按滚动/固定时间窗口限制用户恶意反复创建并取消订单。
- **帮助信息**：支持上传客服二维码图片及 Markdown 帮助文本（自动清洗防 XSS）。

---

## 服务商配置

在 **服务商管理 → 添加服务商** 中选择对应类型填写凭证。异步回调地址（Notify URL）与同步跳转地址（Return URL）默认根据站点域名自动生成。

### 易支付 V1（`easypay`，MD5）

| 参数 | 说明 | 必填 |
| --- | --- | --- |
| **商户 ID（PID）** | 易支付 V1 商户 ID | 是 |
| **商户密钥（PKey）** | MD5 签名密钥 | 是 |
| **API 地址（apiBase）** | 易支付 V1 接口基础地址 | 是 |
| **退款成功码（refundSuccessCode）** | 上游退款成功返回码（`1` 或 `0`） | 否（默认 `1`） |
| **支付宝 / 微信通道 ID（cidAlipay / cidWxpay）** | 指定上游通道编号 | 否 |
| **自定义支付方式（customMethods）** | 扩展上游方式（如 `qqpay`），支持自定义显示名与列表快捷开关 | 否 |

### 易支付 V2（`easypay_v2`，RSA2 / SHA256WithRSA）

适配新版易支付 V2 协议（接口路径 `/api/pay/create`、`/api/pay/query`、`/api/pay/refund`）：

| 参数 | 说明 | 必填 |
| --- | --- | --- |
| **商户 ID（PID）** | 易支付 V2 商户 ID | 是 |
| **API 地址（apiBase）** | 易支付 V2 网关基础地址（系统自动拼接 `/api/pay/*`） | 是 |
| **商户私钥（privateKey）** | RSA2 私钥（支持 PKCS#1 / PKCS#8 PEM 或纯 Base64），用于请求加签 | 是 |
| **平台公钥（platformPublicKey）** | 易支付平台公钥（PEM 或纯 Base64），用于响应与异步回调验签 | 是 |
| **通道 ID（channelIdAlipay / channelIdWxpay / channelId）** | 按支付方式或全局指定的通道 ID | 否 |
| **自定义支付方式（customMethods）** | 扩展上游方式（如 `qqpay`），配置后自动出现在服务商卡片与前台支付列表 | 否 |

### 支付宝官方（`alipay`）

| 参数 | 说明 | 必填 |
| --- | --- | --- |
| **AppID** | 支付宝开放平台应用 AppID | 是 |
| **应用私钥（privateKey）** | RSA2 应用私钥 | 是 |
| **支付宝公钥（publicKey）** | 支付宝公钥 | 是 |

### 微信官方（`wxpay`，APIv3）

| 参数 | 说明 | 必填 |
| --- | --- | --- |
| **AppID / 商户号（mchId）** | 微信应用 AppID 与商户号 | 是 |
| **商户 API 私钥（privateKey）** | PEM 格式私钥 | 是 |
| **APIv3 密钥（apiV3Key）** | 32 位 APIv3 密钥 | 是 |
| **微信支付公钥 / 公钥 ID（publicKey / publicKeyId）** | 微信支付平台公钥与 ID | 是 |
| **商户证书序列号（certSerial）** | 商户 API 证书序列号 | 是 |

### Stripe（`stripe`）与 Airwallex（`airwallex`）

- **Stripe**：填写 `Secret Key`（`sk_...`）、`Publishable Key`（`pk_...`）、`Webhook Secret`（`whsec_...`）及结算币种（默认 `CNY`）。
- **Airwallex**：填写 `Client ID`、`API Key`、`Webhook Secret`、`API Base`（默认 `https://api.airwallex.com/api/v1`）、国家代码、结算币种与可选子账户 ID（`accountId`）。

---

## 服务商实例管理与退役机制

- **列表排序与展示**：管理列表按 `sort_order, id` 排序，隐藏内部自增主键编号，通过左侧居中的 `⋮⋮` 手柄拖拽调整顺序；新建实例自动排在现有最大排序值之后。
- **独立限额与控制**：每个实例支持按支付方式独立配置单笔最小/最大金额、每日累计限额（UTC 自然日），并独立控制启用、退款与允许用户自助申请退款。
- **删除与退役保护（迁移 `260_payment_provider_retirement.sql`）**：
  - **无关联订单**：物理删除该实例记录（主键不可手工重置或回收）。
  - **存在进行中订单（`PENDING` / `PAID` / `RECHARGING` 等）**：阻止删除，避免中断在途支付与回调。
  - **仅关联历史订单（含显式绑定或订单快照绑定）**：写入 `retired_at` 退役标记并禁止再启用，列表自动隐藏该实例，同时完整保留历史订单的退款通道绑定，确保历史订单退款不受影响。
  - 手动关闭实例开关或取消顶部服务商类型勾选时，卡片仍保留可见（非退役），方便排查与重新启用；关闭渠道类型时也保留删除入口。

---

## Webhook 配置

| 服务商 | 异步回调路径 |
| --- | --- |
| **易支付 V1** | `https://your-domain.com/api/v1/payment/webhook/easypay` |
| **易支付 V2** | `https://your-domain.com/api/v1/payment/webhook/easypay_v2` |
| **支付宝官方** | `https://your-domain.com/api/v1/payment/webhook/alipay` |
| **微信官方** | `https://your-domain.com/api/v1/payment/webhook/wxpay` |
| **Stripe** | `https://your-domain.com/api/v1/payment/webhook/stripe` |
| **Airwallex** | `https://your-domain.com/api/v1/payment/webhook/airwallex` |

- 回调端点必须使用 **HTTPS**；服务端强制限制请求体不超过 `1 MiB`（超限返回 `413`）并执行严格签名/公钥验签。
- 遇到非“渠道不存在”的瞬时数据库或上下文故障时，Webhook 返回 `503` 促使上游重试，防止漏单。
- **Stripe Webhook**：在 Stripe Dashboard 订阅 `payment_intent.succeeded` 与 `payment_intent.payment_failed`，并将 `whsec_...` 填入实例配置。

---

## 支付流程与限额校验

```text
用户选择充值金额或订阅套餐 + 选择支付方式卡片（绑定 provider_instance_id）
       │
       ▼
  事务内创建订单 (PENDING)
  ├─ 行锁锁定目标服务商实例，校验实付金额（含折扣与手续费）单笔上下限
  ├─ 按「实例 + 支付方式 + UTC 自然日」复核日额度，超限直接拒绝
  ├─ 校验单用户待支付上限与取消频控
  └─ 调用上游渠道获取二维码 / 跳转链接 / Payment Element（微信授权前后保持同一实例）
       │
       ▼
  用户完成支付 ──▶ Webhook 验签或 60s 兜底查单确认 PAID ──▶ 自动入账/开通订阅 ──▶ COMPLETED
```

### 订单状态说明

| 状态 | 说明 |
| --- | --- |
| `PENDING` | 待支付 |
| `PAID` | 已支付，等待入账或开通订阅 |
| `COMPLETED` | 已完成，余额已到账或订阅已生效 |
| `EXPIRED` | 已过期（后台每 60 秒兜底查单确认未支付后关闭） |
| `CANCELLED` | 用户主动取消 |
| `FAILED` | 入账失败，管理员可在后台重试 |
| `REFUND_REQUESTED` / `REFUNDING` / `REFUNDED` | 退款申请中 / 处理中 / 已退款 |

---

## 升级与密钥安全提示

- **配置加密密钥**：新保存的非空服务商凭证使用 `TOTP_ENCRYPTION_KEY` 加密落库；宝塔单容器部署默认持久化在 `/data/app/.secrets`，标准 Compose 请在 `.env` 中固定该值并妥善备份，切勿写入仓库或日志。
- **迁移 260 升级与回退**：升级后端时自动执行 `backend/migrations/260_payment_provider_retirement.sql`。如需回退旧版代码，请保留数据库原列与历史订单绑定，不要批量删除 `payment_provider_instances` 或重置自增序列。
- **生产验证**：改动支付限额或并发代码后，须按 [开发指南](../DEV_GUIDE.md) 与 [推送 SOP](./PUSH_AND_RELEASE_SOP.md) 使用隔离 PostgreSQL 跑通并发限额测试，并在上线前用真实小额订单核验回调与退款链路。
