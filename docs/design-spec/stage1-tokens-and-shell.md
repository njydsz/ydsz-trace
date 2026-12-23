# Stage 1 · 设计令牌与应用外壳

> 已实施（2026-12-21）。落地：`logv/src/style.css`（`:root` 令牌 + 全局组件类）、`logv/tailwind.config.js`（brand 色阶）、`logv/src/views/Layout.vue`、`logv/index.html`。
> 基线参考：ydsz-receipt V2「暖阳工作台」（仅取暖红一域，不做 `data-domain` 双域）。

## 1. 设计目标

1. 与 ydsz-receipt 门店端同观感：暖红主色、浅色轻导航、白底卡片、墨色中性阶。
2. 一套令牌覆盖全部界面：颜色 / 字号 / 圆角 / 阴影 / 动效都有变量，页面不再各自硬编码。
3. **仅浅色**：移除深色模式（无 `data-theme`、无主题切换入口），减少维护面。

## 2. 色彩令牌

CSS 变量定义于 `style.css :root`；Tailwind 侧 `brand-{50..900}` 与之一致。

### 2.1 背景 / 表面

| 变量 | 色值 | 用途 |
|---|---|---|
| `--bg` | `#F5F6F8` | 页面底色（主区） |
| `--surface` / `--panel` | `#FFFFFF` | 卡片 / 弹窗 / 顶栏 |
| `--panel-soft` | `#FAFBFC` | 筛选条 / 次级面 |
| `--bg-card-muted` | `#F2F4F7` | 表头底 / 骨架底 / 输入禁用底 |

### 2.2 边框 / 分割线

| 变量 | 色值 |
|---|---|
| `--line` | `#EAECF0` |
| `--line-2` | `#F2F4F7` |
| `--border-strong` | `#D0D5DD` |
| `--gray-300 / --gray-400` | `#D0D5DD / #98A2B3` |

### 2.3 文本

| 变量 | 色值 | 层级 |
|---|---|---|
| `--ink` | `#101828` | 一级标题 / 正文强调 |
| `--ink-2` / `--ink-3` | `#344054 / #475467` | 二级正文 |
| `--muted` | `#667085` | 辅助说明 |
| `--faint` | `#98A2B3` | 占位 / 时间戳 / 图例 |
| `--text-link` | `#C93A23` | 文字链接 / 行内操作默认色 |

### 2.4 品牌 ramp（暖红）

| 变量 | 色值 | 用途 |
|---|---|---|
| `--brand-50` | `#FFF2EE` | 浅底：选中行 / 高亮 / 信息条 |
| `--brand-100` | `#FFE3DA` | hover 浅底、`<mark>` 高亮底 |
| `--brand-200` | `#FFC9B8` | 边框点缀、进度轨道 |
| `--brand-300` | `#FFAB93` | 瀑布条 INFO 级、图表辅助 |
| `--brand-400` | `#F4836A` | 图表辅助 |
| `--brand-500` | `#E8452C` | **主色**：按钮 / 选中态 / 主图形 |
| `--brand-600` | `#C93A23` | hover / 按压、正文级红字、链接 |
| `--brand-700` | `#A82F1C` | 深强调 |
| `--brand-800 / --brand-900` | `#7C2315 / #52170E` | 浅底上的深标题 / 强调 |

### 2.5 语义色（浅底 / 深字成对使用）

| 语义 | 浅底 | 深字 | 典型场景 |
|---|---|---|---|
| ok | `--ok-bg #ECFDF3` | `--ok #067647` | 运行中 / 成功 / INFO 级日志 |
| warn | `--warn-bg #FFFAEB` | `--warn #B54708` | 告警 / WARN 级 / 限速 |
| danger | `--danger-bg #FEF3F2` | `--danger #B42318` | 错误 / ERROR 级 / 删除 |
| info (blue) | `--blue-bg #EFF8FF` | `--blue #175CD3` | 提示条 / 信息 |
| violet | `--violet-bg #F4F3FF` | `--violet #5925DC` | 辅助标识 |

规则：同一语义全站一种配色；pill / notice / tag 均按上表取色。

## 3. 字体与字号

