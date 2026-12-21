# 视口与响应式框架规格（对应 receipt window-chrome）

> 已实施（2026-12-21）。落地：`logv/src/views/Layout.vue`、`logv/src/App.vue`、`logv/src/components/MobileNav.vue`、`logv/src/composables/useBreakpoint.js`、`logv/src/composables/useKeyboardShortcuts.js`。
> trace 为浏览器直开应用，无桌面壳标题栏；本文档定义「窗口 = 浏览器视口」下的外壳策略。

## 1. 断点矩阵

| 断点 | 侧边栏 | 底部导航 | 主区内边距 | 备注 |
|---|---|---|---|---|
| ≥768px | 常驻 228px | 不显示 | `20px 26px 36px` | 常规桌面 / 平板横屏 |
| <768px | 浮层（ translateX(-100%) ↔ 0，遮罩 `rgba(0,0,0,.4)` ） | 显示 | `14px` | 遮罩点击关闭；顶部菜单按钮开合 |

- 侧栏开合状态：`sidebarOpen`（仅移动端有意义）；resize 回 ≥768 自动清空。
- 底部导航：5 Tab（对话 / 检索 / 实时 / 预警 / 总览），白底 + `--shadow-md`；active = brand-600 字 + brand-50 底 + 顶部 2px brand 指示条；图标 20px、文字 10.5px；含安全区 padding。
- 登录页不挂载 MobileNav（App.vue `showTabBar`）。

## 2. 滚动容器归属（防页面级横滚/纵滚穿透）

| 区域 | 滚动 | 说明 |
|---|---|---|
| 主区 `.main-custom` | `overflow-y: auto` | 页面级纵向滚动唯一出口 |
| 窄屏兜底 | `.layout-root/.main-custom { max-width:100vw; overflow-x:hidden }` | 防横向溢出（回归字符串受测试保护） |
| 日志流 `.log-viewer` | 内部滚动（高 500） | DynamicScroller 实测行高，`min-item-size` 契约不动 |
| 瀑布画布 | 组件内 `overflow-x-auto` + 800px 画布 | 页面不横滚 |
| 宽表格 | el-table 自身 `max-height` + 列 fixed | 表头底 `--bg-card-muted` |

## 3. 内容宽度

- `.main-inner` max-width **1480**；超宽屏居中，避免行长过长。
- 页头工具区 `.page-tools/.ph-r` 右对齐、可换行；标题与工具不允许互相挤压变形。

## 4. 快捷键

| 快捷键 | 动作 | 实现 |
|---|---|---|
| Ctrl/⌘ + K | 全局搜索（`GlobalSearchDialog`） | `useKeyboardShortcuts`，Layout 将 `open-search` 映射到本地打开方法 |
| Esc | 关闭弹层 / 下拉 | EP 组件默认 + 全局监听 |

## 5. 动效与可访问性

- 页面切换 `.fade-slide`（opacity + translateY，180ms ease，`mode="out-in"`）。
- 交互过渡统一 `--transition-fast`（150ms `--ease`）。
- `prefers-reduced-motion` 下所有动画/过渡归零（style.css 尾部）。
- 图标一律 Element Plus SVG（禁止 emoji 作为功能图标）；文字链 hover 有颜色反馈。

## 6. 验收清单

- [ ] 375px 宽：无横向滚动；侧栏浮层 + 遮罩 + 底部导航正常；登录页无底导。
- [ ] ≥768px：侧栏常驻、选中态正确、底导隐藏。
- [ ] 主区滚动时顶栏 / 侧栏不动；表格 / 日志流各自内部滚动。
- [ ] Ctrl/⌘+K 打开全局搜索；Esc 关闭。
- [ ] 系统开启「减少动态效果」后无位移动画。
