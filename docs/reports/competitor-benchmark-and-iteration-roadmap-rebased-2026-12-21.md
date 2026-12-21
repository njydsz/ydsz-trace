# 竞品对标 × 最新代码现状 × 版本迭代优化建议（2026-12-21 基线）

> **基线代码**：`git log -1 = 1bf15fad`（2026-11-06），工作区干净；`pkg / logc / logs / mcp` 四模块 `go build ./...` 全绿，`go test ./...` 全绿（无 FAIL）。
> **对标竞品**：[JLog](https://gitee.com/jd-platform-opensource/jlog)（京东零售，Gitee GVP，1.6K Star）｜[TLog](https://gitee.com/dromara/TLog)（dromara，Gitee GVP，3.4K Star）；并参照 Grafana Loki / Vector / OpenTelemetry 等行业主流。
> **本报告定位**：取代 `competitor-benchmark-and-iteration-roadmap-2026-10.md`（10-15）与 `v2.1-iteration-roadmap-rebased-on-current-code.md`（11-03）中已被代码演进推翻的结论，所有结论均附当前代码证据（文件:行号）。

---

## 一、结论先行

1. **主链路已从"底层有、管线空"变为"随启动运行的闭环"**：采集上报 → Drain 解析 → 模板落库 → pattern_stat → 异常检测 → 列式段写入 → 向量写入，全部在 `logs/main.go` 启动时装配运行（`logs/pipeline/pipeline.go:216-325`）。旧报告"写入管线未串联"的判断已失效。
2. **当前主要矛盾是"接线债务 + 少量实质缺陷"**，而不是能力缺失：
   - 列式段**只写不读**（`ReadSegment/QuerySegments` 仅测试调用），且唯一键缺 `template_id`，同小时跨模板互相覆盖（`logs/models/def.go:431`）；
   - HNSW 缓存失效函数 `InvalidateHNSWCache` 定义了但**零调用**，语义检索结果陈旧（`logs/controllers/logs/semantic_search.go:54`）；
   - **部署阻断级 bug**：`logc/Dockerfile:43` 读取 `YDSZ_LOGS_SERVER`，而 compose/K8s 注入的是 `YDSZ_LOG_SERVER`，默认密钥 `ydsz_trace_key` 与服务端 `register_key=change_me_production` 不一致 —— 开箱部署的 logc 必然注册失败。
3. **AI 层是真实现**：ReAct 7 工具 + 步数/Token 硬约束、NL2DSL 规则优先 + LLM 兜底 + 降级、三段式输出/事故简报/案例回流均已落地。剩余问题集中在工程完成度：`pkg/aimodel`（真实 Provider）生产零引用、`model_router` 故障转移未接线、MCP 10 个工具因后端 CSRF/Session 墙**全部不可用**。
4. **采集端是最大短板**：六类数据源已注册，但 tail 链路无位点、spool 无磁盘上限且不回收、多行合并未接线、默认弱密钥，与 JLog 的"内存队列 + 极致压缩 + 硬配额"差距是架构级的。
5. **护城河不变**：轻量单二进制 + 内网私有化 + AI 内建。对标竞品应"学机制、轻形态"，不得为对标引入 ClickHouse / Kafka / JVM 绑定。

---

## 二、竞品核心能力提取

### 2.1 JLog（京东 App 秒级百 G 级日志方案）

| 能力域 | JLog 实现 | 关键数据 |
|--------|----------|---------|
| 采集 | log4j / logback Filter + Appender 拦截出入参与链路日志 | 业务零侵入 |
| 传输 | UDP 直传 Worker（取代 Kafka / FileBeat） | 吞吐 10x ELK |
| 缓冲 | 纯内存队列（8C32G 单机 10 万队列） | 水平扩容抗峰 |
| 存储 | ClickHouse 集群（索引字段入库 + 其余全程压缩） | 磁盘 -70% |
| 索引 | **仅预定义索引字段**，不支持模糊查询 | 秒级百 G |
| 可靠性取舍 | 明确"允许丢日志"，UDP 不等 ACK | 避免重试打爆内存 |
| 配置中心 | etcd 动态推送 | Worker 集群发现 |

**可学**：① 写入与分析解耦（独立队列 + 批量）；② 全程压缩、仅索引透出；③ 内存队列 + 水平扩容抗峰；④ "允许丢失"的工程取舍。
**不可学**：强绑 ClickHouse + etcd + UDP，非通用底座。

### 2.2 TLog（dromara 分布式日志标记追踪）

| 能力域 | TLog 实现 |
|--------|----------|
| 接入方式 | javaagent 无侵入 / 字节码一行 / 配置文件，三种任选；2.0 起统一 starter 支持 Spring Boot 2/3/4 |
| 日志框架 | log4j / log4j2 / logback 自动检测适配 |
| RPC / 网关 | dubbo、dubbox、Spring Cloud、Gateway、Soul |
| HTTP | HttpClient 4/5、OkHttp、RestTemplate、WebClient、Forest |
| 异步上下文 | Spring 线程池自动传播 + Reactor Context 隔离；TimerTask / Quartz / XXL-JOB |
| MQ | Kafka / RabbitMQ header 透传 |
| 协议 | W3C `traceparent` 入站复用 |
| 性能 | 压测损耗 ≈ 0.01% |

**可学**：① 采集端零侵入打标（TraceId+SpanId 自动进每条日志）；② 异步/线程池/MQ 的上下文透传不断链；③ 标签模板自定义表达业务语义。
**不可学**：JVM 字节码增强，与 Go 技术栈不兼容。

### 2.3 行业主流参照（简表）

| 方案 | 定位 | 对本项目的启示 |
|------|------|--------------|
| Grafana Loki | 标签索引 + 对象存储，轻量 | 冷热分层、保留期治理是刚需（我们已有 lifecycle 骨架） |
| Vector | 高性能采集/转换（VRL） | 端侧采样/护栏、压缩传输值得对齐 |
| OpenTelemetry | 标准遥测协议 | OTLP 接入是生态开放必经项（建议 V2.4） |
| ELK / ClickHouse 系 | 重存储、重查询 | 高性能但重，不作为本产品形态 |

---

## 三、当前代码真实状态（2026-12-21 逐项核实）

### 3.1 主写入管线 —— 已实现并随启动运行

- 装配：`logs/main.go:287-302` 构建 embedder/pipeline/spool 并 `Start()`；`pipeline.run()` 立即 `scanAll`（`logs/pipeline/pipeline.go:149-166`）。
- 五阶段齐全：多行合并（`:216`）→ Drain（`:219`）→ `t_log_template`（`:256-263`）→ `pattern_stat`（`:265-274`）→ 异常 `t_anomaly_event`（`:289-313`）→ 列式段（`:315-320`）→ 向量 `t_embedding`（`:322-325`）。
- 原始存储仍是磁盘文件（`item.LogPath+Prefix+YYYYMMDD+Suffix`，`:195`），检索走 logc 读文件。

### 3.2 列式段存储 —— 部分（只写不读 + 实质缺陷）

- 写入：`pipeline.writeSegment`（`:338-429`）→ `SegmentWriter.WriteSegment`（`logs/storage/segment.go:59-90`），gzip BestSpeed（`compressor.go:14`）。
- 读取：`ReadSegment/QuerySegments/DeleteSegmentsBefore` 仅 `segment_test.go` 调用；查询链路不走段。
- **缺陷 1**：`UNIQUE(item_id, client_id, seg_date, seg_hour)` 缺 `template_id`（`logs/models/def.go:431`），而写入按 `(templateHash,hour)` 分桶（`pipeline.go:375`）→ 同小时不同模板互相覆盖。
- **缺陷 2**：DDL 注释写 `zstd`，实现是 gzip，文案失真。

### 3.3 混合检索 / 向量索引 —— 部分

- RRF 已接入语义检索：`buildHybridResults`（`logs/controllers/logs/semantic_search.go:380-442`），BM25 源为模板库 TopPatterns（`:387`）；权重固定 0.5/0.5，不可调（`pkg/search/index.go:206`）。
- `pkg/search.HybridSearch/SearchVector/FuseTwoRoutes` 无生产调用点（死代码）。
- HNSW 已接入但阈值 5000（`semantic_search.go:34`），低于阈值退化 SQL 全表扫描；**`InvalidateHNSWCache` 零调用** → 缓存不失效。
- IVF（`pkg/embedding/ivf_index.go`）无任何调用与测试，死代码。
- sample 级向量**无写入点**（`embedTemplates` 仅写 template），`type=sample` 查询恒空。

### 3.4 NL2DSL / 会话 —— 已实现（规则优先 + LLM 兜底）

- 三级策略：规则置信度 ≥0.5 直用，否则 LLM，再失败回退规则（`nl2dsl_llm.go:101-120`）；LLM 合并 `:204-241`；超时 10s。
- 评测集存在且阈值 0.95（`nl2dsl_eval_test.go:141-145`），但**无 CI 工作流**，门禁只是 `go test` 顺带执行；`Makefile lint` 用 `|| true` 吞错。
- 多轮指代消解：规则补空 + LLM 兜底，窗口 5 轮（`conversation_context.go:30,92-199`）。**但前端 `api/nl2dsl.js:8` 未传 `convId`**，对话工作台多轮实际不生效。

### 3.5 根因 Agent —— 已实现（ReAct 真闭环）

- 循环体 `agent_reasoning.go:127-260`；`maxSteps=8`（`:29`）、`tokenBudget=12000`（`:36`）、工具超时 5s、整体 120s；7 个工具（`:52-71`）。
- 三段式契约 `agent_output.go:37-41`；事故简报生成/落库/Markdown 导出 `incident_report.go:73-122,343-385`；案例回流 `case_feedback.go:64-114` + 推理前召回 `agent_reasoning.go:248-288`。
- **弱点**：证据引用退化为 200 字符截断的 `ResultSummary`（`agent_reasoning.go:234`），`EvidenceSection.LineNo` 从未赋值；5 个证据构造器（`agent_evidence.go:89-194`）无调用点。

### 3.6 LLM 基础设施 —— 分裂状态

- `pkg/aimodel`：四类 Provider 均为真实 HTTP，含超时/指数退避/进程级预算（`client.go:35-37,105-117,166-203`）——**但生产零引用**。
- 实际业务走 `agent_llm.go`，只实现 OpenAI 兼容协议，**无重试、无单调用预算**（grep 无 retry）。
- `model_router.go` 的 `CallWithFallback` 零调用，"自动故障转移"是纸面能力；`agent_llm.go:93-104` 固定取 `list[0]`。

### 3.7 MCP Server —— 能演示、不能生产

- 10 个工具（`mcp/tools.go:205-218`），stdio + HTTP 双模（`main.go:162-190`）。
- **致命**：MCP 侧无鉴权；`callLogsAPI` 不带 cookie/token；后端对 `/logs/*` 强制 CSRF + Session（`logs/routers/router.go:363-386`，`publicPaths` 不含 `/logs/*`）→ 10 个工具全部 401/403。
- 工具缺陷：`get_anomalies/list_templates` 用 GET 却传 body；`diff_time_window` 代理到 `/logs/templates/search`（该路由强制要 `q`）→ 必然 400。README 与实现不符（工具名/数量/端口）。

### 3.8 采集端 logc —— 功能面齐全，生产级不足

- 六类源已注册（`pkg/source/factory.go:10-17`）：file / docker / k8s / journald / syslog / http_push；file 与 http_push 测试充分，docker/k8s/syslog/journald 基本无网络级测试。
- 位点持久化仅覆盖 `Read` 路径（inode+size+offset，30s 落盘）；**`Tail` 与 `agentlink/tailer.go` 完全不持久化游标**，重启即从当下 EOF 继续 → 停机期间增量永久丢失。
- 位点是文件级全局游标：任何一次窄条件 `Read` 都把游标推到文件尾（`pkg/source/file_source.go:198-210`），后续其他条件检索"丢数据"。
- 背压 spool：10000 条、丢最旧（`pkg/spool/queue.go:58`、`agentlink/spool.go:92-97`）；**`Commit` 从不调用 → spool.bin 只增不减**，磁盘无水位。
- 传输：push 模式为 WebSocket + JSON 明文帧，`FlagCompressed` 已定义但恒为 0（`client.go:364-372`）；pull 模式重连循环无 mode 门禁，`ApplyMode("pull")` 断不住（`client.go:145-171`）。
- 多行合并有两套实现（`pkg/source/multiline.go`、`logc/pipeline/parse.go`），**均未接入采集/上报链路**；热下发的 `MultilinePatterns` 只打日志。
- 资源护栏：采样器已接入；内存软阈值降采样；**CPU 阈值是死字段**；磁盘无配额。
- 安全：注册 HMAC-SHA1 + 防重放 ✅，但默认 `vkey=123456`、注册密钥兜底 `"ydsz-trace-register-2026"` 仅告警不阻断；虚拟客户端注册与 WS 握手**明文无签名**；TLS 默认关闭。

### 3.9 部署形态 —— 单二进制保持，但开箱即跑未达成

- `logc/Dockerfile:43` 读 `YDSZ_LOGS_SERVER`，compose/K8s 注入 `YDSZ_LOG_SERVER` → 变量名错位。
- compose 默认 `YDSZ_CLIENT_KEY=ydsz_trace_key`，服务端 `register_key=change_me_production` → 注册必然失败。
- K8s：Secret 占位明文、logc 服务端密钥来源不一致、logs Deployment 未显式 `runmode=prod`（镜像内 conf 为 dev，`enforceProductionSecurity` 被跳过）。
- Docker Compose 与 K8s 结构完整、单二进制 + SPA 托管形态保持。

### 3.10 安全与权限 —— 主干已接线

- JWT HS256 + aud/nbf/exp ✅；RBAC 三级 + **行级访问控制已注册**（`logs/routers/router.go:122`、`middleware/access_control.go:59-123`）——旧报告"未接线"已失效。
- 脱敏 `pkg/mask` 规则齐全，但仅 2 处接线（`logc/controllers/file/file.go:25`、`logs/controllers/logs/search.go:29`），导出 / LLM 上下文 / 对外响应未覆盖。
- 响应风格仍有双轨：RBAC 返回字符串 `"code":"403"`、panic 返回 HTTP 400 + 字符串码；`api.Fail` 以 HTTP 状态承载错误，前端 `payload.code` 分支基本走不到。

### 3.11 前端 —— 交互成型，若干硬伤

- 页面基本完整；虚拟滚动（RecycleScroller / DynamicScroller）、Cmd+K、移动端导航均已落地；深色主题 `theme.init()` 已在 `main.js:20` 调用，但 DashboardInsight / ModelCapability / TraceView / Dashboard 问候条等大量硬编码浅色 → 页面级不跟随。
- 硬伤：`LogTail.vue:367` 在 setup 外调用 `useRoute()` → 运行时报错、"定位 Tail"预填失效；`Alerts.vue:226-227` `items/clients` 声明但从不加载 → 新增规则无法选日志项；`ConversationWorkbench` 切换会话后结构化消息丢失、`resultTotal` 错填 `tokenCount`。
- SSE 封装含 401 跳转与退避 ✅；前端测试覆盖 api/store/composables/部分 views，coverage 报告过期（2026-10-15），E2E 登录用 localStorage 种子而非真实接口。

### 3.12 SDK —— Go/Python 可用，Java 未完成

- Go（8 方法，context/重试/错误处理齐全，测试完整）、Python（标准库零依赖，测试完整）可上生产。
- Java：方法表面一致但**无测试**，README 示例引用的 `SearchRequest/SearchResponse` 类型不存在，且用 `Map<String,Object>` 非强类型。

---

## 四、差距矩阵（对标结论）

| 能力维度 | JLog | TLog | 本项目现状 | 差距判定 |
|---------|------|------|-----------|---------|
| 超大规模写入 | ✅ ClickHouse | ❌ | ⚠️ SQLite 单连接 + 文件存储；段写入已通但未读取 | **架构级**（高吞吐场景缺位） |
| 实时推送抗峰 | ✅ UDP + 内存队列 | — | ⚠️ WebSocket JSON 明文 + 磁盘 spool（丢最旧、不回收） | **架构级** |
| 采集端零侵入打标 | ✅ Filter/Appender | ✅ 字节码 | ❌ 只有查询端 trace 重建，无采集端注入 | **能力缺口** |
| 断点续采/可靠性 | ✅ | — | ⚠️ Read 有位点；Tail 无位点、无 ACK 去重 | **工程级** |
| 多源接入 | ✅ log4j | ✅ 多框架 | ✅ 六类源（4 类弱测试） | 基本持平 |
| 列式压缩存储 | ✅ 全压缩 | ❌ | ⚠️ 有写入、无读取、有覆盖 bug | **接线级** |
| 语义检索 | ❌ | ❌ | ✅ Embedding + BM25 + RRF + HNSW（降级链完整） | **领先** |
| NL 查询 | ❌ | ❌ | ✅ 规则优先 + LLM 兜底 + 评测集 | **领先** |
| 根因 Agent | ❌ | ❌ | ✅ ReAct 7 工具（证据引用偏弱） | **领先** |
| 异常检测 | ❌ | ❌ | ⚠️ Z-score/泊松 + detector 类型映射，未成体系 | 部分 |
| MCP / 开放 API | ❌ | ❌ | ⚠️ 10 工具定义完整但被鉴权墙挡住 | **领先但未打通** |
| 多语言 SDK | ❌ | ❌ | ⚠️ Go/Python 可用、Java 未完成 | 部分 |
| 私有化/单二进制 | ✅ | ✅ | ✅ Go 单文件 + SQLite | 持平略优 |
| 前端工作台 | ⚠️ 简陋 | ❌ | ✅ 对话式 + 多视图（深色半失效） | **领先** |

**一句话**：JLog 赢在写入工程，TLog 赢在采集端打标；我们的领先项（AI 三层、前端、单二进制）多数处于"已实现、未完全接通"状态，短板集中在采集可靠性与工程收尾。

---

## 五、可落地迭代建议（按批次）

> 每项含：目标 / 涉及位置 / 验收口径 / 工作量（人日）。优先级 P0=阻断交付或数据正确性，P1=主干能力，P2=增值。

### 批次 A：V2.1 收尾 —— 修复与接线（约 20 人日，2 周）

| # | 任务 | 涉及位置 | 验收口径 | 人日 |
|---|------|---------|---------|------|
| A1 **(P0)** | **修复部署阻断**：Dockerfile 环境变量名对齐 `YDSZ_LOG_SERVER`；统一 compose/K8s 的 `CLIENT_KEY` 与服务端 `REGISTER_KEY`；K8s 显式 `runmode=prod` + Secret 由外部注入 | `logc/Dockerfile:43`、`docker-compose.yml:32`、`deploy/k8s/logc-daemonset.yaml:33`、`deploy/k8s/logs-deployment.yaml` | `docker compose up` 与 `kubectl apply` 后 logc 注册成功、心跳正常、服务端生产加固生效 | 1 |
| A2 **(P0)** | **修复段存储正确性**：唯一键加入 `template_id`（或改为段内聚合并读时合并）；DDL 注释 zstd→gzip 对齐；段读取接入查询路径（至少提供"按段读取"选项） | `logs/models/def.go:431`、`logs/pipeline/pipeline.go:375`、`logs/storage/segment.go` | 同小时多模板段共存不覆盖；段读取有生产调用 | 2 |
| A3 **(P0)** | **打通 L2 embedding**：embedder 可配置（Ollama/OpenAI/关闭），无后端时明确降级提示；补 `InvalidateHNSWCache()` 调用；补 sample 级向量写入；下掉"仅 template"限制或明确告知 | `logs/main.go:123-141`、`semantic_search.go:54,300-335`、`pipeline.go:555-582` | 有 Ollama 时可写可查；无时检索不报错且有前端降级标识；新模板写入后 HNSW 结果不陈旧 | 3 |
| A4 **(P0)** | **前端硬伤修复**：`useRoute` 移入 setup；Alerts 加载 items/clients；对话工作台传递 `convId` 启用多轮；切换会话恢复结构化消息 | `LogTail.vue:365-378`、`Alerts.vue:226-227,454-459`、`api/nl2dsl.js:8`、`ConversationWorkbench.vue:607-619` | 定位 Tail 预填生效；新增告警可选日志项；连续三轮追问上下文正确 | 2 |
| A5 **(P1)** | **MCP 可生产性**：增加令牌/mTLS 鉴权（或经后端登录态桥接）；修复 `get_anomalies/list_templates` 的 GET 参数与 `diff_time_window` 端点；审计落库；README 对齐实现 | `mcp/tools.go:152-184`、`mcp/main.go:252-273` | 鉴权后 10 个工具全部可调通；未知工具返回正确错误码 | 3 |
| A6 **(P1)** | **LLM 调用健壮性**：`agent_llm` 接入重试 + 单调用预算（复用 `pkg/aimodel` 或将 aimodel 真正接线）；`model_router.CallWithFallback` 接入 Agent/NL2DSL，启用降级链 | `agent_llm.go:133-199`、`model_router.go:136-163`、`pkg/aimodel/client.go` | 主模型故障时自动切备用；单调用超预算被拦截 | 2 |
| A7 **(P1)** | **证据可追溯**：工具结果完整持久化（或落段），`LineNo` 真正赋值，启用 5 个证据构造器，去除 200 字符截断 | `agent_reasoning.go:234`、`agent_output.go:61`、`agent_evidence.go:89-194` | 三段式每条证据可点击回原文对应行 | 2 |
| A8 **(P1)** | **采集可靠性quick win**：spool 定期 `Commit` 截断 + 磁盘水位告警；tail 位点持久化（至少保证重启后从上次位置续采）；修复 pull 模式断连失效 | `agentlink/spool.go`、`pkg/spool/queue.go:314-335`、`file_source.go:393-458`、`agentlink/client.go:145-171` | spool 文件不再单调增长；tail 重启续采；pull 模式可真正断开 | 3 |
| A9 **(P1)** | **响应/安全收尾**：统一数字业务码与 HTTP 语义；panic 中间件规范；mask 扩展到导出与 LLM 上下文； RBAC/panic 去掉字符串码 | `pkg/api/response.go`、`pkg/middleware/trace.go:61-64`、`pkg/auth/rbac.go:112`、`pkg/mask/mask.go` | 全仓无字符串码比较；导出/AI 上下文脱敏生效 | 1.5 |
| A10 **(P2)** | **清理与门禁**：删除 `pkg/agent` 空目录、IVFIndex、未接线的 HybridSearch（或接线）；GitHub Actions 跑 lint+test+NL2DSL 评测（阈值 0.95）；`Makefile lint` 去掉 `\|\| true` | `pkg/agent/`、`pkg/embedding/ivf_index.go`、`pkg/search/index.go`、`Makefile`、`.github/workflows/` | CI 全绿才允许合并；评测 <0.95 阻断 | 1.5 |

**小计 ≈ 21 人日**

### 批次 B：V2.2 主动洞察（约 45 人日，5 周）

| # | 任务 | 说明 | 验收 | 人日 |
|---|------|------|------|------|
| B1 | **异常检测升级** | `pkg/stats` 补 EWMA、周期基线（日/周同比）、突变与消失模式；接入 detector 类型映射 | 故障演练召回 ≥80% | 8 |
| B2 | **抑制与反馈闭环** | 同源合并、静默窗口、维护期抑制、误报标记→阈值自调整 | 单次故障 ≤3 条独立告警；标记后 24h 同类不再报 | 5 |
| B3 | **异常时间线下钻** | 直方图标注异常点、点击下钻原文；修复 AnomalyTimeline "加载更多"翻页 | 时间线与聚合图联动 | 4 |
| B4 | **告警渠道验证** | 钉钉/企微/飞书/邮件/Webhook 实际投递与模板自定义 | 三渠道各通一条测试告警 | 4 |
| B5 | **采集可靠性（深）** | tail 全链路位点 + ACK 去重（at-least-once 去重）；多行合并接线并应用热下发规则；采集帧启用压缩 | 杀进程重启零重复零丢失；Java 堆栈合并准确率 ≥99% | 8 |
| B6 | **生命周期自动化** | `lifecycle.ApplyLifecycle` 接入定时调度；修复 body `dryRun` 失效；冷热分层统计 | 到期自动降级，可预览影响 | 4 |
| B7 | **深色主题完成** | 清理硬编码浅色；AIStatusPanel 权限适配（非 admin 可见只读摘要） | 375px–4K 全主题一致 | 3 |
| B8 | **噪音排行/新增模板** | 噪音评分、新增模板检测与提醒 | 排行榜 + 新增标记可用 | 3 |
| B9 | **测试补齐** | docker/k8s/syslog/journald 网络级测试；Go 覆盖率 ≥75%；前端关键视图 spec 补齐 | CI 覆盖率门禁 | 6 |

**小计 ≈ 45 人日**

### 批次 C：V2.3 诊断 Agent 深化（约 40 人日，6 周）

| # | 任务 | 说明 | 验收 | 人日 |
|---|------|------|------|------|
| C1 | **采集端 TraceId 能力（对标 TLog）** | Go SDK/中间件：`context.Context` 携带 traceId，跨 goroutine / HTTP / MQ 透传；W3C/B3/SkyWalking 多格式识别 | 识别率 ≥90%，跨 10 服务链路 3s 渲染 | 8 |
| C2 | **变更关联** | 接入发布/配置/扩缩容事件，作为根因推理强证据加权 | 变更窗与异常窗自动对齐 | 4 |
| C3 | **Agent 体验收尾** | 解释卡后端契约、多轮指代增强、事故简报模板与导出、案例库召回质量（从 LIKE 升级为向量检索） | 三轮追问正确；简报人工修改 ≤20% | 6 |
| C4 | **查询下推** | 过滤条件下推 Agent 本地索引，跨节点只回传聚合 | 50 节点传输量降 ≥60% | 6 |
| C5 | **语义检索增强** | 混合权重可调、索引在线重建、sample 级检索 | Top10 命中 ≥85% | 5 |
| C6 | **根因评测体系** | 30 例复盘集 + 自动评测；Prompt A/B | 根因命中 ≥60% | 6 |
| C7 | **可观测性** | Token/成本/延迟指标、模型调用看板 | 用量仪表盘可用 | 5 |

**小计 ≈ 40 人日**

### 批次 D：V2.4 生态开放（约 30 人日，4 周）

| # | 任务 | 说明 | 验收 | 人日 |
|---|------|------|------|------|
| D1 | **MCP 扩展** | 工具覆盖全部能力域 + 细粒度工具集；与 A5 鉴权配套 | IDE 客户端直连可用 | 4 |
| D2 | **SDK 完善** | Java 补测试与强类型；三语言统一代码生成 | 三语言 demo 跑通 | 6 |
| D3 | **OpenAPI 3.0** | swaggo 注解 + CI 生成 | 文档完整度 100% | 3 |
| D4 | **OTLP 接入** | 新增 OTLP receiver，对齐行业标准 | 主流 Agent 可上报 | 6 |
| D5 | **数据生命周期治理** | 热/温/冷三级 + 保留期 + 导出合规 | 到期自动降级、可审计 | 5 |
| D6 | **小屏/大屏适配** | 关键视图响应式收尾 | 375px 无横向滚动 | 4 |
| D7 | **多租户/配额** | 多用户行级权限深化 + Token 配额拦截 | 配额超限可观测可拦截 | 2 |

**小计 ≈ 30 人日**

---

## 六、从竞品借鉴的设计原则（学机制、轻形态）

1. **写入与分析解耦**（来自 JLog）：写入路径独立 goroutine + channel/ring buffer，分析查询走只读副本或列式段；绝不因查询阻塞写入。落地载体：已有 `t_log_segment` + spool，不引入 Kafka/ClickHouse。
2. **全程压缩、仅索引透出**（来自 JLog）：段存储 gzip→可升级 zstd；推送帧启用 `FlagCompressed`（已定义未用）。
3. **内存队列 + 水平扩容抗峰**（来自 JLog）：logc 端 ring buffer + spool 双层缓冲，修好磁盘水位即可接近。
4. **采集端零侵入打标**（来自 TLog）：用 Go `context.Context` + 中间件实现 traceId 注入与透传，替代字节码增强；异步 goroutine/channel 不丢上下文。
5. **明确可靠性语义**（来自 JLog/TLog）：日志允许丢失但**不能重复计数**——ACK 驱动去重、位点持久化，杜绝故障期重复放大。

**明确不做**：引入 JVM 生态、ClickHouse/etcd/Kafka 等重型依赖、为对标牺牲单二进制形态。

---

## 七、风险与对策

| 风险 | 概率 | 对策 |
|------|------|------|
| 部署阻断问题导致演示/交付失败 | 高（已确认） | 批次 A1 立即修复，补 `docker compose up` 冒烟脚本进 CI |
| 段存储覆盖 bug 造成统计数据静默错误 | 高（已确认） | A2 修复唯一键；上线前用多模板同小时用例回归 |
| MCP 对外承诺无法兑现 | 高（已确认） | A5 先做最小可用（鉴权 + 修工具），再扩工具集 |
| L2 长期降级使语义检索承诺落空 | 中 | A3 提为最高优先级；无 Ollama 环境也要有明确降级 UI |
| Agent 证据不可追溯削弱可信度 | 中 | A7 完整结果持久化 + 行号；评测集纳入 CI |
| 采集端重复/丢失在故障演练中暴露 | 中 | B5 补 ACK 去重 + 端到端"不丢不重"测试 |
| 团队人力不足以并行全部批次 | 中 | 严格按 A→B→C→D 顺序；A 批 2 周完成后再评估 |
| 竞品快速叠加 AI 能力 | 低 | 本项目 AI 三层已领先，重点是接通而非追赶 |

---

## 八、与既有报告的差异（为什么需要重新基线）

| 旧结论（10-15 / 11-03） | 当前实际（已核实） |
|---|---|
| "L0-L3 写入管线未串联" | 已串联并随启动运行（`pipeline.go:216-325`） |
| "列式段从未被生产写入" | 已有写入（`pipeline.go:319`），但只写不读 |
| "MCP 骨架已建、可直连" | 工具 10 个，但无鉴权且被后端 CSRF/Session 全盘拦截 |
| "行级 RBAC 完全未接线" | 已注册并生效（`router.go:122`） |
| "深色主题 init 从未调用" | 已在 `main.js:20` 调用，页面级硬编码待清理 |
| "pkg/aimodel 是纯 stub" | 已是真实 HTTP Provider（但仍生产零引用） |
| "根因 Agent 完全空白" | ReAct 7 工具 + 约束 + 降级已实现 |
| — | **新增风险**：部署环境变量错位、段唯一键覆盖、HNSW 缓存不失效、spool 不回收 |

---

## 九、一句话总结

**项目已越过"要不要做 AI"的阶段，进入"把既有能力接通并修正确"的收尾期。** 下一版本的最高杠杆不是新增功能，而是：修好部署与段存储两个 P0 正确性问题、打通 L2/MCP/多轮三个"最后一公里"、补齐采集可靠性；随后再按 B→C→D 顺序推进主动洞察、诊断 Agent 与生态开放。对标 JLog/TLog 应学其机制（写入解耦、零侵入打标、明确可靠性语义），而非其重量。

---

## 十、实施记录（2026-12-21 执行）

批次 A（V2.1 收尾）与额外 B6 已全部落地并通过验证。

| 项 | 落地内容 | 关键文件 |
|----|---------|---------|
| A1 | Dockerfile 环境变量名对齐 `YDSZ_LOG_SERVER`；compose/K8s 显式共享 `YDSZ_REGISTER_KEY` | `logc/Dockerfile`、`docker-compose.yml`、`deploy/k8s/*.yaml` |
| A2 | 段唯一键升级为含 `template_id` + 旧库事务迁移；新增解码器与 `GET /logs/segments/read`；编解码统一收口 storage | `logs/models/def.go`、`logs/storage/segment.go`、`logs/controllers/logs/segment.go` |
| A3 | embedding 支持 `none/off` 显式关闭；写成功后回调 `InvalidateHNSWCache`；补样本级向量；前端降级提示 | `pkg/embedding/config.go`、`logs/pipeline/pipeline.go`、`logs/main.go`、`LogSearch.vue` |
| A4 | LogTail `useRoute` 移入 setup + 复制对象修复；Alerts 加载 items/clients；会话传 `convId` 启用多轮 + meta 持久化恢复结构化消息 | `LogTail.vue`、`Alerts.vue`、`ConversationWorkbench.vue`、`api/nl2dsl.js`、`models/conversation.go` |
| A5 | MCP 服务令牌鉴权（HTTP 强制、可显式不安全）；后端中继身份注入；修复 GET/body 与 `diff_time_window` 端点；README 重写 | `mcp/main.go`、`mcp/tools.go`、`mcp/README.md`、`logs/routers/router.go` |
| A6 | LLM 调用指数退避重试 + 单调用输出上限；接入 ModelRouter 降级链 | `logs/controllers/logs/agent_llm.go` |
| A7 | 工具完整结果落记录（32KB）；证据按形态分派 5 个构造器；search/context 证据带行号；移除会被覆盖的 attach | `agent_output.go`、`agent_evidence.go`、`agent_reasoning.go` |
| A8 | spool 新增 Compact 与磁盘水位治理（默认 512MB）；Tailer 位点持久化断点续采；pull 模式重连门禁；源初始化顺序修复 | `pkg/spool/queue.go`、`logc/agentlink/{spool,tailer,tailer_offset,client}.go`、`logc/main.go` |
| A9 | RBAC/panic 响应码数字化与字段统一；Agent 观察与简报导出统一脱敏 | `pkg/auth/rbac.go`、`pkg/middleware/trace.go`、`agent_reasoning.go`、`incident_report.go`、`api/http.js` |
| A10 | 删除 IVF 死代码；MCP 编码错误显式处理；Makefile lint 去 `\|\| true` 且纳入 mcp；新增 `.github/workflows/ci.yml` | `pkg/embedding/`、`mcp/*`、`Makefile`、`.github/workflows/ci.yml` |
| B6（额外） | lifecycle `dryRun` body/query 优先级修复；新增可选自动调度（`YDSZ_LIFECYCLE_AUTO=1`） | `logs/controllers/admin/lifecycle.go`、`logs/main.go` |

**验证结果**：`pkg/logc/logs/mcp` 四模块 `go build` / `go vet` / `go test -race ./...` 全部通过；前端 `npm run lint`、`vitest`（20 文件 / 121 用例）、`npm run build` 全部通过。

**遗留（批次 B/C/D 功能型工作，未在本轮"修复"范围）**：异常算法升级（EWMA/周期基线）与反馈闭环深化、告警渠道实测、深色主题硬编码清理、噪音排行前端、采集源网络级测试、TraceID 采集端 SDK、查询下推、OTLP 接入、Java SDK 测试等。另：`pkg/agent/` 为空目录（无代码），按删除规范未擅自删除，可人工清理。
