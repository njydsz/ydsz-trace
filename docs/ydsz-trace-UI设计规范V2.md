# Ydsz Trace · UI 设计规范 V2「暖阳工作台」

> 结构化版本（仿 ydsz-receipt `docs/design-spec`）见 **[docs/design-spec/README.md](design-spec/README.md)**（stage1 令牌与外壳 / stage2 日志分析页 / stage3 运维配置页 / stage4 登录页 / 视口响应式）。本文件为实施期总纲，保留作为索引与原则说明。
>
> 状态：**已全量实施（2026-12-21）**。
> 设计基线参考：`D:\Code\open\ydsz-receipt`（V2「暖阳工作台」，见其 `docs/design-spec/` 与 `docs/design-v2/`）。
> 落地位置：`logv/src/style.css`（令牌 + 全局组件）、`logv/tailwind.config.js`（brand 色阶）、`logv/src/views/*`、`logv/src/components/*`。

## 1. 总则

1. **单一取色来源**：界面颜色只允许引用 `style.css :root` 的 CSS 变量或 Tailwind `brand-*` 类，禁止新增硬编码 hex（既有硬编码逐步收敛到变量）。
2. **仅浅色主题**：按产品决策移除深色模式（删除 `data-theme=dark`、主题切换入口与 theme store），全站统一浅色「暖阳工作台」。
3. **主色**：暖红 `#E8452C`（与 receipt 默认域一致）；靛蓝 `#3D4FE0` 不引入（本项目无管理域/门店域双域切换需求）。
4. **不改契约**：路由、权限、接口、data-testid、业务逻辑保持不变；改动限定在模板结构与样式层。

## 2. 设计令牌

### 2.1 品牌 ramp（暖红）

| 变量 | 色值 | 用途 |
|---|---|---|
| `--brand-50` | `#FFF2EE` | 浅底（选中行、高亮、信息条） |
| `--brand-100` | `#FFE3DA` | hover 浅底、次级描边 |
| `--brand-200` | `#FFC9B8` | 边框点缀、进度轨道 |
| `--brand-300` | `#FFAB93` | 次要图形 |
| `--brand-400` | `#F4836A` | 图表辅助 |
| `--brand-500` | `#E8452C` | **主色**：按钮、选中态、图表主系列 |
| `--brand-600` | `#C93A23` | hover / 按压、文字链接 |
| `--brand-700` | `#A82F1C` | 深强调 |
| `--brand-800` | `#7C2315` | 浅底深标题字 |
| `--brand-900` | `#52170E` | 浅底正文强调 |

正文级红色文字统一用 `--brand-600`（对比度约 4.7:1）；`#E8452C` 仅用于 ≥14px 加粗文本 / 大按钮 / 图形。

### 2.2 中性

| 变量 | 色值 |
|---|---|
| `--ink` / `--ink-2` / `--ink-3` | `#101828` / `#344054` / `#475467` |
| `--muted` / `--faint` | `#667085` / `#98A2B3` |
| `--line` / `--line-2` | `#EAECF0` / `#F2F4F7` |
| `--bg` | `#F5F6F8`（页面底色） |
| `--panel` / `--panel-soft` | `#FFFFFF` / `#FAFBFC` |

gray-50 ~ gray-900 完整 ramp 见 `style.css`；Tailwind 侧另有 `--neutral-*` 别名保持兼容。

### 2.3 语义色

| 语义 | 浅底 / 深字 |
|---|---|
| 成功 ok | `--ok-bg #ECFDF3` / `--ok #067647` |
| 警告 warn | `--warn-bg #FFFAEB` / `--warn #B54708` |
| 危险 danger | `--danger-bg #FEF3F2` / `--danger #B42318` |
| 信息 blue | `--blue-bg #EFF8FF` / `--blue #175CD3` |
| 紫 violet | `--violet-bg #F4F3FF` / `--violet #5925DC` |

规则：浅色底 + 同族深色字；同一语义全站一种配色。

### 2.4 字体 / 字号 / 形状

- 字体栈：`-apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", ...`；等宽 `--mono` 用于单号 / IP / 数值。
- 字阶：辅助 11.5 / 12，正文 13.5，卡片标题 15（650），页面标题 22（700），统计数值 27（700，tabular-nums）。
- 圆角：控件 9–10，卡片 14，弹窗 14，pill 6，胶囊 999。
- 阴影：卡片 `--shadow-card` 轻投影；弹窗 `--shadow-pop`。
- 数字一律 `font-variant-numeric: tabular-nums`。

## 3. 应用外壳

