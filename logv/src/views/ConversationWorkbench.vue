<template>
  <div class="chat-layout">
    <!-- 会话列表侧边栏（非移动端显示） -->
    <aside v-if="!isMobile" class="conversation-sidebar flex-shrink-0" data-testid="conversation-sidebar">
      <div class="sidebar-header">
        <el-button type="primary" size="small" :icon="Plus" class="w-full" data-testid="conversation-new-btn" @click="handleNewConversation">
          新会话
        </el-button>
      </div>
      <div class="sidebar-list overflow-y-auto" data-testid="conversation-list">
        <div
          v-for="conv in conversations"
          :key="conv.convId"
          class="conversation-item"
          :class="{ active: conv.convId === currentConvId }"
          data-testid="conversation-item"
          @click="switchConversation(conv.convId)"
        >
          <div class="conv-title">{{ conv.title || '未命名会话' }}</div>
          <div class="conv-meta">
            <span>{{ conv.roleCount || 0 }} 轮</span>
            <span class="conv-time">{{ formatConvTime(conv.updatedTime) }}</span>
          </div>
        </div>
        <div v-if="conversations.length === 0 && !convLoading" class="empty">暂无历史会话</div>
      </div>
    </aside>

    <!-- 对话主区 -->
    <div class="chat-main flex flex-col flex-1 min-w-0">
      <!-- 顶部说明：副标题 -->
      <div class="wb-head">
        <div class="col-ico wb-logo">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M21 15a2 2 0 01-2 2H7l-4 4V5a2 2 0 012-2h14a2 2 0 012 2z"/>
          </svg>
        </div>
        <div class="wb-head-t">
          <h1>日志检索助手</h1>
          <p class="sub">用自然语言描述你想查什么，AI 自动转换为检索条件并分析日志</p>
        </div>
        <div class="wb-head-r">
          <button class="t-act" @click="handleNewConversation">新建会话</button>
        </div>
      </div>

      <!-- 对话区 -->
      <div
        ref="chatContainerRef"
        :class="[
          'flex-1 overflow-y-auto chat-scroll',
          isMobile ? 'pb-safe-bottom' : ''
        ]"
      >
        <!-- 欢迎界面 -->
        <div v-if="messages.length === 0" class="welcome-screen">
          <div class="welcome-content text-center" data-testid="conversation-welcome">
            <h2 class="welcome-title" data-testid="conversation-welcome-title">你好！我是日志检索助手</h2>
            <p class="welcome-desc mt-2" data-testid="conversation-welcome-desc">你可以用自然语言描述你想查什么</p>
            <div class="welcome-examples mt-5 flex flex-wrap justify-center gap-2">
              <button class="example-tag cursor-pointer" @click="handleExampleClick('今天有哪些 ERROR？')">"今天有哪些 ERROR？"</button>
              <button class="example-tag cursor-pointer" @click="handleExampleClick('近 1 小时 WARN 日志')">"近 1 小时 WARN 日志"</button>
              <button class="example-tag cursor-pointer" @click="handleExampleClick('查一下 500 错误')">"查一下 500 错误"</button>
            </div>
          </div>
        </div>

        <!-- 消息列表：14px 留白节奏 -->
        <div v-else class="msg-list">
          <ChatMessage
            v-for="msg in messages"
            :key="msg.id"
            :role="msg.role"
            :type="msg.type"
            :content="msg.content"
            :timestamp="msg.timestamp"
            :error-title="msg.errorTitle"
            :error-detail="msg.errorDetail"
          >
            <template #chart>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 mt-2">
                <QueryResultCard
                  title="命中行数"
                  :count="msg.resultTotal"
                  :subtitle="msg.timeRangeDetail"
                  :details="msg.truncated ? '结果已达上限，建议缩小范围' : ''"
                />
              </div>
              <!-- 命中行预览：深色代码块 -->
              <div v-if="msg.rows && msg.rows.length > 0" class="code-block mt-3">
                <div
                  v-for="(row, i) in msg.rows.slice(0, 10)"
                  :key="i"
                  class="code-line"
                >
                  <span class="ln">{{ i + 1 }}</span>
                  <span class="lc">{{ typeof row === 'string' ? row : row.line || row.content || JSON.stringify(row) }}</span>
                </div>
                <p v-if="msg.rows.length > 10" class="code-more">
                  仅展示前 10 行，共 {{ msg.rows.length }} 行
                </p>
              </div>
            </template>

            <template #fallback>
              <button
                v-if="msg.fallbackQuery"
                class="fallback-btn"
                @click="handleFallbackSearch(msg.fallbackQuery)"
              >
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
                </svg>
                尝试关键词检索: "{{ msg.fallbackQuery }}"
              </button>
            </template>

            <template #footer>
              <ExplanationCard
                v-if="msg.role === 'assistant' && msg.explanation"
                :user-intent="msg.explanation.userIntent"
                :dsl-conditions="msg.explanation.dslConditions"
                :match-count="msg.explanation.matchCount"
              />
            </template>
          </ChatMessage>
        </div>

        <!-- 根因分析三段式结果 -->
        <div v-if="reasonResult" class="reason-wrap">
          <div class="reason-card">
            <div class="reason-head">
              <span class="rc-title">根因分析结果</span>
              <el-tag v-if="reasonResult.degraded" size="small" type="warning">降级模式</el-tag>
              <el-tag v-else size="small" type="success">{{ reasonResult.modelName || 'LLM' }}</el-tag>
              <span class="reason-steps num">共 {{ reasonResult.steps }} 步</span>
            </div>

            <!-- 假设 -->
            <div class="mb-4">
              <h4 class="sec-lab">一、根因假设</h4>
              <div v-for="h in (reasonResult.hypotheses || [])" :key="h.index" class="hypo">
                <span class="idx num">{{ h.index }}</span>
                <div class="flex-1 min-w-0">
                  <p class="st">{{ h.statement }}</p>
                  <span class="cf num">置信度 {{ (h.confidence * 100).toFixed(0) }}%</span>
                </div>
              </div>
            </div>

            <!-- 证据 -->
            <div v-if="(reasonResult.evidence || []).length > 0" class="mb-4">
              <h4 class="sec-lab">二、验证证据</h4>
              <div class="space-y-2 max-h-64 overflow-y-auto">
                <div v-for="(e, i) in (reasonResult.evidence || [])" :key="i" class="ev">
                  <div class="ev-head">
                    <code class="ev-hash mono">{{ e.templateHash }}</code>
                    <span class="ev-meta num">命中 {{ e.count }} 次</span>
                    <span v-if="e.lineNo" class="ev-meta num">行号 {{ e.lineNo }}</span>
                    <el-tag size="small" type="info" effect="plain" class="ev-src">{{ e.source }}</el-tag>
                  </div>
                  <p class="ev-line mono">{{ e.sampleLine }}</p>
                </div>
              </div>
            </div>

            <!-- 结论 -->
            <div>
              <h4 class="sec-lab">三、根因结论</h4>
              <p class="st mb-2">{{ reasonResult.conclusion?.rootCause }}</p>
              <div v-if="(reasonResult.conclusion?.suggestions || []).length > 0" class="mt-3">
                <p class="sugg-t">修复建议：</p>
                <ul class="list-disc list-inside space-y-1 sugg">
                  <li v-for="(s, i) in (reasonResult.conclusion?.suggestions || [])" :key="i">{{ s }}</li>
                </ul>
              </div>
              <div class="mt-3 flex items-center gap-2">
                <span class="conf-lab">整体置信度:</span>
                <el-progress :percentage="Math.round((reasonResult.conclusion?.confidence || 0) * 100)" :stroke-width="6" style="width: 160px" />
              </div>
            </div>
          </div>
        </div>

        <!-- 加载指示器 -->
        <div v-if="loading" class="typing-wrap">
          <div class="typing-indicator flex items-center gap-1.5">
            <span class="dot dot-1" />
            <span class="dot dot-2" />
            <span class="dot dot-3" />
            <span class="typing-text ml-2">正在分析</span>
          </div>
        </div>
      </div>

      <!-- 输入区 -->
      <div
        :class="[
          'chat-input-area',
          isMobile ? 'sticky bottom-16 pb-4' : ''
        ]"
      >
        <!-- 日志项选择器 -->
        <div class="wb-tools">
          <span class="lab">日志项:</span>
          <el-select
            v-model="selectedItemId"
            placeholder="选择日志项（可选）"
            size="small"
            clearable
            style="width: 240px"
            :loading="itemsLoading"
          >
            <el-option
              v-for="it in items"
              :key="it.id"
              :label="it.itemName"
              :value="it.id"
            />
          </el-select>
          <!-- 根因分析模式切换 -->
          <div class="flex items-center gap-1 ml-auto">
            <span class="lab">模式:</span>
            <el-radio-group v-model="reasoningMode" size="small">
              <el-radio-button label="normal">普通对话</el-radio-button>
              <el-radio-button label="reason">根因分析</el-radio-button>
            </el-radio-group>
          </div>
        </div>
        <div class="input-wrapper">
          <textarea
            ref="textareaRef"
            v-model="inputText"
            :rows="textareaRows"
            placeholder="输入检索问题，Enter 发送，Shift+Enter 换行"
            class="chat-textarea"
            data-testid="conversation-input"
            @input="autoResize"
            @keydown="handleKeyDown"
          />
          <button
            class="send-btn"
            :disabled="!inputText.trim() || loading"
            data-testid="conversation-send"
            @click="handleSend"
          >
            <svg v-if="!loading" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/>
            </svg>
            <svg v-else class="animate-spin h-4 w-4" viewBox="0 0 24 24" fill="none">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
            </svg>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
