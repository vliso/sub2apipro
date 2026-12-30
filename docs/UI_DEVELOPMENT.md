# VSVE UI 开发与多设备验收规范

**每次改界面，默认同时交付与现有设计一致、可在桌面和触屏上完成任务的页面。** 这项要求对人工开发、AI 辅助开发、分工协作和临时修复都生效，无需需求方逐次说明。

适用范围包括门户、登录与注册、用户控制台、管理后台、嵌入页面和错误页。即使只改文案、翻译、图标、返回字段、权限或加载状态，只要用户可能看到变化，就要检查影响。纯文档、纯服务端内部逻辑等确实无界面影响的改动，写明不适用原因即可。

## 1. 每次开发的五步

| 阶段 | 必做动作 | 完成依据 |
| --- | --- | --- |
| 开工 | 沿 [路由表](../frontend/src/router/index.ts) 找到真实入口、权限、布局、组件调用方。运行页面，选择同区域最接近的成熟页面作参照 | 能指出参考页面、复用组件和一条用户要完成的操作 |
| 设计 | 先确定宽屏、窄屏、触摸、键盘下操作如何完成，列出关键状态与例外。新页面、公共组件、复杂弹层先画简图或写简短布局说明 | 实现前已有设计依据，协作者使用同一套组件、间距和断点策略 |
| 实现 | 复用现有布局和控件，边实现边切换宽度、语言和主题。将长内容、错误、加载和权限状态一起实现 | 主路径和异常恢复均可操作，调整窗口不丢状态 |
| 验收 | 用下方设备矩阵跑真实路由，检查视觉与交互，执行对应回归测试。问题修好后在原失败环境复测 | 留下对照截图、操作结果和测试记录 |
| 交付 | 按文末模板写明实测、模拟、待验和影响。走 PR 或直接推送时将结论带入 [发布 SOP](PUSH_AND_RELEASE_SOP.md) | 下一位开发者能复现验证，清楚哪些场景还没覆盖 |

设计说明写在任务记录或 PR 即可。已有设计能解决问题时直接复用，无需新增审批。多人协作由集成人负责把各组件放回真实页面，检查它们与导航、弹窗、滚动容器及保存栏的组合效果。

### 开工示例：给系统设置增加一个栏目

> 参照 [通用设置](../frontend/src/views/admin/SettingsView.vue)，沿用一级导航、表单和底部保存栏。宽屏编辑区与预览并排，空间不足时改为单栏并折叠预览。一级导航已可横向滚动，手机上的二级导航改用 Select。未修改时保存栏随文档排列，出现草稿后验证末项能滚到按钮上方。切换栏目、旋转和平板分屏均保留草稿。

示例只约束同类场景。门户、认证和后台优先遵循各自相邻页面的模式。

## 2. 如何让新组件融入当前 UI

先读 [开发指南第 4 节](../DEV_GUIDE.md)、[设计令牌](../frontend/src/styles/tokens.css)、[全局样式](../frontend/src/style.css) 和 [Tailwind 配置](../frontend/tailwind.config.js)。以当前分支实际加载的样式为准。复用顺序为已有组件、给已有组件补兼容变体、最后才是新增组件。新增时在变更说明中写明现有组件缺少什么。

| 场景 | 先查看 | 对照重点 |
| --- | --- | --- |
| 门户、认证、控制台 | [PortalLayout](../frontend/src/components/layout/PortalLayout.vue)、[AuthLayout](../frontend/src/components/layout/AuthLayout.vue)、[AuthModalHost](../frontend/src/components/auth/AuthModalHost.vue)、[AppLayout](../frontend/src/components/layout/AppLayout.vue) | 内容最大宽度、页边距、顶栏、侧栏、返回路径和滚动归属 |
| 卡片、指标、表单 | [VsveLayerCard](../frontend/src/components/console/VsveLayerCard.vue)、[VsveMetricStrip](../frontend/src/components/console/VsveMetricStrip.vue)、[通用组件目录](../frontend/src/components/common/) | 沿用所在页的卡片、标题、说明、标签、输入框、Select、Toggle 和按钮尺寸 |
| 列表和操作区 | [DataTable](../frontend/src/components/common/DataTable.vue)、[Pagination](../frontend/src/components/common/Pagination.vue)、[EmptyState](../frontend/src/components/common/EmptyState.vue) | 窄屏保留关键信息、操作和分页，筛选与排序跨布局保持 |
| 弹窗、确认、浮层 | [BaseDialog](../frontend/src/components/common/BaseDialog.vue)、[ConfirmDialog](../frontend/src/components/common/ConfirmDialog.vue)、[DateRangePicker](../frontend/src/components/common/DateRangePicker.vue) | 遮罩、焦点、滚动锁定、浮层定位、键盘避让和关闭行为 |
| 图标、主题、语言 | [Icon](../frontend/src/components/icons/Icon.vue)、[品牌图标](../frontend/src/components/icons/brandIcons.ts)、[useThemeMode](../frontend/src/composables/useThemeMode.ts)、[i18n](../frontend/src/i18n/index.ts) | 图标笔画、文字基线、系统主题切换、中英文长度和本地化数字 |

