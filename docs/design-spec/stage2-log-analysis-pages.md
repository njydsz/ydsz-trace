# Stage 2 · 日志分析域页面规格

> 已实施（2026-12-21）。落地：`logv/src/views/{Dashboard,ConversationWorkbench,LogSearch,LogTail,TraceView}.vue`、`logv/src/components/{DashboardInsight,AIStatusPanel,AnomalyTimeline,SkeletonLoader,ChatMessage,ExplanationCard,QueryResultCard,GlobalSearchDialog,SearchHistoryDropdown,TaskProgressRing,LogHistogram}`。
> 模板类别：P1 驾驶舱 / P2 对话工作台 / P3 检索工作台 / P4 可视化详情。

## 0. 通用约定

- 所有页面挂在 `.main-inner`（max-width 1480）内，页头统一 `.page-head` / `.ph`：标题 22px + 副标题 13px `--muted`；右侧主操作唯一。
- 筛选一律 `.filter-bar`（浅底 `--panel-soft` + 描边），条件控件在左，「重置 / 查询」在右（`.sp`）。
- 加载态统一 `SkeletonLoader`；空态统一 `.empty` + 下一步动作。
- 数字列 `.num` 右对齐；时间戳 / IP / 单号 `.mono`。

---

## 1. 日志驾驶舱 `/dashboard`（P1）

### 布局

```
.page-head  [h1 日志驾驶舱] [sub AI 驱动的分布式日志排障定位平台]      [历史检索] [进入对话工作台*]
.greet-banner  品牌渐变底(--brand-50→100) · brand-200 描边
  ├ .col-ico │ 标题(品牌语义) + 描述 + 时间        │ 平台徽章(Ydsz Trace) + 日期
.kpi-sec  .sec-t「AI 四层智能引擎」 ............ 近 24h N 次调用
  .kpis.c4 → 在线客户端 / 监控日志项 / 近期任务 / 失败任务
.ai-status 白卡 ×4：L0 规则层 / L1 统计层 / L2 嵌入层 / L3 生成层（层级编号 + 状态 pill）
.insight    Top 模板趋势(.bars + 排名 .rk) │ 异常事件时间线(AnomalyTimeline)
.about-card 技术栈标签(tech-tag) + 仓库链接(repo-link)
```

### 要点

- 快捷入口卡（如「进入对话工作台」）图标块用语义色渐变：ok / blue / warn / danger / violet；hover 上浮 + `--shadow-md`。
- KPI：label 12.5 muted、value 27/700 tabular-nums、副信息 `--faint`、右上 `.ico.*` 图标块。
- 引擎状态：每层一枚 pill（就绪 `p-green` / 降级 `p-amber` / 停用 `p-gray`）。
- 异常时间线：节点语义色（新增 blue / 消失 gray / 突增 danger），连线 `--line`；工具条统计 tabular-nums。

---

## 2. 日志检索助手 `/conversation`（P2，默认首页）

### 布局

```
.wb-head  .col-ico + 标题 15/650 + 副标题 ................. .t-act 新建会话
.message-list (14px 节奏)
  ├ 助手：.col-ico 头像 + 气泡(--brand-50 底 / --ink 字 / 10px 圆角)
  │        └ 富内容组件：ExplanationCard / QueryResultCard / 深色代码块(--ink 底 + #E4E7EC 等宽字)
  └ 用户：白卡 + --border 描边，右对齐
.composer 白卡（1px --line / 14px 圆角 / 轻阴影）
  ├ 输入区（textarea，聚焦 brand 光晕）
  └ 工具行 + 发送按钮（primary）
.task-progress  TaskProgressRing（stroke --brand-500，轨道 --line-2，中心值 27px tabular）
```

### 要点

- 结果卡 `QueryResultCard`：卡头标题 15/650 + hint 11.5 faint + 命中状态 pill；数值区 27/700。
- 说明卡 `ExplanationCard`：白卡 + `.sec-t` 标题 + `.kvrow` 键值行（意图 / DSL mono / 匹配行数）。
- 全局搜索 `GlobalSearchDialog`（Ctrl/⌘+K）：弹层内灰底搜索框；分组结果 hover/选中 `--brand-50`；快捷键 kbd（白底 1px `--line` 5px 圆角）；历史下拉 `SearchHistoryDropdown` 关键词 `.mono`、星标 warn。

