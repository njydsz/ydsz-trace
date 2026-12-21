# MCP Server for Ydsz Trace

将 ydsz-trace 的日志检索、模板统计、上下文回溯、链路追踪、NL2DSL、语义检索、异常事件与根因推理暴露为 MCP 标准工具。

## 安装

```bash
cd mcp && go build -o ydsz-mcp
```

## 工具集（10 个）

| 工具名称 | 说明 |
|---------|------|
| `search_logs` | 按条件搜索日志（关键词、正则、级别、时间范围、布尔查询），返回分页命中与模板聚类 |
| `agg_stats` | 获取模式统计聚合数据（模板趋势 / 异常时间线 / 服务健康度） |
| `get_context` | 上下文回溯：按参考时间或参考行向前后读取上下文 |
| `get_trace` | 按 TraceID 跨节点检索调用链片段 |
| `nl2dsl_parse` | 自然语言转结构化 DSL 检索参数 |
| `semantic_search` | 语义检索（模板 / 样本向量余弦相似度），L2 不可用时自动降级并标记 `degraded` |
| `get_anomalies` | 异常事件时间线（突增 / 新增 / 消失） |
| `list_templates` | 时间窗内命中次数最高的模板排行（数据源 `GET /logs/patterns/top`） |
| `diff_time_window` | 对比两个时间窗的模板命中量，输出新增 / 消失 / 涨跌幅 |
| `reason_incident` | ReAct 根因推理，输出假设 / 验证 / 结论三段式报告与证据引用 |

## 通信协议

- **stdio 模式**（默认，TTY 环境）：JSON-RPC 2.0 over stdio，供 IDE（Cursor / Claude Code）集成；本地进程，无需令牌。
- **HTTP 模式**（非 TTY 或 `MCP_FORCE_HTTP=1`）：监听 `POST /mcp`、`GET /mcp/tools`、`GET /health`。

### HTTP 鉴权（V2.1-05）

HTTP 模式默认**必须**配置服务令牌，否则拒绝启动：

| 环境变量 | 默认值 | 说明 |
|---------|--------|------|
| `YDSZ_MCP_TOKEN` | 空 | 与 logs 服务端共享的访问令牌；HTTP 模式必填（`YDSZ_MCP_ALLOW_INSECURE=1` 可显式关闭，仅限本地调试） |
| `YDSZ_MCP_ALLOW_INSECURE` | 空 | 设为 `1` 允许无鉴权 HTTP 启动（不安全，仅本地） |

请求需携带 `X-MCP-Token: <token>` 或 `Authorization: Bearer <token>`。后端 `authBlockMiddleware` 校验同一 `YDSZ_MCP_TOKEN` 后注入中继身份；**该令牌等价管理员权限**，请使用强随机值并仅在受信网络使用。

## 配置

| 环境变量 | 默认值 | 说明 |
|---------|--------|------|
| `YDSZ_API_BASE` | `http://127.0.0.1:2021` | ydsz-trace logs 服务地址 |
| `YDSZ_MCP_PORT` | `2022` | HTTP 模式监听端口 |
| `MCP_FORCE_HTTP` | 空 | 非空时强制 HTTP 模式 |
| `MCP_FORCE_STDIO` | 空 | 非空时强制 stdio 模式 |

## 使用示例

### stdio 模式（IDE 集成）

```
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_logs","arguments":{"item":1,"date":"20260101","key":"ERROR"}}}
```

### HTTP 模式（开发调试）

```bash
export YDSZ_API_BASE=http://localhost:2021
export YDSZ_MCP_TOKEN=please-change-me
export MCP_FORCE_HTTP=1
./ydsz-mcp

# 列出工具
curl http://localhost:2022/mcp/tools -H "X-MCP-Token: please-change-me"

# 调用搜索
curl -X POST http://localhost:2022/mcp \
  -H "Content-Type: application/json" \
  -H "X-MCP-Token: please-change-me" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search_logs","arguments":{"item":1,"date":"20260101","key":"exception"}}}'
```

> logs 服务端需配置相同的 `YDSZ_MCP_TOKEN`，否则中继调用会被判为未登录。