- 字体栈（`--font`）：`-apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Source Han Sans SC", sans-serif`
- 等宽（`--mono`）：`"Cascadia Mono", "JetBrains Mono", ui-monospace, Consolas, "Courier New", monospace`（单号 / IP / 时间戳 / 数值）
- 基础字号 `13.5px`；字阶：

| 令牌 | 值 | 场景 |
|---|---|---|
| `--fs-xs` | 11.5px | pill / hint / 图例 |
| `--fs-sm` | 12px | 副标题 / 辅助说明 / 表头 |
| `--fs-base` | 13.5px | 正文 |
| `--fs-md` | 14px | 强调正文 |
| `--fs-page` | 22px | 页头标题（700，-0.2px） |
| `--fs-stat` | 27px | KPI 数值（700，tabular-nums） |

## 4. 形状 / 阴影 / 动效

| 类别 | 值 |
|---|---|
| 圆角 | xs 8（pill/tag）、sm 10（控件/按钮）、base/lg 14（卡片/弹窗）、xl 16、full 9999 |
| 阴影 | card `0 1px 2px rgba(16,24,40,.03)`；card-hover `0 4px 12px rgba(16,24,40,.07)`；pop `0 24px 48px rgba(16,24,40,.22)` |
| 动效 | `--ease: cubic-bezier(.16,1,.3,1)`；fast 150ms、normal 240ms；`prefers-reduced-motion` 下归零 |

全局基础：`::selection` = `--brand-100` 底 + `--ink` 字；`:focus-visible` = 2px `--brand-500` 描边 offset 2；滚动条 10px（content-box 留白手法，thumb `--gray-300`→hover `--gray-400`）；原生 `date/time/datetime-local/checkbox/radio` 的 `accent-color` = `--brand-500`。

## 5. 应用外壳（`.layout-root`）

### 5.1 结构

```
.layout-root (100vh flex)
├── .aside-custom  228px  白底 + 右描边
│   ├── .brand           Logo 38px（暖红渐变 140°）+ 名称 15/700 + 副标题 11.5 faint
│   ├── .aside-nav       分组导航
│   │   └── .nav-group × 4（日志分析 / 监控运维 / 系统配置 / 关于我们）
│   └── .sidebar-foot     底部账号：头像 34（brand-50 底）+ 姓名 + 角色 + 退出图标钮
└── 右侧容器
    ├── .header-custom  58px  白底 + 下描边
    │   ├── 左：面包屑（组名 / 当前页，末级 600）+ 常驻搜索框 .top-search（Ctrl K）
    │   └── 右：账号下拉（修改密码 / 退出登录）
    └── .main-custom   底色 --bg，padding 20/26/36
        └── .main-inner  max-width 1480
```

### 5.2 导航态

- 菜单项：高 38px、10px 圆角、左右外边距 8px；默认 `--ink-3`；hover `--bg-aside-hover(#F7F8FA)`。
- 选中：`--brand-50` 底 + `--brand-600` 字（650）+ 左侧 3px `--brand-500` 指示条。
- **分组标题可点击折叠**（对齐 receipt）：默认全展开；高 30px、11px/600/`.08em`/faint，右侧 chevron 收起时旋转 -90°，hover `--bg-aside-hover` + 文字转 `--ink-3`；`aria-expanded` 同步。
- 侧栏 `user-select: none`。

### 5.3 顶栏

- **常驻全局搜索框** `.top-search`（对齐 receipt）：宽 300（max 32vw）、高 36、10px 圆角、底 `#F7F8FA` + 1px `#EEF0F4` 描边；左放大镜、右 `Ctrl K` kbd 胶囊；`:focus-within` 白底 + `--brand-500` 描边 + 3px 光晕；点击任意处聚焦，回车打开全局搜索。
- 图标按钮 `.header-icon-btn`：36×36、10px 圆角、1px `#EEF0F4` 描边、白底、`--ink-3`；hover `--gray-50` 底 + `--brand-600` 字 + `--brand-200` 描边。
- 账号下拉：头像 32（`--brand-50` 底 + `--brand-600` 字）；菜单项 hover `--brand-50` 底 + `--brand-600` 字。

## 6. 基础组件规格

