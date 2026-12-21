# Stage 3 · 监控运维与系统配置页面规格

> 已实施（2026-12-21）。落地：`logv/src/views/{Alerts,TaskList,Clients,Items,ModelCapability}.vue`。
> 模板类别：P5 标准列表（§1–§4）/ P6 配置（§5）。

## 0. P5 标准列表骨架（Clients / Items / TaskList / Alerts 共用）

```
.page-head  [标题] [sub] .................. [主操作*]（如「新增规则」「新增节点」）
.filter-bar 搜索 / 状态 / 日期等条件 .... [重置] [查询*]
.batch-bar  选中 N 项（--brand-50 底）批量启用 / 批量停用 / 批量删除（有选中才出现）
.el-card > el-table
  表头：--bg-card-muted 底 + 12px/600；行 hover --brand-50；数字列 .num
  状态：el-tag type=success/info/warning/danger（全局已 pill 化，无描边）
  操作列：.t-act（默认 brand-600 / .g 灰 / .red 危险 / .dis 禁用）
.pagination  el-pagination（右置）
.el-dialog  白卡弹窗（全局圆角 14、头部/底部描边）；表单分区 .sec-t + hint；危险二次确认
.empty 「暂无数据，点击 新增…」
```

- 每页主操作**唯一**；批量操作只作用于选中行且需确认。
- 危险动作一律 `.t-act.red` + `ElMessageBox.confirm`。

---

## 1. 智能日志预警 `/alerts`（P5 · 双 Tab）

### 布局

```
.page-head [智能日志预警] ............ [新增规则*]
.quota 三枚 pill：已启用规则 / 24h 触发 / 24h 失败（绿/amber/red 语义）
.tabs
  ├ 规则 Tab
  │   .filter-bar 搜索 / 状态 .... [重置][查询]
  │   表：规则名 / 级别(tag) / 触发条件(.mono) / 窗口 / 状态(tag success|info) / 操作(编辑·启停·删除)
  │   弹窗分区：基本信息 / 触发条件 / 通知配置
  └ 事件 Tab
      .filter-bar 级别 / 状态 / 时间 .... [查询]
      表：时间(.mono) / 规则 / 级别(tag) / 内容 / 状态 / 操作(详情)
      详情：.kvrow + 内容深色块
```

### 要点

- 「启停」为即时切换（confirm）；「删除」`.t-act.red` + confirm。
- 配额数字 tabular-nums；失败数 > 0 时用 `--danger` 强调。

## 2. 检索任务归档 `/tasks`（P5）

- `.filter-bar`：状态下拉 + 自动刷新开关/提示 + 刷新按钮。
- 表：编号（mono）/ 名称 / 类型 / 状态（tag）/ 进度（.num + 进度条）/ 创建时间（mono）/ 耗时（.num）/ 操作（详情 / 重试·禁用态 / 删除）。
- 详情卡：`.kvrow` + 请求 JSON 深色块（`--ink` 底 + `#E4E7EC` 字）。
- 空态引导「暂无归档任务」；保留分页。

## 3. 日志节点配置 `/clients`（P5）

- 主操作「新增节点」；`.filter-bar` 搜索 + 重置。
- 选中后出现 `.batch-bar`（品牌浅底）：批量启用 / 停用 / 删除。
- 表：名称 / 地址（`ip:port` mono）/ 状态（success|info）/ 最近心跳（mono）/ 版本 / 操作（编辑 · 启停 · 删除）。
- 弹窗分区：基本信息 / 连接参数 / 状态。

## 4. 采集路径配置 `/items`（P5）

- 主操作「新增路径」；筛选：所属节点 + 关键字。
- 表：名称 / 所属节点 / 路径（mono，`show-overflow-tooltip`）/ 状态 / 采集模式 / 操作（编辑 · 启停 · 删除）。
- 弹窗分区：归属与命名 / 路径规则（glob/正则说明 hint）/ 状态。

## 5. 模型能力配置 `/model-capability`（P6 配置）

### 布局

```
.page-head [模型能力配置] [sub] ............ [新增能力*]
.filter-bar 搜索 + 能力分段(对话/嵌入/重排序/全部) + 总数 .... [重置]
白卡表格：提供商 / 模型 / 能力(.cap-tag.cap-chat|.cap-embedding|.cap-rerank|.cap-default)
         上下文(--fs-stat 风格数值) / 状态(pill，点击切换启用) / 连通性(文字态 ok|warn) / 操作(.t-act)
弹窗：字段 label 12px muted；开关/输入跟随全局 EP 样式；分区 .sec-t + hint
```

### 要点

- 能力徽标语义：对话 = `--brand-100/--brand-700`；嵌入 = `--ok-bg/--ok`；重排序 = `--warn-bg/--warn`；其他 = 灰。
- 状态 pill 可点击切换启用/停用（confirm）；连通性失败用 `--warn` 文字。
- 明确「L0/L1/L2 本地推理、云端外发需脱敏」的 hint 文案区。

---

## 6. 验收清单

- [ ] 四张 P5 列表：页头 / 筛选条 / 表格 / 分页 / 弹窗结构一致，主操作唯一。
- [ ] 状态 tag 颜色语义正确（success/info/warning/danger），数字列右对齐。
- [ ] 批量操作仅在选中后出现，且有二次确认。
- [ ] 模型能力页徽标/状态/连通性配色符合语义表。
