# Dashboard 前端质量审计报告

**审计范围**: `dashboard/`（Vue 3 + Element Plus + Vite）  
**审计依据**: frontend-design skill（设计原则与反模式）、WCAG 2.x、性能与主题规范  
**审计日期**: 2025-03

---

## Anti-Patterns Verdict

**结论: 部分符合 AI 生成特征，需针对性改进。**

| 反模式类型 | 是否存在 | 位置/说明 |
|------------|----------|-----------|
| **紫色到蓝渐变** | ✅ 是 | `Login.vue` 背景 `linear-gradient(135deg, #667eea 0%, #764ba2 100%)` — 典型 AI 配色 |
| **灰字在彩色背景上** | ⚠️ 风险 | 多处 `#64748b`、`#94a3b8` 在浅色背景上，对比度尚可但偏灰 |
| **纯黑/纯白** | ✅ 是 | `#fff`、`#ffffff` 在 Login、WelcomePage、M1Sidebar 等大量使用；未统一使用 tint |
| **统一卡片网格（icon + 标题 + 描述）** | ✅ 是 | `WelcomePage.vue` 四张 feature-card 完全同构，符合 “identical card grids” |
| **大图标 + 圆角放在每个标题上** | ✅ 是 | Welcome 顶部 64px emoji、每张卡片 40px emoji；M3/M4/M5/M6 占位页均为 64px 图标 + h2 + “待开发” |
| **玻璃拟态/泛用模糊** | ❌ 未发现 | — |
| **渐变文字** | ❌ 未发现 | — |
| **Bounce/弹性缓动** | ✅ 是 | `transitions.scss` 定义 `@keyframes bounce` 与 `.bounce` 类 |
| **过度使用圆角矩形 + 通用阴影** | ✅ 是 | Welcome 卡片 `border-radius: 12px` + `box-shadow`；多处 8px/12px 圆角 + 浅阴影 |
| **字体** | ⚠️ 系统栈 | `index.scss` 使用 `-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto...`，未使用 Inter 但属常见栈 |
| **中心化布局** | ✅ 是 | Welcome 整页 `text-align: center`，四卡网格居中 |

**总结**: 登录页渐变、欢迎页卡片网格与占位页的“大图标 + 标题 + 描述”模式、以及全局硬编码色值与 bounce 动效，均符合 frontend-design 中列出的 AI slop 特征。需通过设计令牌、布局与动效规范系统性改进。

---

## Executive Summary

- **问题总数（按严重性）**: Critical 3，High 8，Medium 12，Low 6
- **最需优先处理**: ① 登录表单无障碍（无可见 label）；② 布局最小宽度导致小屏无法使用；③ 颜色与主题未统一为 design tokens，硬编码遍布
- **整体评价**: 功能结构清晰，Element Plus 使用规范，但无障碍、响应式、主题一致性和“去 AI 感”有较大提升空间
- **建议下一步**: 先做 `/normalize`（设计令牌 + 去硬编码），再做 `/adapt`（响应式与触控目标），最后用 `/polish` 与 `/harden` 收尾

---

## Detailed Findings by Severity

### Critical Issues

| ID | 位置 | 类别 | 描述 | 影响 | 标准/依据 | 建议 | 推荐命令 |
|----|------|------|------|------|-----------|------|----------|
| C1 | `views/Login.vue` | Accessibility | 登录表单 `el-form-item` 未提供 `label`，仅依赖 placeholder（“用户名”“密码”） | 屏幕阅读器无法正确关联标签，WCAG 2.1 1.3.1 Info and Relationships、3.3.2 Labels or Instructions | 为每项设置 `label="用户名"` / `label="密码"` 并确保可见或通过 `aria-label` 暴露 | 使用 `el-form-item` 的 `label` 或为 `el-input` 增加 `aria-label` | `/harden` |
| C2 | `views/layout/Index.vue` 及 `.base-content` 使用处 | Responsive | 内容区 `.base-content` 设置 `min-width: 968px` | 视口 &lt; 968px 时出现横向滚动或内容被裁切，移动端几乎不可用 | 响应式最佳实践、WCAG 2.1 1.4.10 Reflow | 改为流动布局 + 断点或 `max-width` 限制，去掉固定 min-width；或为小屏提供替代布局 | 使用 clamp/百分比/容器查询 | `/adapt` |
| C3 | 全局样式与多组件 | Theming | 大量硬编码颜色（如 `#64748b`、`#0f172a`、`#e2e8f0`、`#189bfe`、`#fff`）分散在 `variables.scss`、`colors.scss`、`neuronex-variables.scss` 及各 Vue 文件 | 无法统一换肤、难以维护；与 design tokens 规范不符 | 主题/设计系统规范 | 将颜色收敛到单一 token 文件（如 neuronex-variables），组件只引用变量或 CSS 变量 | `/normalize` |

