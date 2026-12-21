# Ydsz Trace · 设计规格（design-spec）

> 版本：V2「暖阳工作台」（2026-12-21 定稿并全量实施）
> 设计基线参考：`D:\Code\open\ydsz-receipt`（其 `docs/design-spec/` 与 `docs/design-v2/`）
> 落地位置：`logv/src/style.css`（令牌 + 全局组件类）、`logv/tailwind.config.js`（brand 色阶）、`logv/src/views/*`、`logv/src/components/*`
> 约束：仅浅色主题；界面颜色只允许引用 CSS 变量或 Tailwind `brand-*` 类，禁止新增硬编码 hex。

## 文档导航

| 文档 | 覆盖范围 |
|---|---|
| [stage1-tokens-and-shell.md](stage1-tokens-and-shell.md) | 设计令牌（色彩/字体/形状/动效）+ 应用外壳 + 基础组件规格 |
| [stage2-log-analysis-pages.md](stage2-log-analysis-pages.md) | 日志分析域：驾驶舱 / 对话工作台 / 历史检索 / 实时追踪 / 链路追踪 |
| [stage3-ops-config-pages.md](stage3-ops-config-pages.md) | 监控运维与系统配置：智能预警 / 任务归档 / 节点 / 采集路径 / 模型能力 |
| [stage4-login-page.md](stage4-login-page.md) | 未登录独立布局（品牌区 + 表单卡） |
| [viewport-and-responsive.md](viewport-and-responsive.md) | 断点矩阵、滚动容器归属、移动端框架（对应 receipt 的 window-chrome） |

> 另见 [../ydsz-trace-UI设计规范V2.md](../ydsz-trace-UI设计规范V2.md)：实施期总纲（含 P1–P6 页面模板索引），本目录是其结构化展开。

## 页面地图

| 路由 | 页面 | 模板类别 | 规格文档 |
|---|---|---|---|
| `/dashboard` | 日志驾驶舱 | P1 驾驶舱 | stage2 §1 |
| `/conversation` | 日志检索助手（默认首页） | P2 对话工作台 | stage2 §2 |
| `/logs` | 历史日志检索 | P3 检索工作台 | stage2 §3 |
| `/tail` | 实时日志追踪 | P3 实时流 | stage2 §4 |
| `/trace` | 日志链路追踪 | P4 可视化详情 | stage2 §5 |
| `/alerts` | 智能日志预警 | P5 标准列表（双 Tab） | stage3 §1 |
| `/tasks` | 检索任务归档 | P5 标准列表 | stage3 §2 |
| `/clients` | 日志节点配置 | P5 标准列表 | stage3 §3 |
| `/items` | 采集路径配置 | P5 标准列表 | stage3 §4 |
| `/model-capability` | 模型能力配置 | P6 配置 | stage3 §5 |
| `/login` | 登录 | 独立布局 | stage4 |

## 设计原则

1. **单一取色来源**：颜色只走 `style.css :root` 变量；语义固定（ok/warn/danger/info/violet），同一语义全站一种配色。
2. **暖红一域**：主色 `#E8452C`；不引入 receipt 管理域靛蓝（trace 无双域切换需求）。正文级红色文字用 `--brand-600`（对比度约 4.7:1），`--brand-500` 用于按钮 / 选中态 / 图形。
3. **主按钮唯一**：每屏主操作只有一个 primary；其余为次按钮或文字链 `.t-act`。
4. **数字规范化**：数值 `tabular-nums`，表格数字列 `.num` 右对齐；单号 / IP / 时间戳 `.mono`。
5. **卡片即白底**：卡片 1px `--line` 描边 + 14px 圆角 + 轻阴影；禁止卡片套卡片。
6. **信息分层**：页头标题 22px + 副标题 13px `--muted`；原「卡片顶部大段灰字说明」收敛为副标题 / `hint` / `.notice`。

## 验证

```bash
cd logv && npm run build      # 构建
cd logv && npm run lint:check # ESLint
cd logv && npm run test       # vitest（19 文件 / 113 用例）
```
