# VSVE (`sub2apipro`) 推送与发布标准操作流程（SOP）

> **适用范围**：本仓库所有分支提交、跨设备代码同步、热更新镜像刷新以及正式版本发布（无论人工操作还是 AI 协助执行，均**必须严格遵守**本流程，不得跳过阶段）。
>
> **关联文档**：开发架构与代码红线见 [DEV_GUIDE.md](../DEV_GUIDE.md)；CI/CD 定义见 [backend-ci.yml](../.github/workflows/backend-ci.yml)、[security-scan.yml](../.github/workflows/security-scan.yml)、[release.yml](../.github/workflows/release.yml)。

---

## 一、六条不可突破的铁律

1. **先确认、后推送**：任何时候都**禁止未经明确确认擅自执行 `git push` 或推送 Tag**。必须先在本地通过全套清理与门禁，输出「Stage 4 推送确认卡」并获得维护者明确放行后再执行推送。
2. **主分支禁止强推**：`main` 分支永久禁止 `git push --force` / `--force-with-lease`。跨设备切换开发时，推送前必须先 `git fetch origin` 检查远端新提交，严禁直接覆盖其他设备的工作成果。
3. **推前必清冗余、必整文档（防误导红线）**：每次推送前必须完成**冗余代码残留清理**与**项目文档整理校准**，严禁把废弃逻辑、死代码、无效兼容分支、过期注释或与现状矛盾的旧文档带入仓库，防止误导后续开发或新接手的 AI。
4. **版本与镜像显式分流**：推送前必须明确属于 **模式 A（仅代码）**、**模式 B（同版本刷新镜像）** 还是 **模式 C（升级新版本发版）**，绝不默许混用。
5. **已上线迁移与凭证红线**：
   - 严禁修改任何已推送/已上线的历史数据库迁移文件（`backend/migrations/*.sql`），否则生产库启动时会因 SHA256 checksum 不匹配直接拒绝启动；表结构变更只能新增下一编号迁移文件。
   - 严禁提交 `.env`、`backend/config.yaml`、真实商户密钥/PID、`JWT_SECRET`、`TOTP_ENCRYPTION_KEY`、临时编译产物（`backend/bin/`、`backend/server`）、运行期数据（`backend/data/`）及本地运维笔记（`/docs-local/`）。
6. **非绿灯不算完成**：推送完成的标准不是本地 `git push` 返回退出码 0，而是本次触发的所有 GitHub Actions 全部绿灯（模式 B / C 需同时确认 GHCR 镜像与 Release 产物就绪）。

---

## 二、推送架构全景图

```text
[Stage 0] 多设备同步与分支检查
          └── git fetch 核对远端提交，防止跨设备覆盖与分叉
    ↓
[Stage 1] 冗余代码残留清理 & 项目文档整理（强制前置阶段）
          ├── 清理：废弃文件/组件/接口/死代码/废弃 i18n 键/调试打印/过时注释
          └── 整理：校准 DEV_GUIDE、docs/ 与 deploy/ 文档，清除错误旧信息，确保与代码 100% 一致
    ↓
[Stage 2] 安全红线与版本号核对
          └── 无密钥/无临时构建产物/历史迁移零篡改/VERSION 与 package.json 按模式严格对齐
    ↓
[Stage 3] 本地全量门禁（与 GitHub CI 100% 对齐）
          └── 前端(i18n/typecheck/lint/vitest/build) + 后端(gofmt/mod/vet/unit/embed build) + 部署脚本测试
    ↓
[Stage 4] 人工确认推送方案（强制审批暂停点）
          └── 出示推送确认卡（含模式 A/B/C、冗余清理与文档整理结论、门禁结果、Commit/Tag 文案）
    ↓
[Stage 5] 执行提交与推送
          ├── 模式 A：仅推送代码 (main)                ──▶ 触发 CI + Security Scan（不改版/不发镜像）
          ├── 模式 B：同版本热更新 (main + 重打当前 Tag) ──▶ 触发 Release 覆盖刷新同版本镜像与 Release
          └── 模式 C：正式发版 (升版本 + main + 新 Tag)  ──▶ 触发 Release 发布新版本多架构镜像 + 压缩包
    ↓
[Stage 6] 远端流水线盯盘与验收闭环
          └── 跟踪全部 Actions 绿灯 + 回报镜像摘要/Release 状态 + 宝塔升级与备份提醒
```