### High-Severity Issues

| ID | 位置 | 类别 | 描述 | 影响 | 标准/依据 | 建议 | 推荐命令 |
|----|------|------|------|------|-----------|------|----------|
| H1 | 全局 | Accessibility | 未发现自定义 `:focus` / `outline` / `focus-visible` 样式 | 键盘用户可能无法清晰看到焦点位置，尤其自定义控件 | WCAG 2.1 2.4.7 Focus Visible | 为可聚焦元素定义明显焦点环（不依赖浏览器默认） | 在 `common.scss` 或组件中增加 focus-visible 样式 | `/polish` 或 `/harden` |
| H2 | `views/layout` | Accessibility | 布局使用通用 `div`，未使用 `<main>`、`<nav>`、`<header>` 等地标 | 辅助技术无法快速定位主内容与导航 | WCAG 2.1 1.3.1、2.4.1 Bypass Blocks | Header/Sidebar/Content 使用语义化标签或 `role="banner"` / `role="navigation"` / `role="main"` | 在布局组件中改用语义标签 | `/harden` |
| H3 | `views/Login.vue` | Theming / Anti-pattern | 登录页背景 `linear-gradient(135deg, #667eea 0%, #764ba2 100%)` | 典型“紫色到蓝”AI 配色，与品牌主色 #189bfe 不一致 | frontend-design Color & Theme | 改为基于主色的渐变或纯色背景 | 使用 design tokens | `/normalize` + `/colorize` 或 `/quieter` |
| H4 | `styles/transitions.scss` | Motion | 提供 `@keyframes bounce` 与 `.bounce`（ease 无限循环） | 与 “DON'T use bounce or elastic easing” 冲突，易显得廉价 | frontend-design Motion | 移除或改为非 bounce 的微动（如 ease-out 单次） | 删除/替换 bounce | `/polish` |
| H5 | `views/m1/components/M1Sidebar.vue`、`NodeList.vue` 等 | Performance | 多处使用 `transition: all 0.2s` / `transition: all 0.3s` | 可能触发 layout（如 width/height），增加重绘成本 | frontend-design Motion、性能最佳实践 | 限制为 `transform` 与 `opacity`，避免 all | 明确指定属性 | `/optimize` |
| H6 | `views/m1/components/WelcomePage.vue` | Anti-pattern | 四张卡片完全同构：icon + h3 + p，同一圆角与阴影 | “Identical card grids” 反模式，缺乏层次与节奏 | frontend-design Layout & Space | 在尺寸、留白或视觉权重上做区分 | 调整布局与间距节奏 | `/distill` 或 `/bolder` |
| H7 | 多处 Vue 组件 | Theming | 组件内直接写 `#0f172a`、`#64748b`、`#e2e8f0`、`#f8fafc` 等 | 与 design tokens 脱节，暗色主题无法继承 | 主题一致性 | 改为引用 SCSS 变量或 CSS 变量 | 统一 token | `/normalize` |
| H8 | `views/layout/components/Header.vue` | Theming | 头像背景写死 `backgroundColor: '#5470c6'` | 与 neuronex 主色 #189bfe 不一致；variables.scss 中 $primary-color 为 #5470c6，存在多套主色 | 品牌与主题一致 | 统一主色为单一 token | `/normalize` |

### Medium-Severity Issues

