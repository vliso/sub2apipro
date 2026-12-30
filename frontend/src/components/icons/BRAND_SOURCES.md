# VSVE 模型品牌素材记录

2026-12-30 核对。渲染入口为 [BrandSvg](BrandSvg.ts)，图形数据为 [本地注册表](brandIcons.ts)。使用方法与验收见 [UI 开发规范](../../../../docs/UI_DEVELOPMENT.md)。涉及商标时按各自的品牌条款复核用途。

## 核对范围

- 对原 42 个条目做路径比对，抽取产品和厂商网站公开的页签图标作视觉对照。页签图标可能带底板、应用头像或简化字标，不能据此认定已获得官方授权或已与官方素材逐路径一致。
- 表内版本号对应 [LobeHub Icons](https://www.npmjs.com/package/@lobehub/icons)，保留 [MIT 许可](LOBEHUB-LICENSE.txt)。4.0.2 为仓库原有提取版本，6.21.0 为本次本地提取。仅保留 SVG 图形节点，绘制引用按实例隔离。生产环境不请求第三方资源。表内站点列为复核入口。
- OpenAI 对照 [官方品牌指南](https://openai.com/brand/)。Google 产品见 [产品说明](https://about.google/brand-resource-center/products-and-services/)。不自行涂色、描边、拉伸或裁切，标志归各自所有者。
- 本轮复核原有 16 个疑点，5 项采用来源站点的原件（文心、Yi、Midjourney、Jina、OpenCode Go），11 项保留原素材并注明证据边界。另查 4 个产品，Wan 沿用已交叉确认的站点图形，Seedance、Seedream、Imagen 保留产品 ID 和可见名称，使用中性视频或图片图标。不得把通用图形计为已取得的产品 Logo。
- “保留”只说明本次选择，不代表厂商确认当前版本。站点页签、应用头像、厂商标和模型标分别核对。后续替换时优先使用品牌指南或官方产品仓库明确标注的独立图形，记录原始链接，复测深浅背景、重复渲染和模型名称匹配。

## 品牌维护

1. 打开后台 [渠道管理 → 品牌管理](../../views/admin/ModelBrandsView.vue)（`/admin/channels/brands`，简易模式隐藏此菜单）。在“模型品牌”中编辑已有品牌或新增自定义品牌。仅为本站调整时无需改代码。
2. “未识别模型”只检查 [渠道定价](../../api/admin/modelBrands.ts) 中的具体模型 ID（`model_pricing[].models[]`），去空、去重并跳过带 `*` 或 `?` 的模式。列表为空只说明这些 ID 已匹配。加载失败时先重试。Seedance、Seedream、Imagen 已识别，内置图形分别为中性视频、图片、图片标识。
3. 选择“关联品牌”将 ID 加为精确别名。规则每行一条，忽略大小写，按字面匹配。[匹配顺序](../../utils/modelBrand.ts) 为完整 ID 精确命中 → 最后一个斜杠后的短名精确命中 → 完整 ID 或短名的最长前缀 → 内置产品与厂商规则 → 未知。用“试匹配”检查目标 ID 和一个不应命中的近似 ID，再保存。
4. 保存后当前页立即更新，同源其他标签页收到变更通知后重新读取。其他设备刷新页面后核对浅深主题、模型广场和账号模型选择器。公开配置加载失败时沿用已有配置或内置图形。

### 公开范围与限制

管理员通过 `GET/PUT /api/v1/admin/settings/model-brands` 读写覆盖项和自定义项。匿名接口 `GET /api/v1/settings/model-brands` 公开下表全部字段，勿写入私有渠道标识或密钥。渠道定价清单不会随该接口返回。

| 字段 | [服务端校验](../../../../backend/internal/service/setting_model_brands.go) |
| --- | --- |
| `id` | [内置 ID](../../utils/brandDirectory.ts) 或符合 `^custom-[a-z0-9_-]{1,57}$` 的唯一自定义 ID |
| `kind`、`name`、`vendor` | 类型为 `vendor` 或 `product`。名称 1–64 字符，产品须填写所属厂商，最多 64 字符 |
| `light_png`、`dark_png` | PNG 数据地址 `data:image/png;base64,...`，单图解码后至多 128 KiB，宽高各 32–512 px。自定义品牌须提供浅色图。缺深色图时沿用浅色图，内置品牌两图留空沿用原图 |
| `aliases`、`prefixes` | 每品牌每类最多 64 条，每条 1–128 字符，禁用空白、控制字符、`*`、`?`。同类规则在全部配置中不得重复 |

### 恢复与并发编辑

- 存储键为 `model_brands`。每次保存全量替换，最多 100 项，请求体和规范化配置各不超过 2 MiB。**最后写入生效**，没有版本锁。多人维护前先刷新并备份管理 GET 返回的 `data`，错开编辑。保存失败先重读确认，再检查重复规则、图形与总大小。
- “恢复内置”移除该条覆盖及附加规则，删除自定义品牌也会移除对应规则。操作后复测受影响的模型 ID。
- 批量回滚前先核对期间其他人的改动，将合并后的备份 `data` 对象作为 PUT 请求体发送。只有确需清空所有覆盖项和自定义项时才提交 `{"items":[]}`。

## 图形清单

| 标识 | 来源 | 复核入口 | 结果或限制 |
| --- | --- | --- | --- |
| `openai` | 6.21.0 | [openai.com](https://openai.com) | 使用黑白图形，保留原始比例。详见下方品牌说明。 |
| `claude` | 4.0.2 | [claude.com](https://claude.com) | 从原 anthropic 条目拆分，保留橙色放射标。 |
| `gemini` | 4.0.2 | [gemini.google.com](https://gemini.google.com) | 从原 google 条目拆分，保留渐变星标。 |
| `deepseek` | 4.0.2 | [www.deepseek.com](https://www.deepseek.com) | 已对照网站图标，采用本地矢量版本。 |
| `grok` | 4.0.2 | [grok.com](https://grok.com) | 从原 xai 条目拆分，保留独立产品标。 |
| `qwen` | 6.21.0 | [qwen.ai](https://qwen.ai) | 使用蓝色产品标，厂商筛选用 Alibaba。 |
| `kimi` | 6.21.0 | [www.kimi.com](https://www.kimi.com) | 更新 K 形和蓝点，厂商筛选用 Moonshot。 |
| `zhipu` | 6.21.0 | [智谱](https://www.zhipuai.cn/zh) · [BigModel](https://www.bigmodel.cn/) | 保留现有 GLM 点阵图。两站页签均可见 Z 形，不能据此确定点阵图为当前厂商标，也不以平台页签覆盖产品。 |
| `minimax` | 4.0.2 | [www.minimax.io](https://www.minimax.io) | 已对照网站图标，采用本地矢量版本。 |
| `meta` | 4.0.2 | [ai.meta.com](https://ai.meta.com) | 已对照网站图标，采用本地矢量版本。 |
| `mistral` | 4.0.2 | [mistral.ai](https://mistral.ai) | 已对照网站图标，采用本地矢量版本。 |
| `doubao` | 4.0.2 | [豆包助手](https://www.doubao.com/) · [豆包大模型](https://www.volcengine.com/product/doubao) | 保留现有图形。助手页签使用人物头像，火山引擎产品页使用平台页签，均未证实现有图形版本。 |
| `hunyuan` | 4.0.2 | [hunyuan.tencent.com](https://hunyuan.tencent.com) | 已对照网站图标，采用本地矢量版本。 |
| `wenxin` | [彩色 SVG](https://ernie.baidu.com/assets/wenxin-mark-color.svg) | [Baidu ERNIE](https://ernie.baidu.com/) | 采用产品页独立图形，保留原始蓝色分面与长宽比。文心助手页签的百度爪印仅代表百度。 |
| `spark` | 4.0.2 | [xinghuo.xfyun.cn](https://xinghuo.xfyun.cn) | 已对照网站图标，采用本地矢量版本。 |
| `cohere` | 4.0.2 | [cohere.com](https://cohere.com) | 已对照网站图标，采用本地矢量版本。 |
| `perplexity` | 4.0.2 | [开发者文档](https://docs.perplexity.ai/) · [页签](https://www.perplexity.ai/favicon.ico) | 保留现有图形。主页访问受限，文档展示 API 平台组合标，黑白页签可对照轮廓，未能确认青色版本。 |
| `yi` | [浅色 SVG](https://raw.githubusercontent.com/01-ai/Yi/main/assets/img/Yi_logo_icon_light.svg) · [深色 SVG](https://raw.githubusercontent.com/01-ai/Yi/main/assets/img/Yi_logo_icon_dark.svg) | [01-ai/Yi](https://github.com/01-ai/Yi) | 按官方模型仓库 README 的明暗对应关系使用原版圆底图，保留绿色圆点。01.AI 公司文字标另属厂商。 |
| `stepfun` | 6.21.0 | [阶跃星辰](https://www.stepfun.com/) · [页签 SVG](https://www.stepfun.com/step_favicon.svg) | 保留圆底阶梯图。站点原始 SVG 含白色圆形路径，在浅底对照图中容易看漏。仅确认构图，未逐路径确认色版。 |
| `baichuan` | 4.0.2 | [www.baichuan-ai.com](https://www.baichuan-ai.com) | 已对照网站图标，采用本地矢量版本。 |
| `midjourney` | [帮助中心 SVG](https://docs.midjourney.com/hc/theming_assets/01K1K3SHJHG4BTD9YK9VH9G86N) | [Midjourney 帮助中心](https://docs.midjourney.com/hc/en-us) | 采用帮助中心主页链接的单色帆船原图，保留 96×96 画布。主站访问受限。 |
| `flux` | 4.0.2 | [Black Forest Labs 品牌指南](https://bfl.ai/brand) | 保留现有 FLUX 图形。指南中的 [Symbol](https://bfl.ai/brand/symbol-black.svg) 用于小尺寸厂商展示，未标注为 FLUX 独立图形。 |
| `stability` | 4.0.2 | [Stability AI](https://stability.ai/) | 保留现有 S 与圆点。官网使用完整厂商字标，页签另带圆底，未确认该配色适用于具体模型。 |
| `kling` | 4.0.2 | [可灵](https://klingai.com/) · [站点图标](https://p4-kling.klingai.com/kcdn/cdn-kcdn112452/kling-homepage-aio/logo-180x180.png) | 保留彩色图形。官网使用中文组合标，站点图标为黑底白线，未能证实彩色渐变版本。 |
| `suno` | 4.0.2 | [Suno](https://suno.com/) · [页签 PNG](https://cdn-o.suno.com/favicon-192x192.png) | 保留现有单色图形。首页展示 SUNO 横排文字，页签为彩色圆底文字，缺少现有独立图形的直接依据。 |
| `runway` | 4.0.2 | [runwayml.com](https://runwayml.com) | 已对照网站图标，采用本地矢量版本。 |
| `luma` | 4.0.2 | [lumalabs.ai](https://lumalabs.ai) | 已对照网站图标，采用本地矢量版本。 |
| `ideogram` | 4.0.2 | [ideogram.ai](https://ideogram.ai) | 已对照网站图标，采用本地矢量版本。 |
| `amazon` | 4.0.2 | [AWS](https://aws.amazon.com/) · [架构图标](https://aws.amazon.com/architecture/icons/) | 保留原图并标注限制。服务架构图标、AWS 站点图标与 Amazon 厂商标用途不同，未确认当前图形为 Nova 或 Titan 独立标。 |
| `nvidia` | 4.0.2 | [www.nvidia.com](https://www.nvidia.com) | 已对照网站图标，采用本地矢量版本。 |
| `microsoft` | 4.0.2 | [www.microsoft.com](https://www.microsoft.com) | 已对照网站图标，采用本地矢量版本。 |
| `ollama` | 4.0.2 | [ollama.com](https://ollama.com) | 已对照网站图标，采用本地矢量版本。 |
| `openrouter` | 6.21.0 | [openrouter.ai](https://openrouter.ai) | 平台标，仅展示在平台字段。 |
| `jina` | [站点 PNG](https://jina.ai/icons/favicon-128x128.png) | [Jina AI](https://jina.ai/) · [官网字标](https://jina.ai/Jina%20-%20Light.svg) | 采用 128×128 红点和青绿色 J。与完整字标对应，用于识别 Jina 品牌，各嵌入模型共用。 |
| `cloudflare` | 4.0.2 | [www.cloudflare.com](https://www.cloudflare.com) | 已对照网站图标，采用本地矢量版本。 |
| `ai360` | 4.0.2 | [chat.360.cn](https://chat.360.cn) | 已对照网站图标，采用本地矢量版本。 |
| `dify` | 4.0.2 | [dify.ai](https://dify.ai) | 已对照网站图标，采用本地矢量版本。 |
| `coze` | 4.0.2 | [www.coze.com](https://www.coze.com) | 保留单色轮廓，站点使用有底色版本。 |
| `cline` | 4.0.2 | [cline.bot](https://cline.bot) | 已对照网站图标，采用本地矢量版本。 |
| `antigravity` | 6.21.0 | [antigravity.google](https://antigravity.google) | 已对照网站图标，采用本地矢量版本。 |
| `opencode_go` | [浅色 SVG](https://opencode.ai/brand/files/opencode-logo-light.svg) · [深色 SVG](https://opencode.ai/brand/files/opencode-logo-dark.svg) | [品牌指南](https://opencode.ai/brand) · [Go 订阅页](https://opencode.ai/console/go) | Go 为订阅服务，页面沿用 OpenCode 图形。采用指南提供的小尺寸双版，保留 240×300 比例，仅用于平台。 |
| `command_code` | 6.21.0 | [commandcode.ai](https://commandcode.ai) | 已对照网站图标，采用本地矢量版本。 |
| `google` | 6.21.0 | [www.google.com](https://www.google.com) | 已对照网站图标，采用本地矢量版本。 |
| `anthropic` | 6.21.0 | [www.anthropic.com](https://www.anthropic.com) | 已对照网站图标，采用本地矢量版本。 |
| `xai` | 6.21.0 | [x.ai](https://x.ai/) · [Grok](https://grok.com/) | 保留原 xAI 厂商图形。核对时 x.ai 跳转至 SpaceX Super Intelligence，其站点图标不能确认原厂商标版本。Grok 产品单独处理。 |
| `bytedance` | 6.21.0 | [www.bytedance.com](https://www.bytedance.com) | 已对照网站图标，采用本地矢量版本。 |
| `moonshot` | 6.21.0 | [www.moonshot.ai](https://www.moonshot.ai) | 已对照网站图标，采用本地矢量版本。 |
| `mimo` | 6.21.0 | [mimo.xiaomi.com](https://mimo.xiaomi.com) | 已对照网站图标，采用本地矢量版本。 |
| `hailuo` | 6.21.0 | [hailuoai.video](https://hailuoai.video) | 已对照网站图标，采用本地矢量版本。 |
| `sora` | 6.21.0 | [sora.com](https://sora.com) | 已对照网站图标，采用本地矢量版本。 |
| `gemma` | [Google SVG](https://storage.googleapis.com/gdm-deepmind-com-prod-public/media/original_images/nav__dm__gemma__large.svg) | [ai.google.dev/gemma](https://ai.google.dev/gemma) | 使用 DeepMind 产品导航原始路径与渐变。 |
| `alibaba` | 6.21.0 | [www.alibaba.com](https://www.alibaba.com) | Qwen 和 Wan 共用厂商分组，产品标分开。 |
| `tencent` | 6.21.0 | [腾讯](https://www.tencent.com/) · [混元](https://hunyuan.tencent.com/) | 保留现有厂商候选。腾讯官网本轮返回访问验证页，未取得可比的独立 T 图形。混元产品标单独处理。 |
| `baidu` | 6.21.0 | [www.baidu.com](https://www.baidu.com) | 已对照网站图标，采用本地矢量版本。 |
| `veo` | [Google SVG](https://storage.googleapis.com/gdm-deepmind-com-prod-public/media/original_images/nav__dm__veo__large.svg) | [Veo](https://deepmind.google/models/veo/) | 使用 DeepMind 导航原始路径与渐变。 |
| `wan` | [站点 PNG](https://g.alicdn.com/sail-web/wan-static-resources/0.0.30/images/favicon.ico) | [Wan](https://wan.video/) · [Wan2.2 仓库组合标](https://github.com/Wan-Video/Wan2.2/blob/main/assets/logo.png) | 保留[本地 64×64 原图](wan.png)。官方仓库 1108×443 横版标可交叉确认紫色图形，不裁切组合标。当前最大展示 32 CSS px，超过 2 倍像素密度时清晰度受原图限制。 |
| `seedance` | 本地通用视频图标 | [Seedance 2.0](https://seed.bytedance.com/en/seedance2_0) | 页面头部图像注明 ByteDance Seed，与 Seedream 共用页签。保留产品名称，不借用厂商标。 |
| `seedream` | 本地通用图片图标 | [Seedream 4.5](https://seed.bytedance.com/en/seedream4_5) | 同属 ByteDance Seed，未取得明确标注为 Seedream 的独立图形。 |
| `imagen` | 本地通用图片图标 | [Imagen 4 文档](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/models/imagen/4-0-generate) · [旧入口](https://deepmind.google/models/imagen/) | 文档确认模型名称。核对时旧入口转至 Nano Banana，不能将其图形或 DeepMind 页签用于 Imagen。 |