**同屏比对。** 用同一视口、主题、语言、缩放、侧栏状态和同量数据，把新组件放在旧组件旁或交替查看前后截图。对齐容器左右边线、标题层级、行高、留白、控件高度、圆角、图标间距、分隔线、阴影和操作顺序。发现差异先检查计算样式和父容器。确需例外时记录使用场景及原因。

- 保持 Kumo 黑白灰层级，使用 `--vsve-kumo-base`、`--vsve-kumo-elevated`、`--vsve-kumo-recessed`、`--vsve-kumo-hairline`。相邻表面只留一条 1px 分隔线，避免双框、厚重阴影和独立配色。语义色配合文字或图标，危险样式仅用于对应操作。
- 按所在页面使用 `.card`、`.input`、`.btn`、`.badge`、`.vsve-mono-num`。按钮已有间距，图标不重复加外边距。优先局部样式，修改全局令牌或选择器先列影响范围。动效使用现有节奏，尊重减少动态效果偏好，资源本地加载。
- 每个组件检查适用的默认、悬停、键盘聚焦、按下、选中、禁用、加载、空数据、错误、重试和成功状态。表单要有明确标签、字段级错误和提交反馈。保存失败保留输入，提交中防重复操作。图标按钮提供可读名称，状态不能仅靠颜色表达。

### 模型与品牌标识