---

## 3. 历史日志检索 `/logs`（P3）

### 布局

```
.page-head  [历史日志检索] [sub] .................. [搜索历史]
.filter-bar 客户端 / 采集项 / 日期 / 关键字 / 级别 / 正则开关 .... [清空] [查询*]
.el-card 结果区
  ├ 卡头：标题 15/650 + hint + 工具(≤2)
  ├ 直方图 LogHistogram（柱 --brand-200→600，坐标轴 --faint 10.5 mono）
  ├ 结果表：序号(.num) 时间(.mono) 级别(pill) 来源(.mono) 内容 …
  └ 分页 el-pagination
.drawer 详情：.sec-t 分区 + .kvrow；聚类样本 / 语义弹窗同样令牌化
.empty 引导「调整条件或清空筛选」
```

### 要点

- 级别 → pill：ERROR/FATAL `p-red`、WARN `p-amber`、INFO `p-green`、DEBUG `p-gray`、其他 `p-brand`。
- 行 hover `--brand-50`；关键字命中 `<mark>`（`--brand-100` 底 + `--brand-700` 字）。
- 表头底 `--bg-card-muted` + 12px/600；耗时 / 条数等数值列 `.num`。

---

## 4. 实时日志追踪 `/tail`（P3）

### 布局

```
.page-head  [实时日志追踪] [sub] .................. 连接状态 pill（运行中 p-green / 已停止 p-gray / 异常 p-red）
.filter-bar 客户端 / 采集项 / 日期 / 关键字 / 正则 / 级别 / 模板提取开关 .... [开始追踪*] / [停止]
.el-card 日志流
  ├ 卡头：标题 + hint ............ 右置工具：暂停 / 清空
  ├ .log-viewer（高 500、--panel-soft 底、内部滚动）
  │   └ DynamicScroller 行：序号(.log-index faint) 节点(ip:port) 模板 内容 + <mark> 关键字
  │       级别配色 .lv-error/.lv-warn/.lv-info/.lv-debug/.lv-muted；hover --brand-50
  └ 统计条：总行数 / 限速丢弃(warn) / 速率
.empty 「点击 开始追踪 查看实时日志」
```

### 要点

- 关键字高亮：`splitHighlight()` 将命中段切为 `<mark>`；支持普通与正则模式，非法正则自动降级。
- 虚拟滚动契约不动：`DynamicScroller` + `min-item-size` + `size-dependencies`。
- 移动端底部导航含「实时」Tab（active：brand-600 字 + brand-50 底 + 顶部 2px 指示条）。

---

## 5. 日志链路追踪 `/trace`（P4）

### 布局

```
.page-head  [日志链路追踪] [sub]
.filter-bar TraceID / 日期 / 客户端 / 日志项 + 正则开关 .... [清空] [追踪*]
.el-card 结果区
  ├ 概要行：状态 pill + 总耗时/跨度数(.mono)
  ├ Tab：时间线 / Span 列表 / …
  ├ 瀑布视图 TraceWaterfallView
  │   ├ 时间轴（--faint mono）
  │   └ Span 行：标签列 140px + 条形（wf-lv-default/--info/--warn/--debug/--error；最长耗时 outline --warn）
  ├ Span 表：#(首个错误 wf-err 脉冲) 时间戳(mono) 级别(el-tag) 节点 服务(.wf-svc) 线程 摘要 操作
  └ 上下文弹窗：.wf-log 深色面板（--ink 底），中间参考行 .wf-row-ref，其余按 .lv-* 着色
.empty 「未找到链路，重新检索」
```

### 要点

- 条形语义色与文本级别色分离：图形用 `--brand-*` / `--warn` / `--danger`；文本用 `.lv-*`。
- 横向滚动收敛在组件内部（`overflow-x-auto` + 固定 800px 画布），页面不横滚。

---

## 6. 验收清单

- [ ] 各页页头 / 筛选条 / 卡片 / pill / 空态符合规格。
- [ ] 级别与状态配色全站一致（同一语义一种色）。
- [ ] 表格无横向滚动穿透页面；数字列右对齐、tabular-nums。
- [ ] `/conversation` 为默认首页；Ctrl/⌘+K 打开全局搜索。
- [ ] `/tail` 关键字高亮、`/trace` 瀑布与上下文弹窗正常。