| ID | 位置 | 类别 | 描述 | 影响 | 建议 | 推荐命令 |
|----|------|------|------|------|------|----------|
| M1 | `views/Login.vue` | Responsive | 登录容器固定 `width: 420px` | 极小屏可能过宽 | 使用 max-width + 100% 或 clamp | `/adapt` |
| M2 | 多个 M1 组件 | Responsive | 表格列与对话框使用固定 `width: 120px`、`180px` 等 | 小屏易拥挤或溢出 | 考虑 min-width + 弹性或响应式列显隐 | `/adapt` |
| M3 | `index.html` | Accessibility | 无 skip link | 键盘用户需多次 Tab 才能进入主内容 | 增加“跳到主内容”链接 | `/harden` |
| M4 | `styles/index.scss` | Responsive | 滚动条 thumb 使用 `rgba(255,255,255,0.2)` | 在浅色背景 (#f6f8fa) 下几乎不可见 | 根据背景使用对比度足够的颜色 | `/polish` |
| M5 | M3/M4/M5/M6 占位页 | Anti-pattern | 统一为 64px 图标 + h2 + “此页面待开发” | 重复模板化，缺乏模块个性 | 差异化空状态或统一为设计系统占位组件 | `/onboard` 或 `/delight` |
| M6 | `views/m1/components/WelcomePage.vue` | Motion | 卡片 `transition: all 0.3s` 且 hover 时 `transform: translateY(-2px)` | all 可能包含 layout 属性 | 改为 `transition: transform 0.3s ease-out, box-shadow 0.3s ease-out` | `/optimize` |
| M7 | 多处 | Theming | `#fff` / `#ffffff` 直接使用 | 未按 frontend-design 使用轻微 tint | 使用 token 如 `$--header-bg` 或浅色 tint | `/normalize` |
| M8 | `views/m1/components/NodeList.vue` 等 | Performance | 表格单元格或行内大量内联样式与复杂模板 | 可能增加渲染与 diff 成本 | 将稳定样式抽到 class，减少内联 | `/optimize` |
| M9 | 表单与表格 | Accessibility | 依赖 Element Plus 默认 focus 样式 | 若全局覆盖了 outline，可能削弱焦点可见性 | 确保未移除 focus 样式，并增强焦点环 | `/harden` |
| M10 | i18n 与错误信息 | UX | 部分文案为中文硬编码，错误/空状态未系统检查 | 国际化与一致性不足 | 统一走 i18n；错误与空状态文案统一审查 | `/clarify` + `/harden` |
| M11 | `styles/common.scss` | Theming | 存在 `#071927`、`#595d69` 等深色，与主色/背景关系不清晰 | 暗色场景未成体系 | 若有暗色模式，应纳入 token 与开关 | `/normalize` |
| M12 | 图片 | Accessibility | Header logo `alt="logo"` 信息量低 | 应描述为“EMQX DataOps”或品牌名 | 改为 `alt="EMQX DataOps"` 或等效 | `/polish` |

### Low-Severity Issues

| ID | 位置 | 类别 | 描述 | 建议 | 推荐命令 |
|----|------|------|------|------|----------|
| L1 | 多个组件 | Performance | 未发现显式 `will-change` 或 `contain` | 对高动效区域可酌情使用 | `/optimize` |
| L2 | 全局 | Performance | 未做按路由或组件的懒加载审计 | 大路由可考虑 `defineAsyncComponent` 或路由懒加载 | `/optimize` |
| L3 | 多文件 | 一致性 | 同时存在 `#1d1d1d` 与 `#0f172a`、`#343741` 等深色 | 统一为 1–2 个标题/正文深色 token | `/normalize` |
| L4 | WelcomePage | UX | 欢迎区与卡片文案可更简洁，避免与标题重复 | 精简描述，突出行动点 | `/clarify` |
| L5 | 占位页 | UX | “此页面待开发” 对用户价值低 | 改为“即将推出”+ 简要说明或引导 | `/onboard` |
| L6 | transitions.scss | Motion | `.hover-lift` 使用 `transition: all` | 改为 transform + box-shadow | `/optimize` |

---

## Patterns & Systemic Issues

1. **颜色硬编码遍布**  
   除 `variables.scss`、`colors.scss`、`neuronex-variables.scss` 外，至少 15+ 个 Vue/SCSS 文件直接使用十六进制色，且存在两套“主色”（#5470c6 与 #189bfe）。应统一为单一 token 体系并在组件中只引用 token。

2. **触控目标未系统检查**  
   侧栏折叠按钮、M1 侧栏图标按钮、表格内操作按钮等尺寸未在审计中逐项测量。建议统一保证可点击区域 ≥ 44×44px（WCAG 2.5.5 Target Size）。

3. **焦点样式未显式定义**  
   全项目未发现自定义 `:focus` / `:focus-visible` 样式，仅依赖 Element Plus 默认。若将来覆盖全局 outline，易导致焦点不可见，需在设计系统中明确焦点环规范。

4. **布局语义与地标缺失**  
   主布局为 `div` 嵌套，缺少 `<main>`、`<nav>`、`<header>` 或对应 ARIA 地标，不利于屏幕阅读器与“跳过导航”等模式。

5. **动效使用 “all” 与 bounce**  
   多处 `transition: all` 可能触发 layout；`transitions.scss` 提供 bounce 动画，与设计规范冲突，需统一改为 transform/opacity 与合规缓动。

---

## Positive Findings

- **Element Plus 使用规范**：表单、表格、对话框、菜单等均按组件库方式使用，有利于无障碍与一致性。
- **表单多数带 label**：M1 相关表单（NodeList、AddDevice、AddTemplate、TemplateDesigner 等）的 `el-form-item` 普遍带 `label`，表单项可访问性较好。
- **图片 alt 大部分存在**：M1Sidebar 图标与 Login logo 均有 alt；仅 Header logo 的 alt 过于笼统。
- **设计变量已部分集中**：`neuronex-variables.scss` 与 `variables.scss` 提供了主色、背景、边框、圆角等，可作为 token 化的基础。
- **i18n 已接入**：存在 `zh.ts` / `en.ts`，为后续文案与无障碍文案统一提供基础。

---

## Recommendations by Priority

### 1. Immediate（本迭代）

- 修复 **C1**：登录表单增加可见或可读的 label。
- 缓解 **C2**：取消或放宽 `.base-content` 的 `min-width: 968px`，或为小屏提供替代布局。
- 启动 **C3**：在 neuronex-variables 中收口主色与常用色，替换 2–3 个高流量页的硬编码色（如 Login、Welcome、Header）。

### 2. Short-term（下一迭代）

- 落实 **H1、H2**：增加焦点样式与地标/语义结构。
- 落实 **H3、H7、H8**：登录页与 Header 改用 token；减少组件内硬编码色。
- 落实 **H4、H5、M6、L6**：移除或替换 bounce；将 `transition: all` 改为具体属性。

### 3. Medium-term（后续迭代）

- **M1–M2、M4**：响应式与触控目标、滚动条对比度。
- **M3、M9、M12**：Skip link、焦点策略、图片 alt 文案。
- **H6、M5**：欢迎页卡片差异化、占位页与空状态设计（/onboard、/delight）。

### 4. Long-term

- **M10、M11**：i18n 与错误/空状态文案体系；暗色主题若需要则纳入 token。
- **L1–L2**：动效与包体优化；路由/组件懒加载。

---

## Suggested Commands for Fixes

| 目标 | 推荐命令 | 覆盖问题 |
|------|----------|----------|
| 设计令牌与颜色/主题统一 | `/normalize` | C3, H3, H7, H8, M7, M11, L3 |
| 响应式与触控/小屏 | `/adapt` | C2, M1, M2 |
| 焦点、地标、表单 label、错误与边缘情况 | `/harden` | C1, H1, H2, M3, M9, M10 |
| 动效与 transition 优化 | `/optimize` | H5, M6, L1, L2, L6 |
| 去除 bounce、统一焦点与细节 | `/polish` | H4, M4, M12 |
| 欢迎页与占位页体验 | `/onboard`、`/delight` | H6, M5, L4, L5 |
| 欢迎页卡片差异化、减少“卡片网格”感 | `/distill` 或 `/bolder` | H6 |
| 登录页视觉降噪/品牌统一 | `/quieter` 或 `/colorize` | H3 |

---

## 修复进度（按推荐命令核对）

以下为按「Suggested Commands」逐条核对的执行情况，便于查漏。

| 命令 | 覆盖问题 | 已做 | 未做/待补 |
|------|----------|------|-----------|
| **/normalize** | C3, H3, H7, H8, M7, M11, L3 | Login、Header、WelcomePage、**M1Sidebar**、**NodeList** 已用 token；**7 个占位页**（m3/m4/m5/m6/integration/access-control/monitoring）已用 token + 统一样式 | TemplateInfo、MqttAccessView、AddDeviceDialog、debug、common.scss 等仍含硬编码色 |
| **/adapt** | C2, M1, M2 | C2 已去掉 min-width；Login 已 max-width+padding | M2 表格/对话框固定列宽未改；触控目标 44px 未系统检查 |
| **/harden** | C1, H1, H2, M3, M9, M10 | C1 登录 label；H1 全局 focus-visible；H2 地标+skip link；M3 skip link；M9 焦点已增强 | M10 i18n/错误文案未系统做 |
| **/optimize** | H5, M6, L1, L2, L6 | M6 Welcome 卡片、**M1Sidebar**、**NodeList** 的 transition 已改为具体属性；L6、transitions.scss 已改 | L1/L2（will-change、路由懒加载）未做 |
| **/polish** | H4, M4, M12 | H4 已删 bounce；M4 滚动条对比度已改；M12 Logo alt 已改 | — |
| **/onboard、/delight** | H6, M5, L4, L5 | **7 个占位页**已改为「即将推出」+ 各模块简短描述；颜色与版式统一 | L4 欢迎区文案可再精简 |
| **/distill 或 /bolder** | H6 | **欢迎页四卡**已做差异化：首卡左侧主色条（--lead）、末卡主色淡底（--accent）、留白与 padding 区分 | — |
| **/quieter 或 /colorize** | H3 | 登录已改为主色蓝渐变 | 可视需求再微调 |

*本报告仅做问题记录与建议，不包含具体代码修改。修复请结合上述推荐命令与优先级在后续任务中执行。*