/**
 * 对话式工作台 FR-1201 — v2.0+ 默认首页。增强版 UI。
 *
 * 特性: 欢迎界面、动画输入框、打字指示器、会话持久化、日志项选择器。
 * 移动端: 消息列表满宽、输入框 sticky bottom-16、安全区适配。
 */
import { ref, nextTick, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { searchLogs, createConversation, listConversations, getConversationMessages, appendConversationMessage, runAgentReasoning } from '@/api/logs'
import { nl2dslParse } from '@/api/nl2dsl'
import { queryAllItems } from '@/api/item'
import { useBreakpoint } from '@/composables/useBreakpoint'
import ChatMessage from '@/components/ChatMessage.vue'
import QueryResultCard from '@/components/QueryResultCard.vue'
import ExplanationCard from '@/components/ExplanationCard.vue'

const { isMobile } = useBreakpoint()
const route = useRoute()

const inputText = ref('')
const loading = ref(false)
const messages = ref([])
const chatContainerRef = ref(null)
const textareaRef = ref(null)
const textareaRows = ref(1)

// 会话持久化状态
const currentConvId = ref('')
const conversations = ref([])
const convLoading = ref(false)

// 日志项选择器状态
const selectedItemId = ref(null)
const items = ref([])
const itemsLoading = ref(false)

// 根因分析模式状态
const reasoningMode = ref('normal') // 'normal' | 'reason'
const reasonResult = ref(null)

let messageIdCounter = 0
function nextId() {
  return ++messageIdCounter
}

function formatTime(date) {
  const h = String(date.getHours()).padStart(2, '0')
  const m = String(date.getMinutes()).padStart(2, '0')
  const s = String(date.getSeconds()).padStart(2, '0')
  return `${h}:${m}:${s}`
}

function formatDate(date) {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}${m}${d}`
}

function formatConvTime(timeStr) {
  if (!timeStr) return ''
  // 后端返回格式 "2026-01-01 12:00:00" -> "01-01 12:00"
  const parts = timeStr.split(' ')
  if (parts.length >= 2) {
    const datePart = parts[0].slice(5) // MM-DD
    const timePart = parts[1].slice(0, 5) // HH:mm
    return `${datePart} ${timePart}`
  }
  return timeStr
}

function parseNaturalLanguage(text) {
  // 前端轻量级降级解析：当后端 NL2DSL 服务不可用时作为 fallback。
  // 主路径使用 nl2dslParse() 后端服务。
  const levelPattern = /\b(ERROR|WARN|INFO|DEBUG|FATAL)\b/i
  const levelMatch = text.match(levelPattern)
  const level = levelMatch ? levelMatch[1].toUpperCase() : ''
  const date = formatDate(new Date())
  let startTime = ''
  let endTime = ''
  let timeRangeDetail = ''
  if (text.includes('近 1 小时') || text.includes('近1小时') || text.includes('最近 1 小时')) {
    const now = new Date()
    const oneHourAgo = new Date(now.getTime() - 60 * 60 * 1000)
    startTime = formatTime(oneHourAgo)
    endTime = formatTime(now)
    timeRangeDetail = `${startTime} - ${endTime}`
  } else if (text.includes('今天') || text.includes('今日')) {
    const now = new Date()
    startTime = '00:00:00'
    endTime = formatTime(now)
    timeRangeDetail = `今天 ${startTime} - ${endTime}`
  } else if (text.includes('近 3 天') || text.includes('近3天')) {
    const now = new Date()
    const threeDaysAgo = new Date(now.getTime() - 3 * 24 * 60 * 60 * 1000)
    const date2 = formatDate(threeDaysAgo)
    timeRangeDetail = `${date2} - ${formatDate(now)}`
  }
  let key = ''
  const quotedMatch = text.match(/["'"'"']([^"'"'"']+)["'"'"']/ )
  if (quotedMatch) {
    key = quotedMatch[1].trim()
  } else {
    const remaining = text
      .replace(/近\s*\d+\s*天/g, '')
      .replace(/近\s*1\s*小时/g, '')
      .replace(/最近\s*\d+\s*(小时|天)/g, '')
      .replace(/今天|今日/g, '')
      .replace(/日志|查[一查]?[下看]?[一一下]?/g, '')
      .replace(levelPattern, '')
      .trim()
    key = remaining
  }
  return { level, date, startTime, endTime, key, timeRangeDetail }
}

function formatDslConditions(params) {
  const parts = []
  if (params.level) parts.push(`级别=${params.level}`)
  if (params.key) parts.push(`关键词="${params.key}"`)
  if (params.date) parts.push(`日期=${params.date}`)
  if (params.startTime && params.endTime) parts.push(`时间=${params.startTime}~${params.endTime}`)
  return parts.length > 0 ? parts.join(' AND ') : '无条件（全量）'
}

function handleKeyDown(e) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    handleSend()
  }
}

function autoResize() {
  const el = textareaRef.value
  if (!el) return
  el.style.height = 'auto'
  const lineHeight = 21 // ~1.5 line-height at 14px font
  const maxRows = 5
  const rows = Math.min(Math.max(1, Math.ceil(el.scrollHeight / lineHeight)), maxRows)
  textareaRows.value = rows
  el.style.height = rows === 1 ? 'auto' : `${rows * lineHeight}px`
}

async function scrollToBottom() {
  await nextTick()
  if (chatContainerRef.value) {
    chatContainerRef.value.scrollTop = chatContainerRef.value.scrollHeight
  }
}

function addUserMessage(text) {
  const msg = { id: nextId(), role: 'user', type: 'text', content: text, timestamp: formatTime(new Date()) }
  messages.value.push(msg)
  // 持久化到会话
  persistMessage('user', text)
  return msg
}

function addAssistantMessage(data) {
  const summary = data.summary || ''
  const msg = {
    id: nextId(), role: 'assistant', type: 'chart', content: summary,
    resultTotal: data.total || 0, rows: data.rows || [], truncated: data.truncated || false,
    timeRangeDetail: data.timeRangeDetail || '', explanation: data.explanation || null,
  }
  messages.value.push(msg)
  // 持久化到会话（携带结构化 meta，切换会话后可恢复表格/解释卡）
  persistMessage('assistant', summary, {
    resultTotal: msg.resultTotal,
    rows: msg.rows,
    truncated: msg.truncated,
    timeRangeDetail: msg.timeRangeDetail,
    explanation: msg.explanation,
  })
  return msg
}

function addErrorMessage(text, fallbackQuery) {
  const detail = `${text}${fallbackQuery ? ` (建议关键词: ${fallbackQuery})` : ''}`
  const msg = {
    id: nextId(), role: 'assistant', type: 'error', content: '',
    errorTitle: '查询遇到问题', errorDetail: detail, fallbackQuery: fallbackQuery || '',
  }
  messages.value.push(msg)
  // 持久化到会话
  persistMessage('assistant', `[错误] ${detail}`)
  return msg
}

// persistMessage 将消息追加到当前会话（如果有的话）。
// meta 为前端展示恢复用的结构化负载（JSON object），以字符串形式存储。
async function persistMessage(role, content, meta) {
  if (!currentConvId.value) return
  try {
    const extra = meta ? { meta: JSON.stringify(meta) } : {}
    await appendConversationMessage(currentConvId.value, role, content, extra)
  } catch {
    // 静默失败：会话持久化失败不影响用户体验
  }
}

async function executeSearch(queryText) {
  loading.value = true
  let params
  try {
    // Step 1: NL2DSL 解析（后端服务，替换硬编码正则）
    try {
      // 传入 convId，启用后端多轮指代消解（V2.3-05）
      const nlRes = await nl2dslParse(queryText, currentConvId.value)
      const nlPayload = nlRes.data || {}
      if (nlPayload.code === 0 && nlPayload.data) {
        params = nlPayload.data
      } else {
        // NL2DSL 服务异常时降级为前端解析
        params = parseNaturalLanguage(queryText)
      }
    } catch {
      // 网络异常或 NL2DSL 不可用时降级
      params = parseNaturalLanguage(queryText)
    }

    const dslConditions = params.dslConditions || formatDslConditions(params)

    // Step 2: 执行日志检索（使用选择的日志项 ID）
    const res = await searchLogs({
      item: selectedItemId.value || 1,
      date: params.date,
      key: params.key,
      level: params.level,
      startTime: params.startTime,
      endTime: params.endTime,
      pageNo: 1,
      pageSize: 50,
    })
    const payload = res.data || {}
    if (payload.code && payload.code !== 0) {
      addErrorMessage(payload.msg || '检索失败，请尝试调整关键词', params.key || params.level || '')
      return
    }
    const data = payload.data || {}
    const total = data.total || 0
    const rows = data.list || []
    if (total === 0) {
      addAssistantMessage({
        summary: `未找到匹配「${queryText}」的日志记录。建议调整关键词或扩大时间范围。`,
        total: 0, rows: [], truncated: false, timeRangeDetail: params.timeRangeDetail,
        explanation: { userIntent: queryText, dslConditions, matchCount: 0 },
      })
    } else {
      addAssistantMessage({
        summary: `找到 ${total} 条匹配记录。以下是检索结果概览：`,
        total, rows, truncated: !!data.truncated, timeRangeDetail: params.timeRangeDetail,
        explanation: { userIntent: queryText, dslConditions, matchCount: total },
      })
    }
  } catch {
    addErrorMessage('无法连接检索服务，请确认服务端已启动或网络可达。', params?.key || params?.level || '')
  } finally {
    loading.value = false
  }
}

function handleFallbackSearch(keyword) {
  if (keyword) { inputText.value = keyword; handleSend() }
}

// handleExampleClick 点击欢迎卡片示例标签：填入 + 自动发送。
function handleExampleClick(example) {
  if (example) {
    inputText.value = example
    handleSend()
  }
}

// executeReasoning 执行根因分析（调用 agent/reason 接口）。
async function executeReasoning(queryText) {
  loading.value = true
  reasonResult.value = null
  try {
    const res = await runAgentReasoning(queryText, currentConvId.value)
    const payload = res.data || {}
    if (payload.code && payload.code !== 0) {
      addErrorMessage(payload.msg || '根因分析失败，请稍后重试', '')
      return
    }
    reasonResult.value = payload.data || null
    // 持久化到会话
    if (reasonResult.value?.conclusion?.rootCause) {
      persistMessage('assistant', `[根因分析] ${reasonResult.value.conclusion.rootCause}`)
    }
  } catch {
    addErrorMessage('无法连接根因分析服务，请确认服务端已启动或网络可达。', '')
  } finally {
    loading.value = false
  }
}

async function handleSend() {
  const text = inputText.value.trim()
  if (!text || loading.value) return
  addUserMessage(text)
  inputText.value = ''
  textareaRows.value = 1
  await scrollToBottom()
  if (reasoningMode.value === 'reason') {
    await executeReasoning(text)
  } else {
    await executeSearch(text)
  }
  await scrollToBottom()
}

// ===== 会话管理 =====

// createNewSession 创建新会话并设置为当前会话。
async function createNewSession(title) {
  try {
    const { data } = await createConversation(title || '新会话')
    const convId = data?.data?.convId || ''
    if (convId) {
      currentConvId.value = convId
      // 刷新会话列表
      await loadConversations()
    }
    return convId
  } catch {
    // 创建失败不阻塞用户，仅静默处理
    return ''
  }
}

// loadConversations 加载会话列表。
async function loadConversations() {
  convLoading.value = true
  try {
    const { data } = await listConversations(1, 50)
    if (data && data.code === 0) {
      conversations.value = data.data?.list || []
    }
  } catch {
    // 加载失败不阻塞
  } finally {
    convLoading.value = false
  }
}

// switchConversation 切换到指定会话。
async function switchConversation(convId) {
  if (convId === currentConvId.value) return
  currentConvId.value = convId
  messages.value = []
  messageIdCounter = 0
  try {
    const { data } = await getConversationMessages(convId)
    if (data && data.code === 0) {
      const msgs = data.data || []
      for (const m of msgs) {
        const msg = {
          id: nextId(),
          role: m.role,
          type: m.role === 'user' ? 'text' : 'chart',
          content: m.content || '',
          timestamp: m.createdTime || '',
        }
        if (m.role === 'assistant') {
          // 优先用持久化的结构化 meta 恢复表格/解释卡；旧消息无 meta 时退化为纯文本。
          let meta = null
          try {
            meta = m.meta ? JSON.parse(m.meta) : null
          } catch {
            meta = null
          }
          if (meta && (Array.isArray(meta.rows) || meta.explanation)) {
            msg.type = 'chart'
            msg.resultTotal = meta.resultTotal || 0
            msg.rows = Array.isArray(meta.rows) ? meta.rows : []
            msg.truncated = !!meta.truncated
            msg.timeRangeDetail = meta.timeRangeDetail || ''
            msg.explanation = meta.explanation || null
          } else {
            msg.resultTotal = 0
            msg.explanation = null
          }
        }
        messages.value.push(msg)
      }
    }
  } catch {
    ElMessage.error('加载会话消息失败')
  }
  await scrollToBottom()
}

// handleNewConversation 新建会话按钮处理。
async function handleNewConversation() {
  currentConvId.value = ''
  messages.value = []
  messageIdCounter = 0
  inputText.value = ''
  await createNewSession()
  await loadConversations()
}

// loadItems 加载日志项列表。
async function loadItems() {
  itemsLoading.value = true
  try {
    const { data } = await queryAllItems()
    items.value = Array.isArray(data) ? data : data.data || []
  } catch {
    items.value = []
  } finally {
    itemsLoading.value = false
  }
}

// applyAlertContext 从 URL query 读取 alertId 参数，预填首轮问题。
function applyAlertContext() {
  const alertId = route.query.alertId
  const ruleName = route.query.ruleName
  if (alertId) {
    const ruleInfo = ruleName ? `（规则名: ${ruleName}）` : ''
    const presetQuestion = `告警规则 ID=${alertId}${ruleInfo} 触发了告警，请帮我诊断该告警的相关日志并分析可能的原因。`
    inputText.value = presetQuestion
    // 不自动发送，让用户确认后发送
  }
}

onMounted(async () => {
  // 加载日志项列表
  await loadItems()
  // 创建新会话
  await createNewSession()
  // 加载历史会话列表
  await loadConversations()
  // 处理 alertId 参数
  applyAlertContext()
})

defineExpose({ messages, inputText, parseNaturalLanguage, handleSend, reasoningMode, reasonResult })
</script>

<style scoped>
/* ===== 布局 ===== */
.chat-layout {
  display: flex;
  height: calc(100vh - var(--header-height) - 96px);
  min-height: 480px;
}
.chat-main {
  min-height: 0;
  background: var(--bg-main);
}
.chat-scroll {
  scroll-behavior: smooth;
}
.pb-safe-bottom {
  padding-bottom: env(safe-area-inset-bottom);
}

/* ===== 会话侧边栏 ===== */
.conversation-sidebar {
  width: 240px;
  border-right: 1px solid var(--line);
  display: flex;
  flex-direction: column;
  background: var(--bg-aside);
}
.sidebar-header {
  padding: 12px;
  border-bottom: 1px solid var(--line-2);
}
.sidebar-list {
  flex: 1;
  padding: 8px;
}
.conversation-item {
  position: relative;
  padding: 10px 12px;
  margin-bottom: 4px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background var(--transition-fast);
}
.conversation-item:hover {
  background: var(--bg-aside-hover);
}
.conversation-item.active {
  background: var(--bg-aside-active);
}
.conversation-item.active::before {
  content: "";
  position: absolute;
  left: -8px;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--brand-500);
}
.conv-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-bottom: 4px;
}
.conversation-item.active .conv-title {
  color: var(--text-aside-active);
  font-weight: 650;
}
.conv-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  color: var(--text-muted);
}

/* ===== 顶部说明 ===== */
.wb-head {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: none;
  padding: 14px 18px 10px;
}
.wb-logo {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-sm);
}
.wb-head-t {
  min-width: 0;
}
.wb-head-t h1 {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
  color: var(--ink);
  letter-spacing: -0.1px;
}
.wb-head-t .sub {
  margin: 2px 0 0;
  font-size: 12.5px;
  color: var(--muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.wb-head-r {
  margin-left: auto;
  flex: none;
}

/* ===== 欢迎界面 ===== */
.welcome-screen {
  padding: 6px 20px 20px;
}
.welcome-content {
  max-width: 560px;
  margin: 0 auto;
  padding: 12px 0 0;
}
.welcome-title {
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.2px;
  color: var(--ink);
  margin: 0;
}
.welcome-desc {
  font-size: 14px;
  color: var(--muted);
  margin: 0;
}
.welcome-examples {
  max-width: 500px;
  margin-left: auto;
  margin-right: auto;
}
.example-tag {
  display: inline-block;
  padding: 6px 14px;
  font-size: 13px;
  color: var(--ink-3);
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius-full);
  transition: all var(--transition-fast);
}
.example-tag:hover {
  background: var(--brand-50);
  border-color: var(--brand-200);
  color: var(--brand-700);
}

/* ===== 消息列表：14px 节奏 ===== */
.msg-list {
  width: 100%;
  max-width: 920px;
  margin: 0 auto;
  padding: 4px 14px 14px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

/* ===== 日志片段：深色代码块 ===== */
.code-block {
  max-height: 224px;
  overflow-y: auto;
  padding: 8px 0;
  border-radius: var(--radius-sm);
  background: var(--ink);
}
.code-line {
  display: flex;
  gap: 10px;
  padding: 2px 12px;
  font-family: var(--mono);
  font-size: 12px;
  line-height: 1.55;
  color: #E4E7EC;
}
.code-line .ln {
  flex: none;
  width: 22px;
  text-align: right;
  color: var(--faint);
  user-select: none;
}
.code-line .lc {
  min-width: 0;
  white-space: pre-wrap;
  word-break: break-all;
}
.code-more {
  margin: 0;
  padding: 6px 12px 2px;
  font-family: var(--mono);
  font-size: 11.5px;
  color: var(--faint);
}

/* ===== 回退关键词 ===== */
.fallback-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
  padding: 0;
  font-size: 12.5px;
  font-weight: 550;
  color: var(--text-link);
  background: none;
  border: 0;
  cursor: pointer;
  transition: color var(--transition-fast);
}
.fallback-btn:hover {
  color: var(--brand-700);
}

/* ===== 根因分析 ===== */
.reason-wrap {
  width: 100%;
  max-width: 920px;
  margin: 0 auto;
  padding: 0 14px 14px;
}
.reason-card {
  padding: 16px 18px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  box-shadow: var(--shadow-card);
}
.reason-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.reason-head .rc-title {
  font-size: 15px;
  font-weight: 650;
  color: var(--ink);
  letter-spacing: -0.1px;
}
.reason-steps {
  margin-left: auto;
  font-size: 11.5px;
  color: var(--faint);
}
.sec-lab {
  margin: 0 0 8px;
  font-size: 12px;
  font-weight: 650;
  letter-spacing: 0.04em;
  color: var(--ink-3);
}
.hypo {
  display: flex;
  gap: 10px;
  margin-bottom: 10px;
}
.hypo:last-child {
  margin-bottom: 0;
}
.hypo .idx {
  flex: none;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--brand-50);
  color: var(--brand-600);
  font-size: 11.5px;
  font-weight: 700;
}
.hypo .st,
.reason-card .st {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.6;
  color: var(--ink);
}
.hypo .cf {
  display: block;
  margin-top: 2px;
  font-size: 11.5px;
  color: var(--faint);
}
.mb-4 {
  margin-bottom: 14px;
}
.ev {
  padding: 10px 12px;
  margin-bottom: 8px;
  border: 1px solid var(--line-2);
  border-radius: var(--radius-sm);
  background: var(--bg-card-muted);
}
.ev:last-child {
  margin-bottom: 0;
}
.ev-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 4px;
}
.ev-hash {
  font-size: 11.5px;
  color: var(--brand-700);
}
.ev-meta {
  font-size: 11.5px;
  color: var(--faint);
}
.ev-src {
  margin-left: auto;
}
.ev-line {
  margin: 0;
  font-size: 11.5px;
  color: var(--ink-3);
  word-break: break-all;
}
.sugg-t {
  margin: 0 0 4px;
  font-size: 12.5px;
  font-weight: 550;
  color: var(--ink-3);
}
.sugg li {
  font-size: 13px;
  color: var(--ink-3);
}
.mt-3 {
  margin-top: 10px;
}
.conf-lab {
  font-size: 12px;
  color: var(--faint);
}

/* ===== 打字指示器 ===== */
.typing-wrap {
  display: flex;
  justify-content: flex-start;
  padding: 0 14px 12px;
}
.typing-indicator {
  background: var(--brand-50);
  border-radius: 10px;
  padding: 10px 14px;
}
.dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--brand-400);
}
.dot-1 { animation: bounce 1.2s infinite 0s; }
.dot-2 { animation: bounce 1.2s infinite 0.2s; }
.dot-3 { animation: bounce 1.2s infinite 0.4s; }
.typing-text {
  font-size: 13px;
  color: var(--muted);
}
@keyframes bounce {
  0%, 60%, 100% { transform: translateY(0); opacity: 0.5; }
  30% { transform: translateY(-4px); opacity: 1; }
}

/* ===== 输入区 ===== */
.chat-input-area {
  flex: none;
  padding: 8px 14px 14px;
}
.wb-tools {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 8px;
}
.wb-tools .lab {
  font-size: 12px;
  color: var(--muted);
  flex: none;
}
.input-wrapper {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  padding: 10px 12px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  box-shadow: var(--shadow-card);
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}
.input-wrapper:focus-within {
  border-color: var(--brand-500);
  box-shadow: 0 0 0 3px rgba(232, 69, 44, 0.12);
}
.chat-textarea {
  flex: 1;
  min-width: 0;
  resize: none;
  padding: 6px 0;
  border: 0;
  outline: 0;
  background: transparent;
  font: inherit;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--ink);
}
.chat-textarea::placeholder {
  color: var(--faint);
}
.send-btn {
  flex: none;
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: var(--radius-sm);
  background: var(--brand-600);
  color: #fff;
  cursor: pointer;
  transition: background var(--transition-fast), opacity var(--transition-fast);
}
.send-btn:hover:not(:disabled) {
  background: var(--brand-700);
}
.send-btn:disabled {
  background: var(--line-2);
  color: var(--faint);
  cursor: not-allowed;
}
</style>
