import http from './http'

// NL2DSL 自然语言转结构化检索参数 API—与后端 /logs/nl2dsl/parse 对齐。

// nl2dslParse 将自然语言查询解析为结构化的日志检索 DSL 参数。
// @param {string} query - 用户自然语言输入
// @param {string} [convId] - 会话 ID；传入后后端启用多轮指代消解（“它/刚才那个”等）
// @returns {Promise<object>} 解析结果 { level, date, startTime, endTime, key, timeRangeDetail, dslConditions, intentType }
export function nl2dslParse(query, convId) {
  const config = { method: 'post', url: '/logs/nl2dsl/parse', data: { query } }
  if (convId) config.params = { convId }
  return http.request(config)
}
