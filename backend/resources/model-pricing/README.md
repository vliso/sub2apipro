# 本地价格 fallback 数据

本目录的 JSON 是启动和远端价格同步失败时使用的本地 fallback。它不会自动代表各模型供应商的合同价格，也可能落后于上游目录。生产发布前要检查远端目录、fallback、override 三层合并后的有效价格，并按实际渠道核对账单和令牌分类。

运行时远端 URL 由 pricing.remote_url 和 pricing.hash_url 配置。默认源及格式见 [deploy/config.example.yaml](../../../deploy/config.example.yaml)。

启动优先读取 pricing.data_dir 下的 model_pricing.json。有有效缓存且配置了哈希 URL 时，后台检查远端变化。缓存缺失或解析失败时尝试下载，下载失败才尝试本目录的备用文件。正常合并时，备用文件只补缺失的模型，同名条目以主目录为准，override_file 再按字段覆盖。单独更新备用文件无法替换已缓存的同名旧价格。

默认每 10 分钟检查远端哈希及本地叠加文件。有哈希 URL 时，24 小时参数不会强制定期下载。更新失败请检查最后加载的价格和同步日志。运行中遇到损坏的叠加层文件会保留旧快照，冷启动遇到损坏的可选层可能跳过该层，启用计费前应确认覆盖价已生效。

手动更新 fallback 前，应保存当前文件、获取可信来源的目录、运行价格解析与账单回归测试，再审查差异。更新失败时保留当前已验证文件。放行与回退要求见 [定价验收流程](../../../docs/PUSH_AND_RELEASE_SOP.md#model-pricing-gate)。

## v0.2.34 备用价核对

以[上游固定提交 ad72cfed](https://github.com/Wei-Shaw/model-price-repo/commit/ad72cfed2ae04526d8981e9fccb6264c3a92b53c)为参照，原文 SHA-256 为 `843a053c0fa7207863923dd06cfbad224d3133a05307a1e191eca98bfc244c83`。在两份文件的 206 个同名型号中，仅同步原有顶层数字价格字段的差异。更新了 12 个 Gemini、9 个 OpenAI 型号共 45 个字段，保留 25 个本地独有型号。未引入上游独有型号或新增计费维度。预览版、下线型号和动态别名的参考价不代表渠道当前可售。

以下差异保留原值，复核时应验证计算关系。只要计费规则或任一基价变更，就应重新核价。

- [DeepSeek](https://api-docs.deepseek.com/quick_start/pricing/) 的 `deepseek-flash`、`deepseek-v4-flash`、`deepseek-v4-flash-vision-exp` 和 `deepseek-v4-pro` 在此快照列出峰价。备用表存储低谷价，输入、输出、缓存读取均为峰价的一半。默认计费在北京时间周一至周五 09:00–12:00、14:00–18:00 乘一次高峰倍率。周末和中国法定节假日按低谷价。渠道、分组自定义价及文件中显式覆盖的字段沿用原规则。
- `o4-mini` 的 Flex 缓存读取按常规价格的一半计费，保留每百万 token 0.1375 美元的精度。上游快照将其舍入到 0.138 美元。

节假日采用[《全国年节及纪念日放假办法》第二条](https://app.www.gov.cn/govdata/gov/202411/12/521605/article.html)定义的全国性假日，周末补班仍按低谷价，工作日调休与法定假日分开处理。已核对 [2026 年](https://www.jinan.gov.cn/col/col118356/art/2026/art_5c0f206d9dc945faa30f68f8e811be7e.html)和 [2027 年](https://www.forestry.gov.cn/lyj/1/szxx/20261105/695102.html)。每年跨年前须更新 [deepseekStatutoryHoliday](../../internal/service/billing_service.go) 中春节、清明、端午和中秋日期，并复测。在未列出的年份，只识别固定公历假日和周末。

在 `backend` 目录执行以下离线回归，核对真实备用文件的默认费率、峰谷时段、长上下文边界和按张、按时长计费。

```sh
go test -tags=unit ./internal/service -run 'TestFallbackCatalog|TestDeepseekPeakMultiplierAt|TestDeepseekPricingFileMatchesOfficialRates' -count=3
```