---

## 三、三种推送模式对照表

| 维度 | 模式 A：仅推送代码（日常同步） | 模式 B：同版本热更新（不升版本号，但要更新线上镜像） | 模式 C：正式发版（升级版本号，如 `2.1.6` → `2.1.7`） |
| --- | --- | --- | --- |
| **适用场景** | 跨设备同步代码、阶段性修复、文档更新、暂不发镜像 | 刚发版后的小修补，要求**不改版本号**但需让宝塔拉取最新镜像 | 正常迭代发布、包含新功能 / 新迁移 / 重要安全修复 |
| **版本号文件** | 保持不变 | 保持不变（`VERSION` 与 `package.json` 一致） | 同步升级 `backend/cmd/server/VERSION` 与 `frontend/package.json` |
| **Git 推送动作** | `git push origin main` | 先 `git push origin main`，再经明确授权重打附注标签 `git tag -fa vX.Y.Z -m "..."` 并 `git push origin vX.Y.Z --force` | 先 `git push origin main`，再打全新附注标签 `git tag -a vX.Y.Z -m "..."` 并 `git push origin vX.Y.Z` |
| **触发的 Actions** | `CI` + `Security Scan` | `CI` + `Security Scan` + `Release`（自动启用 `REPLACE_TAG_RELEASE=true` 覆盖同 Tag Release 与 `latest` 镜像） | `CI` + `Security Scan` + `Release`（新建 Release、生成多架构 `vX.Y.Z` + `latest` 镜像及全套部署/源码压缩包） |
| **文档要求** | 校准受影响的架构/模块说明，确保无过期误导 | 补齐反馈记录并清理旧说明，附注标签写明热更新内容 | 补齐 `docs/` 变更与验收记录并在 `docs/README.md` 建索引，附注标签写清结构化发版说明 |

---

## 四、分阶段执行清单

### Stage 0：多设备同步与分支检查

```bash
git fetch origin --prune
git status -sb
git log --oneline main..origin/main
```

- 确认当前位于目标推送分支（通常为 `main`）。
- 若 `main..origin/main` 非空（说明另一台设备已推过新提交），**必须先同步整合远端提交并重新执行 Stage 1 ～ Stage 3**，严禁跳过复测直接推送。

---

### Stage 1：冗余代码残留清理 & 项目文档整理（强制前置阶段）

> 本阶段必须在运行本地门禁（Stage 3）**之前**完成，以确保清理行为本身也接受编译与测试验证。

#### 1.1 冗余代码残留清理
- **废弃文件与死代码**：排查本次改动及关联目录，删除不再被引用的旧组件、旧页面、旧路由、旧 API 封装、旧 Store/Composable、未使用的导出函数/类型/常量。
- **调试与兼容残留**：清除临时 `console.log` / `fmt.Println`、注释掉的大段历史代码、已失效的旧兼容分支、死 CSS 样式类及无用静态图标/图片。
- **废弃文案与误导注释**：清理因 UI/功能调整已废弃的中英文 i18n 键；修正或删除与最新代码逻辑冲突的过时注释和失效 `TODO`。

#### 1.2 项目文档整理与防误导校准
- **界面影响**：核对本次变更是否影响布局、内容、交互或组件使用方。涉及 UI 时，按 [UI 开发与多设备验收规范](./UI_DEVELOPMENT.md) 检查设计参照和受影响路由。新增公共组件或改变设计规则时，同步更新该规范。
- **核心架构文档**：核对 [DEV_GUIDE.md](../DEV_GUIDE.md) 中的目录索引、接口路径、UI 规范、迁移清单和防踩坑红线，确保与当前真实代码 100% 一致。
- **专项与部署文档**：涉及支付、计费、备份、环境变量、宝塔或 Docker 部署变化时，同步校准 `docs/` 和 `deploy/` 下对应手册，并在 [docs/README.md](./README.md) 保持最新索引。
- **白名单入库核对**：本仓库 `.gitignore` 默认忽略 `docs/*` 并采用白名单放行；若在 `docs/` 下新增正式文档，**必须在 `.gitignore` 中补充 `!docs/<文件名>.md` 并在 `git status` 中确认已被跟踪**，避免遗漏入库。
- **清除失效信息**：删除或明确标注过时方案、错误默认值、已废弃命令和矛盾段落，确保任何后续开发者或 AI 阅读文档时不会走弯路。

