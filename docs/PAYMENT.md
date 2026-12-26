# VSVE (`sub2apipro`) Payment System Configuration Guide

VSVE ships with a built-in payment system supporting self-service balance top-ups and subscription plan purchases without deploying a separate payment microservice.

---

## Table of Contents

- [Supported Payment Methods](#supported-payment-methods)
- [Quick Start](#quick-start)
- [System Settings](#system-settings)
- [Provider Configuration](#provider-configuration)
- [Provider Instance Management & Retirement](#provider-instance-management--retirement)
- [Webhook Configuration](#webhook-configuration)
- [Payment Flow & Limit Enforcement](#payment-flow--limit-enforcement)
- [Upgrade & Encryption Key Notes](#upgrade--encryption-key-notes)

---

## Supported Payment Methods

| Provider | Provider Key | Payment Methods | Description |
| --- | --- | --- | --- |
| **EasyPay V1 (MD5)** | `easypay` | Alipay, WeChat Pay, custom methods (e.g., `qqpay`) | Legacy MD5-signed EasyPay aggregation gateways |
| **EasyPay V2 (RSA2)** | `easypay_v2` | Alipay, WeChat Pay, custom methods (e.g., `qqpay`) | Modern EasyPay V2 API (`SHA256WithRSA` signing + platform public key verification) |
| **Alipay (Direct)** | `alipay` | Desktop QR / Website Pay / mobile WAP or Face-to-Face deep link | Direct integration with Alipay Open Platform |
| **WeChat Pay (Direct)** | `wxpay` | Native QR, H5, MP / JSAPI Pay | Direct integration with WeChat Pay APIv3 with environment-aware routing |
| **Stripe** | `stripe` | Card, Alipay, WeChat Pay, Link, etc. | International payments with multi-currency support |
| **Airwallex** | `airwallex` | Airwallex hosted checkout | International acquiring & multi-currency settlement |

> **Multi-Provider Coexistence & Pure Sort-Order Checkout**:
> - Admins can enable **multiple providers concurrently** (including multiple EasyPay V1, EasyPay V2, and direct Alipay/WeChat instances).
> - On the user checkout page (`/purchase`), Quick Amount and Order Summary sit side-by-side with flush bottom alignment, followed by a full-width Payment Methods card (up to 3 columns on desktop).
> - Payment method cards render strictly in admin drag-and-drop order (`sort_order, id`) without merging across platforms and **without displaying provider brand names** on cards. Each card pins directly to its `provider_instance_id`.

---

## Quick Start

1. Open Admin Dashboard → **Settings** → **Payment Settings**.
2. Toggle **Enable Payment** and check the provider types you want enabled.
3. Configure base settings (min/max amount, fee rate, balance multiplier / bonus tiers, subscription USD→CNY rate, order timeout, etc.).
4. Add at least one provider instance in **Provider Management**, enable it, and select supported methods (EasyPay V1/V2 also supports custom methods such as `qqpay`).
5. Drag the centered `⋮⋮` handle to define checkout card priority. Users can now top up or subscribe immediately.

---

## System Settings

### Basic Settings

| Setting | Description | Default |
| --- | --- | --- |
| **Enable Payment** | Master payment toggle | Off |
| **Product Name Prefix / Suffix** | Prefix and suffix shown on checkout order titles | - |
| **Minimum / Maximum Amount** | Global single-order amount bounds | Min `1`, Max unlimited |
| **Daily Limit** | Per-user daily cumulative limit (empty = unlimited) | - |
| **Balance Recharge Multiplier** | Conversion multiplier from payment currency into USD wallet credit (backend ledger is strictly USD) | `1` |
| **Subscription USD→CNY Rate** | When `> 0`, converts USD subscription plan price into CNY payable amount | `0` (no conversion) |
| **Recharge Fee Rate** | Global percentage fee reflected on both method cards and Order Summary | `0%` |
| **Order Timeout** | Pending order expiration in minutes (minimum 1) | `30` |
| **Max Pending Orders** | Maximum concurrent pending orders per user | `3` |
| **Load Balance Strategy** | Fallback strategy when no pinned instance is passed: `round-robin` or `least-amount` | Round Robin |

### Alipay Mobile Face-to-Face Deep Link

Disabled by default; applies only to mobile orders routed to **Alipay (Direct)**. When enabled, the backend calls `alipay.trade.precreate` and the frontend attempts an Alipay App Scheme launch with an automatic QR fallback screen.

- Requires **Face-to-Face Pay** enabled on the Alipay app.
- Backed by `ALIPAY_MOBILE_PRECREATE_DEEP_LINK` (can be forced via environment variable `ALIPAY_MOBILE_PRECREATE_DEEP_LINK=true`).

### Cancel Rate Limiting & Help Information

- **Cancel Rate Limiting**: Sliding or fixed-window limits to prevent order creation/cancellation abuse.
- **Help Information**: Optional customer-support image upload and sanitized Markdown help text.

---

## Provider Configuration

Select the provider type under **Provider Management → Add Provider**. Notify URL and Return URL are automatically derived from your site domain.

### EasyPay V1 (`easypay`, MD5)

| Parameter | Description | Required |
| --- | --- | --- |
| **Merchant ID (PID)** | EasyPay V1 merchant ID | Yes |
| **Merchant Key (PKey)** | MD5 signing key | Yes |
| **API Base URL (`apiBase`)** | EasyPay V1 base URL | Yes |
| **Refund Success Code (`refundSuccessCode`)** | Upstream refund success code (`1` or `0`) | No (default `1`) |
| **Channel IDs (`cidAlipay` / `cidWxpay`)** | Optional upstream channel IDs | No |
| **Custom Methods (`customMethods`)** | Extra payment types (e.g., `qqpay`) with custom display labels | No |

### EasyPay V2 (`easypay_v2`, RSA2 / SHA256WithRSA)

Compatible with EasyPay V2 (`/api/pay/create`, `/api/pay/query`, `/api/pay/refund`):

| Parameter | Description | Required |
| --- | --- | --- |
| **Merchant ID (PID)** | EasyPay V2 merchant ID | Yes |
| **API Base URL (`apiBase`)** | Gateway base URL (`/api/pay/*` appended automatically) | Yes |
| **Merchant Private Key (`privateKey`)** | RSA2 private key (PKCS#1 / PKCS#8 PEM or raw Base64) for request signing | Yes |
| **Platform Public Key (`platformPublicKey`)** | Gateway RSA2 public key (PEM or raw Base64) for response & webhook verification | Yes |
| **Channel IDs (`channelIdAlipay` / `channelIdWxpay` / `channelId`)** | Optional per-method or global channel IDs | No |
| **Custom Methods (`customMethods`)** | Extra payment types (e.g., `qqpay`), automatically toggled in admin cards & checkout | No |

### Alipay Direct (`alipay`) & WeChat Pay Direct (`wxpay`, APIv3)

- **Alipay Direct**: `AppID`, RSA2 `Private Key`, `Alipay Public Key`.
- **WeChat Pay Direct**: `AppID`, `MchID`, PEM `Private Key`, 32-byte `APIv3 Key`, PEM `WeChat Pay Public Key`, `Public Key ID`, `Certificate Serial Number`.

### Stripe (`stripe`) & Airwallex (`airwallex`)

- **Stripe**: `Secret Key` (`sk_...`), `Publishable Key` (`pk_...`), `Webhook Secret` (`whsec_...`), and settlement `currency` (default `CNY`).
- **Airwallex**: `Client ID`, `API Key`, `Webhook Secret`, `API Base` (default `https://api.airwallex.com/api/v1`), `countryCode`, `currency`, and optional `accountId`.

---

## Provider Instance Management & Retirement

- **Drag Ordering**: Instances sort by `sort_order, id` with internal database IDs hidden in the UI. Dragging only updates `sort_order`; new instances append after the current maximum sort value.
- **Independent Limits & Controls**: Per-method single min/max and UTC daily limits, plus per-instance enable, refund, and user-refund switches.
- **Safe Deletion & Retirement (Migration `260_payment_provider_retirement.sql`)**:
  - **No referencing orders**: physically deleted (primary keys are never manually reset or reused).
  - **Active/in-flight orders**: deletion is blocked to protect live checkouts and webhooks.
  - **Historical orders only (explicit or snapshot binding)**: marked retired (`retired_at`), prevented from re-enabling, hidden from the admin list, and preserved internally so historical refunds continue working.
  - Manually disabling an instance or unchecking a provider type keeps the card visible (not retired) and retains the delete action.

---

## Webhook Configuration

| Provider | Webhook Path |
| --- | --- |
| **EasyPay V1** | `https://your-domain.com/api/v1/payment/webhook/easypay` |
| **EasyPay V2** | `https://your-domain.com/api/v1/payment/webhook/easypay_v2` |
| **Alipay (Direct)** | `https://your-domain.com/api/v1/payment/webhook/alipay` |
| **WeChat Pay (Direct)** | `https://your-domain.com/api/v1/payment/webhook/wxpay` |
| **Stripe** | `https://your-domain.com/api/v1/payment/webhook/stripe` |
| **Airwallex** | `https://your-domain.com/api/v1/payment/webhook/airwallex` |

- Endpoints must be served over **HTTPS**; payloads above `1 MiB` are rejected (`413`) and signatures are verified before state mutation.
- Transient DB/context errors (other than provider-not-found) return `503` so upstream gateways retry instead of dropping paid orders.
- **Stripe**: subscribe to `payment_intent.succeeded` and `payment_intent.payment_failed`.

---

## Payment Flow & Limit Enforcement

```text
User enters amount or selects subscription plan + clicks a method card (pinned provider_instance_id)
       │
       ▼
  Create Order in Transaction (PENDING)
  ├─ Row-lock provider instance & validate payable single min/max (after discounts & fees)
  ├─ Verify per-instance + per-payment-type UTC daily limit inside the same transaction
  ├─ Validate user pending-order cap and cancel rate limits
  └─ Request payment payload from provider (WeChat auth resume preserves pinned instance)
       │
       ▼
  User pays ──▶ Verified webhook or 60s reconciler marks PAID ──▶ Credit balance / activate plan ──▶ COMPLETED
```

### Order Status Reference

| Status | Description |
| --- | --- |
| `PENDING` | Awaiting payment |
| `PAID` | Payment confirmed, awaiting credit/activation |
| `COMPLETED` | Balance credited or subscription activated |
| `EXPIRED` | Timed out after upstream status verification (checked every 60s) |
| `CANCELLED` | Cancelled by user |
| `FAILED` | Fulfillment failed (admin retryable) |
| `REFUND_REQUESTED` / `REFUNDING` / `REFUNDED` | Refund lifecycle states |

---

## Upgrade & Encryption Key Notes

- **Encryption Key Persistence**: Newly written non-empty provider credentials are encrypted with `TOTP_ENCRYPTION_KEY`. Baota single-container installs persist auto-generated secrets under `/data/app/.secrets`; standard Compose installs should pin `TOTP_ENCRYPTION_KEY` in `.env` and back it up outside Git.
- **Migration 260 Upgrade / Rollback**: `backend/migrations/260_payment_provider_retirement.sql` runs automatically on startup. If rolling back, keep the column and historical order references intact—never bulk-delete `payment_provider_instances` or reset its sequence.
- **Pre-Release Verification**: Follow [DEV_GUIDE.md](../DEV_GUIDE.md) and [PUSH_AND_RELEASE_SOP.md](./PUSH_AND_RELEASE_SOP.md) to run concurrent PostgreSQL limit tests (`SCOPED_ADMIN_TEST_DSN`) and verify real small-amount checkout & refund flows before production rollout.