1. 先确认这行文字代表产品、厂商、接入平台还是混合分组。模型使用 [ModelVendorIcon](../frontend/src/components/icons/ModelVendorIcon.vue) 的 `model` 属性传真实 ID，或复用 [ModelIcon](../frontend/src/components/common/ModelIcon.vue)。厂商筛选只传 `vendor`。平台字段使用 [PlatformIcon](../frontend/src/components/common/PlatformIcon.vue)，混合组沿用组合图形。禁止通过用户自定义的分组名、倍率、接口协议推测产品。
2. 先查 [品牌来源和待核清单](../frontend/src/components/icons/BRAND_SOURCES.md)。优先使用允许当前场景使用的官方素材，保留完整图形、颜色、比例与留白。品牌色集中于图形，沿用 Kumo 中性背景，选中时使用描边或勾选。已识别但缺少可靠独立标识的产品保留产品 ID 和名称，配中性类别图标，避免冒用厂商或渠道图形。身份不明时显示中性图标并保留名称。
3. 分组摘要 14px，筛选和下拉 16px，列表图形 18px 配 28px 容器，卡片 24px 配 40px 容器，详情手机 26px 配 40px 容器，宽屏 32px 配 48px 容器。尺寸指外部占位，品牌最小尺寸与留白要求优先。触控范围单独检查。
4. 单站调整按 [品牌维护](../frontend/src/components/icons/BRAND_SOURCES.md#品牌维护) 操作。新增内置品牌时同步 [本地注册表](../frontend/src/components/icons/brandIcons.ts)、[品牌目录](../frontend/src/utils/brandDirectory.ts)、[后端内置 ID](../backend/internal/service/setting_model_brands.go) 和素材记录，按需补充 [产品匹配](../frontend/src/utils/modelBrand.ts)、[厂商归类](../frontend/src/utils/modelVendor.ts) 及测试。
5. 核对原始 ID、代理前缀、别名、相似但无关的名称、深浅主题、重复渐变与未知回退。运行 `pnpm --dir frontend exec vitest run src/components/icons src/components/modelPlaza src/utils/__tests__/modelBrand.spec.ts src/views/admin/__tests__/ModelBrandsView.spec.ts`。
5. 用同一批数据在 `/pricing`、`/keys`、`/available-channels` 检查筛选、卡片、详情、分组和渠道。对照图可临时遮住名称检查轮廓，正式界面保留文字。涉及辨识效率结论时，用相同目标、交错顺序做人工查找测试，记录首次点对比例与查找时间中位数。自动化点击只能证明交互和映射结果。

## 3. 设备与视口矩阵

以下是项目的**代表性测试视口**，单位为 CSS 像素。它们用于复现布局压力，不对应固定机型，也不要求把这些数值写成 CSS 断点。以实际可用宽高为准，尤其要扣除侧栏、双栏编辑器和嵌入容器。

| 环境 | 代表视口 | 重点操作 |
| --- | --- | --- |
| Windows PC · Chrome / Edge | 1366×768、1920×1080 | 鼠标、滚轮、Tab、Enter、Esc，展开与收起侧栏，浏览器放大到 125% 和 200% |
| Mac · macOS Safari / Chrome | 1440×900、窄窗 1024×768 | 触控板滚动、键盘焦点、窗口缩放、深浅主题、菜单靠边展开 |
| Android 手机 · Chrome | 360×800、412×915，横屏 800×360 | 单手触控、输入法、系统返回、长文本换行、底部按钮 |
| iPhone · iOS Safari | 375×667、390×844、430×932，横屏 844×390 | 地址栏伸缩、安全区、软键盘、输入聚焦、旋转、弹层滚动与关闭 |
| iPad · iPadOS Safari | 768×1024、820×1180、1024×1366，横屏交换宽高 | 触摸和外接键盘、弹层定位、侧栏切换、横竖屏布局 |
| iPad 分屏、其他平板、折叠设备或桌面窄窗 | 320、507、600、744 像素可用宽度，连续拖动至全宽 | 双栏转单栏、操作收纳、浮层重新定位、草稿与选中项保持 |

**每次如何选测**

1. 每个有界面变化的任务，至少覆盖每行一个代表场景，加一次手机横屏、iPad 横竖屏及窄分屏。只改文案也要看真实落点和最长语言。既有问题先复现原尺寸。
2. 新页面、新公共组件、导航、弹层、固定栏、全局样式或布局改动，跑完整矩阵。对实际使用的每个布局切换点，检查前一像素、临界值、后一像素。例如切换点为 768 时检查 767、768、769。另做一次连续缩放，防止只在截图尺寸正常。
3. 每条设备线至少完成一次核心操作。桌面和触屏分别覆盖浅色、深色、中文、英文，交叉使用即可。主题、翻译或密度本身有变化时覆盖受影响组合。改公共组件需列出调用方，按不同布局和使用方式各选现有页面回归。
4. 开发时可用浏览器响应式模式、Chromium 或 WebKit 扩展覆盖。记录宿主系统、浏览器或引擎、视口、触控模式和测试方式。Windows 上调到 Mac 的尺寸只能记录为相同视口。WebKit 测试不等同于 Safari 真机。软键盘、系统返回、刘海安全区、iPad 分屏和硬件交互的结论须来自对应设备或远程真机。

## 4. 实际操作与通过标准

用测试数据从真实入口进入，跑完“打开 → 输入或选择 → 提交 → 确认结果 → 返回或刷新”以及一次失败恢复。展示页相应验证浏览、筛选、跳转和返回。组件独立预览不能覆盖导航、权限和滚动容器造成的问题。

| 检查项 | 操作与通过标准 |
| --- | --- |
| 内容与溢出 | 测试空值、长英文、中文、多位金额、长 URL、长选项和大量列表项。页面根节点无意外横向滚动、裁切、错位或重叠。局部代码块或宽表格允许有边界的横向滚动，关键操作仍可达。避免用全局 `overflow-x: hidden` 掩盖问题。 |
| 导航与表格 | 窄屏按优先级换行、折叠或转卡片，不能直接丢掉操作。触摸无需悬停即可使用。拖拽排序提供上下移动等替代操作。筛选后旋转或分屏，检查筛选值、排序、选择、页码和草稿。 |
| 触摸与键盘 | 主要触控热区以 44×44 CSS 像素为设计目标，可通过留白扩大命中范围，紧邻按钮不能误触。Tab 顺序自然、焦点清晰，Enter / Space 按控件语义触发。关闭弹层后焦点返回触发处。 |
| 软键盘与固定栏 | 聚焦首项和末项，输入、切换输入法、滚到底、校验失败、收起键盘并再次打开。输入框、错误提示、取消和保存始终能滚动到可见位置。检查四边安全区、动态视口高度及横屏短高度。页面内不要另写全局缩放限制。 |
| 弹窗、下拉与抽屉 | 从屏幕四角和滚动容器底部打开，在弹窗里再开下拉。滚动、旋转、缩放后不能跑出屏幕。Esc 只关闭顶层，弹窗焦点不逃逸，关闭后背景可滚动且位置恢复。优先复用 [弹窗视口](../frontend/src/composables/useDialogViewport.ts)、[弹层栈](../frontend/src/utils/dialogStack.ts)、[浮层定位](../frontend/src/composables/useAnchoredPanel.ts)。 |
| 主题与异常 | 运行中切换系统、浅色与深色主题。验证占位文字、禁用态、焦点、错误、图标、遮罩和浮层可辨认。慢响应、断网、空结果、权限不足时有明确下一步，无重复提交、无限加载或状态泄漏。 |

可在浏览器控制台辅助查找超出视口的节点。先检查根节点宽度，再逐一确认候选元素是否属于已收起的抽屉、局部滚动区或动画。另行检查纵向遮挡、键盘和触摸，宽度一致无法证明这些操作可用。

```js
const root = document.documentElement
console.log({ viewport: root.clientWidth, content: root.scrollWidth })
console.table([...document.body.querySelectorAll('*')].flatMap(el => {
  const { left, right, width } = el.getBoundingClientRect()
  if (!width || (left >= -1 && right <= root.clientWidth + 1)) return []
  return [{ element: el, left, right }]
}))
```

## 5. 回归与交付

从仓库根目录运行。使用已有开发环境或隔离测试数据，避免在生产实例执行写操作。测试记录里注明真实接口、测试实例或固定响应。关闭临时服务，保留和本次变更直接相关的证据。

```sh
# 启动前端，按终端实际地址打开目标路由
pnpm --dir frontend run dev

# 另一终端执行前端检查。完整发布要求见发布 SOP
pnpm --dir frontend run check:i18n
pnpm --dir frontend run typecheck
pnpm --dir frontend run lint:check
make test-frontend-critical
pnpm --dir frontend run build
```

新交互和修复附对应的组件测试，回归用例应能捕获原问题。根目录 [Makefile](../Makefile) 中的关键测试清单只覆盖部分页面，另跑本次涉及的测试。调整日期浮层时，可直接运行 `pnpm --dir frontend exec vitest run src/components/common/__tests__/DateRangePicker.dismiss.spec.ts`。涉及嵌入式静态资源、首屏或服务端注入时，再按开发指南编译带 `embed` 的后端并验证构建产物。

**验收结论**用“通过 / 未通过 / 待验 / 不适用”。已确认的遮挡、越界、丢输入、不可达操作、错误提交和明显风格偏差须先修复再复测。缺少设备时先完成可用的模拟和自动化检查，明确列出待验设备、风险与复测步骤。不得将构建绿灯、单张截图或单个桌面浏览器写成全端通过。

截图至少覆盖桌面、手机、平板及最易出问题的交互状态。新组件附同区域对照，修复附同尺寸前后对照。截图和日志脱敏，使用 `output/ui/<任务>/` 保存本地材料，评审时提供团队可访问的附件或链接。该目录默认被 Git 忽略，勿把本地路径当作团队共享链接。

### 可复制的交付记录

创建拉取请求时填写 [PR 模板](../.github/pull_request_template.md)。直接交付时可复制下方记录。已有完整记录时引用同一份证据即可。

```text
变更与入口（路由 / 角色 / 数据来源）：
设计参照与复用组件（差异和原因）：
核心操作、异常恢复及共享调用方：
Windows PC / macOS（分别写系统、浏览器、视口、方式和结果）：
Android / iPhone（分别写横竖屏、触控、键盘和结果）：
iPad / 其他平板（横屏、竖屏、分屏及结果）：
浅色 / 深色、中英文、键盘焦点、缩放及临界宽度：
自动化测试和构建结果：
证据、发现的问题与复测结果：
待验项、影响与补测步骤（无则写无）：
```

本文件统一维护设备矩阵和验收步骤。修改设计令牌、公共组件、路由或测试命令时，同步核对 [前端入口](../frontend/README.md)、[开发指南](../DEV_GUIDE.md) 和 [推送与发布 SOP](PUSH_AND_RELEASE_SOP.md)。