| 组件 | 类名 / 载体 | 规格 |
|---|---|---|
| 页头 | `.page-head` / `.ph` | 标题 22/700 + 副标题 13 muted；右侧 `.page-tools` / `.ph-r`，主操作唯一 |
| 卡片 | `.el-card` | 14px 圆角、1px `--line` 描边、`--shadow-card`；卡头 padding 15/18；body 18 |
| 表格 | `.el-table` | 表头 `--bg-card-muted` 底 + 12px/600；行 hover `--brand-50`；斑马纹 `--bg-card-muted` |
| 状态 pill | `.pill` + `.p-green/.p-gray/.p-amber/.p-red/.p-blue/.p-violet/.p-brand` | 高 22、6px 圆角、11.5px/550、可选圆点 `.d` |
| 按钮 | `.el-button` | 10px 圆角、500；primary 唯一主操作 |
| 文字操作链 | `.t-act` / `.g` / `.red` / `.dis` | 12.5px/550；brand-600 / ink-3 / danger / faint |
| 输入 | `.el-input__wrapper` | 高 36（sm 32）；focus = brand-500 描边 + 3px `rgba(232,69,44,.12)` 光晕 |
| 筛选条 | `.filter-bar` | `--panel-soft` 底 + 1px `--line` + 10px 圆角；右侧「重置 / 查询」 |
| KPI | `.kpis.c2..c6` + `.kpi` | 15/16 padding；label 12.5 muted；value 27/700 tabular；副信息 11.5 faint；右上 `.ico.p/.b/.g/.y/.v/.gr` |
| 提示条 | `.notice.info/.brand/.ok/.warn/.danger/.gray` | 9/12 padding、10px 圆角、13.5/1.5 |
| 空状态 | `.empty` | 居中 36px 留白、12.5 faint + `.act` 下一步引导 |
| 分区标题 | `.sec-t` | 12.5/650 + 左 3px brand 指示条 |
| 占比条 | `.bar > i`（`.soft/.gray`） | 高 7、999 圆角、底 `--line-2` |
| 柱状 / 趋势 | `.bars` / `.spark` | 柱 `brand-200→500` 渐变；spark 选中 `--brand-500` |
| 键值行 | `.kvrow`（`.k` 108px muted + `.v`） | 底边 `--line-2` |
| 日志级别 | `.lv-error/.lv-warn/.lv-info/.lv-debug/.lv-muted` | danger 600 / warn 550 / ok / faint / ink-3 |
| 能力徽标 | `.cap-tag.cap-chat/.cap-embedding/.cap-rerank/.cap-default` | 同 pill 尺寸，按语义取色 |
| 工具类 | `.num` / `.mono` / `.txt-2/.txt-3/.txt-m/.txt-f` / `.text-ellipsis` | 数字右对齐 / 等宽 / 中性文字 / 省略 |

## 7. 状态规范

| 状态 | 表现 |
|---|---|
| 加载 | 骨架屏 `SkeletonLoader`（底 `--neutral-200`，shimmer `--gray-200→#fff`）；按钮 loading |
| 空 | `.empty` 文案 + 下一步动作（如「开始追踪」「新增规则」） |
| 错误 / 失败 | `--danger` 系；行内 `.t-act.red` + 二次确认（ElMessageBox） |
| 禁用 | `--faint` 文字 / `--panel-soft` 底 |

## 8. Element Plus 对齐

EP 主题变量在 `style.css :root` 重映射（`--el-color-primary` = `--brand-600`，light-3/5/7/8/9 取 ramp，success/warning/danger/info 取语义色，圆角/阴影同步）。全局覆盖详见 `style.css`「Element Plus 主题对齐」「全局组件样式」两节。

## 9. 验收清单

- [ ] 全库无硬编码 hex（除纯白 / 代码块深色文字等少数例外）。
- [ ] 全站无 `dark:` 变体与 `data-theme` 残留。
- [ ] 控制台各页：页头 / 筛选条 / 表格 / pill / 分页层次正确。
- [ ] 侧栏选中态、底部门账号、顶栏下拉可用。
- [ ] `npm run build` / `npm run lint:check` / `npm run test` 全绿。