---

### Stage 2：安全红线与版本号核对

1. **干净度与敏感信息检查**：
   ```bash
   git status --short
   git diff --stat
   ```
   - 确认无 `backend/bin/`、`backend/server`、`backend/data/`、`.env`、`backend/config.yaml` 等禁止入库内容。
   - 确认改动中未硬编码任何真实商户 PID、私钥、Token、测试域名或内网凭证。
2. **迁移不可变性检查**：
   - 检查 `git diff --name-only origin/main -- backend/migrations/`，确认仅出现新增文件（`A`），绝无修改历史已上线迁移文件（`M` / `D`）。
3. **版本号一致性检查**：
   - 核对 `backend/cmd/server/VERSION` 与 `frontend/package.json` 的 `version` 字段：
     - 模式 A / B：两者均保持原版本号未变动；
     - 模式 C：两者同步更新为目标版本号，且与即将推送的 `vX.Y.Z` 完全一致（`release.yml` 的 `prepare` 阶段会强制校验 `VERSION == Tag`，不匹配将直接失败）。

---

### Stage 3：本地全量门禁（与 GitHub CI 100% 对齐）

按本次变更范围执行对应门禁（纯文档改动仅需核对链接与 `git diff`；前后端均有改动须全部跑通）：

#### 3.1 前端门禁（对齐 `CI/frontend` 与 `Security Scan/frontend-security`）
```bash
pnpm --dir frontend run check:i18n
pnpm --dir frontend run typecheck
pnpm --dir frontend run lint:check
make test-frontend-critical
pnpm --dir frontend run build
```
- 修改新模块或未收录进 `FRONTEND_CRITICAL_VITEST` 的页面/组件时，额外运行对应单测（`pnpm --dir frontend exec vitest run <spec>`）。
- 修改 `frontend/package.json` 或 `frontend/pnpm-lock.yaml` 时，补跑安全审计：`pnpm --dir frontend audit --prod --audit-level=high`。

##### 3.1.1 UI 多设备验收（有界面影响时执行）