```
.app-shell (flex, 100vh)
├── .aside-custom (228px, 白底, 右描边)
│   ├── .brand        品牌图标(38px 暖红渐变) + 名称 + 子标题
│   ├── .aside-nav    分组（日志分析 / 监控运维 / 系统配置 / 关于我们）
│   └── .sidebar-foot 底部账号（头像 + 姓名 + 角色）
└── 右侧
    ├── .header-custom (58px, 白底)  面包屑 | 搜索 | 账号下拉
    └── .main-custom  (底色 --bg, padding 20/26/36, 内容 max-width 1480)
```

- 导航项：38px 高、10px 圆角；选中 = `--brand-50` 底 + `--brand-600` 字 + 左侧 3px 指示条。
- 顶栏右侧保留：全局搜索、账号下拉（修改密码 / 退出）。主题切换入口已移除。
- 响应式：<768px 侧栏浮层化 + 顶部菜单按钮 + 遮罩（回归测试 `Layout.responsive.spec.js` 保护）。

## 4. 基础组件

- **按钮**：EP `el-button`，主按钮唯一；次操作文字链 `.t-act`（`.g` 灰 / `.red` 危险 / `.dis` 禁用）。
- **输入/选择**：高 36（sm 32）；focus = `--brand-500` 描边 + 3px `rgba(232,69,44,.12)` 光晕。
- **状态 pill** `.pill` + 变体：`.p-green` `.p-gray` `.p-amber` `.p-red` `.p-blue` `.p-violet` `.p-brand`，带圆点 `.d`。
- **卡片** `.el-card`：1px `--line` 描边、14px 圆角、轻阴影；卡头 15/18 padding；**禁止卡片套卡片**。
- **表格**：表头 `--bg-card-muted` 底 + 12px 600；行 hover `--brand-50`；数字列 `.num` 右对齐；超宽横滚在组件内部。
- **筛选条** `.filter-bar`：`--panel-soft` 底 + 1px 描边 + 10px 圆角；右侧「重置 / 查询」。
- **KPI** `.kpis.c4` + `.kpi`（label 12.5 / value 27 tabular / 副信息 / 右上图标块 `.ico.p|b|g|y|v|gr`）。
- **提示条** `.notice.info|brand|ok|warn|danger|gray`。
- **空状态** `.empty`：居中 12.5px `--faint` + 下一步引导。
- **分区标题** `.sec-t`：左侧 3px 暖红指示条。
- **占比条** `.bar > i`（`.soft` / `.gray`）；柱状图 `.bars`；迷你趋势 `.spark`。
- **键值行** `.kvrow`（`.k` 108px 灰 + `.v` 墨色）。

## 5. 页面模板（按 logv 页面归纳）

| 类别 | 版式 | 适用页面 |
|---|---|---|
| P1 驾驶舱 | KPI + 洞察卡 + 快捷入口 | Dashboard `/dashboard` |
| P2 对话工作台 | 对话流 + 常驻输入/结果区 | ConversationWorkbench `/conversation` |
| P3 检索工作台 | 筛选条 + 结果表 + 抽屉详情 | LogSearch `/logs`、LogTail `/tail` |
| P4 可视化详情 | 时间线/瀑布图 + 明细卡 | TraceView `/trace` |
| P5 标准列表 | 页头 + 筛选条 + 单表 + 分页 + 弹窗 CRUD | Clients `/clients`、Items `/items`、TaskList `/tasks`、Alerts `/alerts` |
| P6 配置 | 表单卡 + 开关 + 分区 | ModelCapability `/model-capability` |

跨页约定：

1. 页头统一 `.page-head` / `.ph`：标题 22px + 副标题 13px `--muted`；右侧主操作唯一。
2. 原「卡片顶部大段灰字说明」收敛为副标题 / `hint` / `notice`。
3. 行内操作文字链化；危险动作 `.t-act.red` + 二次确认。
4. 加载态保留骨架（`SkeletonLoader`），空态给下一步动作。
5. 图标使用 Element Plus SVG 图标，禁止 emoji 作为功能图标。

## 6. 登录页

未登录独立布局（不含外壳）：≥900px 左右分屏——左 360px 深色品牌区（`--ink` 底 + 暖红 Logo + 三条卖点 + 合规声明），右侧 `--bg` 底居中白色表单卡（max-width 420、1px 描边、14px 圆角）；<900px 品牌区折叠为顶部横条。逻辑与 `data-testid` 保持不变。

## 7. 验证

- `cd logv && npm run build`
- `cd logv && npm run lint:check`
- `cd logv && npm run test`（vitest 全量）