- 按 [设备矩阵与交付模板](./UI_DEVELOPMENT.md) 完成页面比对、主要交互、异常恢复、浅深主题和中英文回归。公共组件还要回归现有调用方。直接推送与 PR 遵循同一要求。
- 涉及模型品牌时按 [品牌维护](../frontend/src/components/icons/BRAND_SOURCES.md#品牌维护) 核对前后端内置 ID 和公开字段，在测试实例验证读取、保存、恢复，并回归模型广场和账号模型选择器。
- 把自动化、浏览器模拟、真机结果分开记录。CI 通过不代表设备实测通过。已知阻断问题先修复并复测。无法覆盖的场景标为待验，随 Stage 4 确认卡列明风险与补测安排，不得填成全端通过。

#### 3.2 后端门禁（对齐 `CI/test`、`CI/golangci-lint` 与 `Release` 嵌入构建）
```bash
cd backend
test -z "$(gofmt -l internal)"
go mod verify
go vet -tags=unit ./...
go test -count=1 -tags=unit ./...
go build -tags=embed -mod=readonly -o /tmp/sub2apipro-preflight ./cmd/server && rm -f /tmp/sub2apipro-preflight
```
- 涉及支付限额、服务商退役或迁移变更时，须指向隔离 PostgreSQL 测试库设置 `SCOPED_ADMIN_TEST_DSN` 运行并发测试，并确认输出为 `PASS`（非 `SKIP`）：
  ```bash
  go test -count=3 -tags=unit ./internal/service -run 'TestProviderLimitConcurrentPostgres|TestProviderRetirementKeepsHistoricalRefundBinding|TestEasyPayV2AndCoexistenceWithV1' -v
  ```

#### 3.3 部署与发布脚本门禁（改动 `deploy/` 或 `.github/release-tools/` 时必跑）
```bash
/bin/sh deploy/tests/docker-compose-security-test.sh
/bin/sh deploy/tests/docker-compose-gateway-env-test.sh
/bin/sh deploy/tests/docker-compose-simple-mode-env-test.sh
/bin/sh deploy/tests/docker-runtime-resources-test.sh
/bin/sh deploy/test-caddyfile-cache.sh
python3 -m unittest discover -s .github/release-tools -p 'test_release_matrix.py'
```

---

<a id="model-pricing-gate"></a>

#### 3.4 模型定价上线必检与每 7 天全量更新（强制）

**两个独立触发条件**。每次上线前执行，包括同版本刷镜像、直接部署、价格或路由热更新及回滚重新接流。另由值班运维每周一 09:00（Asia/Shanghai）发起全量更新，上次全量验收成功后最迟 168 小时内完成下一轮，按两者中较早的期限安排并提前留足验证时间。无历史记录立即首检。无发布也执行。专项抽查、失败重试和普通上线检查不能刷新全量验收时间。仅推代码且无生产变更时记录“未上线”，后续上线仍须执行。

**责任**：运维采集，计费开发核对解析和回归，运营与财务复核采购成本、折后售价与生效日，发布负责人签收。未接入自动任务前由值班人员按本节执行。供应商涨价、促销到期、模型新增/下线及映射调整立即专项更新，不等待周检。

1. [ ] 固定候选提交、镜像摘要、站点时区、环境和配置版本。取各平台供应商可用型号、账号同步结果、渠道映射、公开/隐藏路由、备用池及近 7 日实际调用的并集，包含零流量可售型号。取不到的来源明确标为未知。
2. [ ] 保存上次通过、当前生产、待发布三份快照。记录官方价格页和合同依据、生效时间、远程目录及摘要、实例实际加载时间、随附目录、内置价、覆盖文件、分组、渠道和用户倍率。核对模型全名、地区、档位、计费单位、输入输出、缓存、推理、阶梯、时段、按次和媒体费用。账本使用 USD。
3. [ ] 逐项分类新增、缺失、涨价、降价、到期、下线、覆盖冲突与无法解析。按证据补型号和价卡，更新已核实的上涨项和过期覆盖；不得用远程文件整表覆盖本地特有型号。核对实际计费名与最终命中价，防止多收峰值倍率或漏收附加费。保留原价卡与在途计费时间。未核价新型号保持关闭。
4. [ ] 用待部署产物及目标配置在隔离环境逐条核算可售组合，按已审核的独立样本复算应收、实扣和采购成本；覆盖最低折扣、区间两侧、订阅与免费授权。以受控上游计数器证明未知型号、无有效价和成本未核准的付费路由出站次数为 0。校验重启、重新同步、多实例切换后价格一致。
5. [ ] 放行条件：可售组合覆盖率 100%，未解释缺价、异常零费、未处置涨价、未经批准倒挂、实扣差异均为 0。无法证明时阻断上线。可先撤下问题组合，核验所有入口均不可达，重新检查剩余范围并附隔离证据。未完成全量采集不得记为周检成功。
6. [ ] 发布后逐实例验证价卡版本及首批交易，次日与供应商账单复核。异常先停售相关组合，保留交易与快照；仅恢复仍在有效期且成本已核准的旧版本。周检逾期立即升级值班负责人，冻结新增放行和上线，隔离缺乏有效证据的路由。允许紧急止损下线。

计费部署在放行前使用待发布二进制、目标配置挂载和同一组环境变量执行 `/app/sub2apipro --check-usage-overflow`。命令仅读取并校验启动配置，不初始化数据库或启动服务。默认 `sync` 通过，`drop`、`sample` 或配置加载失败返回非零退出码，停止本次放行。该检查仅验证用量队列溢出策略，仍需核对实际落账。上线后观察 `dropped_queue_full`、`sync_fallback_tasks` 和数据库延迟。

**每轮留档**：在发布单或周检工单填写下表，附脱敏逐项差异、核价凭据、测试输出及回退版本。无差异也须提供本轮重新获取的来源及比对结果。远端哈希轮询不替代每周更新。

| 检查类型与时间 | 负责人 / 复核人 | 提交 / 镜像 / 配置 / 价卡摘要 | 可售 / 已验 / 隔离 | 新增 / 缺价 / 涨价 / 已更新 | 未决项和证据链接 | 放行结论 / 下次截止 |
|---|---|---|---|---|---|---|
| 上线前或每 7 天全量 | 待填 | 待填 | 待填 | 待填 | 待填 | 未验收 |

### Stage 4：人工确认推送方案（强制审批暂停点）

在执行 `git commit` / `git push` 之前，必须向维护者输出如下格式的确认卡，**收到明确放行指令后才能进入 Stage 5**：

```markdown
### 推送前确认卡
- **模型定价**：上线必检结论、周检有效期、差异与更新证据、未核准路由隔离结果（仅推代码可注明未上线）
- **推送模式**：模式 A（仅代码） / 模式 B（同版本刷镜像） / 模式 C（新版本 vX.Y.Z）
- **目标分支 & 版本号**：`main`｜当前 VERSION：`X.Y.Z`（不变 / 升级至 `X.Y.Z`）
- **核心改动摘要**：改动 X 个文件（是否含新增数据库迁移：`无` / `26x_*.sql`）
  1. ...
- **冗余清理 & 文档整理结论**：
  - 冗余代码清理：已清理 XXX（或已核查本次关联目录，无死代码/废弃残留）
  - 项目文档整理：已校准更新 XXX（或已核对 `DEV_GUIDE.md` / `docs/`，与最新代码一致）
- **本地门禁结果**：前端（i18n / typecheck / lint / vitest / build）✅｜后端（gofmt / vet / unit / embed build）✅
- **UI 多设备验收**：不适用及原因，或填写受影响页面、参照组件、PC / Mac / Android / iPhone / iPad（横竖屏及分屏）结果、实测与模拟范围、证据、待验项及影响
- **拟用 Commit Message**：`fix(...): ...`
- **拟用 Tag 附注说明**（仅模式 B / C）：
  > ...
```

---

### Stage 5：执行提交与推送

1. **Commit 规范**：
   - 使用明确语义前缀：`feat:` / `fix:` / `docs:` / `refactor:` / `chore:` / `perf:` / `test:`。
   - 严禁使用 `git add -A` 盲目暂存未经核对的未跟踪文件；按需精准暂存并通过 `git diff --cached --stat` 二次确认。
2. **按已批准模式执行推送**：
   - **模式 A（仅推代码）**：
     ```bash
     git push origin main
     ```
   - **模式 B（同版本热更新，需明确授权）**：
     ```bash
     git push origin main
     git tag -fa vX.Y.Z -m "vX.Y.Z 热更新说明..."
     git push origin vX.Y.Z --force
     ```
   - **模式 C（正式新版本发布）**：
     ```bash
     git push origin main
     git tag -a vX.Y.Z -m "vX.Y.Z 发版说明..."
     git push origin vX.Y.Z
     ```
   - **强制要求**：模式 B / C 必须使用 `-a` **附注标签** 填写完整更新说明（`release.yml` 会直接提取附注正文生成 Release Notes），且**必须先推 `main` 再推 Tag**。

---

### Stage 6：远端流水线盯盘与验收闭环

1. **核对所有远端流水线全部绿灯**：
   - 所有模式：`CI`（`shell` / `test` / `frontend` / `golangci-lint` / `release-helpers`）+ `Security Scan`（`backend-security` / `frontend-security`）。
   - 模式 B / C：额外盯盘 `Release`（`prepare` → `build-frontend` → `build-binaries` → `release`）全部完成绿灯。
2. **闭环回报**：
   - 向维护者回报最终状态：Commit 短哈希、版本号、所有 Actions 绿灯结果；模式 B / C 同时回报 GHCR 镜像（`ghcr.io/vliso/sub2apipro:latest` / `:X.Y.Z`）与 GitHub Release 产物已就绪。
   - 若本次包含新增数据库迁移，明确提醒：**宝塔面板更新镜像前先确认数据库备份与 `/data/app/.secrets` 密钥持久化完好**。
3. **红灯处理**：
   - 若任一 Job 失败，严禁宣告发布完成；必须立即拉取失败日志定位根因，本地修复后重新执行 **Stage 1 ～ Stage 6**。
