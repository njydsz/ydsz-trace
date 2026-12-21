<template>
  <div class="wf">
    <!-- 加载中 -->
    <div v-if="loading" class="wf-tip-wrap">
      <el-icon class="wf-spin"><Loading /></el-icon>
      <span class="wf-tip">正在检索瀑布数据...</span>
    </div>

    <!-- 错误提示 -->
    <el-alert
      v-if="errorMsg"
      type="error"
      :closable="false"
      class="mb-4"
    >
      <template #title>
        {{ errorMsg }}
      </template>
    </el-alert>

    <!-- 空状态 -->
    <el-empty
      v-if="!loading && !errorMsg && spans.length === 0 && hasSearched"
      description="未找到匹配 traceId 的日志行"
    />

    <!-- 瀑布视图内容 -->
    <div v-if="!loading && spans.length > 0">
      <!-- 概要信息 -->
      <div class="wf-summary">
        <span class="pill p-gray">格式 · {{ waterfallData.traceFormat || 'unknown' }}</span>
        <span class="pill p-brand">节点 · {{ waterfallData.totalNodes || 0 }}</span>
        <span class="pill p-gray">Spans · {{ spans.length }}</span>
        <span v-if="waterfallData.errorCount > 0" class="pill p-red">错误 · {{ waterfallData.errorCount }}</span>
      </div>

      <!-- 首个错误提示 -->
      <el-alert
        v-if="waterfallData.firstError"
        type="error"
        :closable="false"
        class="mb-4"
      >
        <template #title>
          首个错误: [{{ waterfallData.firstError.level }}] {{ waterfallData.firstError.node }}
        </template>
        <div class="wf-err mono">{{ waterfallData.firstError.content }}</div>
      </el-alert>

      <!-- 概要统计卡片 -->
      <div v-if="waterfallData.durationMs > 0 || waterfallData.longestGapMs > 0" class="wf-stats">
        <div v-if="waterfallData.durationMs > 0" class="wf-stat">
          <span class="wf-stat-l">总耗时</span>
          <span class="wf-stat-v mono">{{ formatDuration(waterfallData.durationMs) }}</span>
        </div>
        <div v-if="waterfallData.longestGapMs > 0" class="wf-stat wf-stat--warn">
          <span class="wf-stat-l">最长 span</span>
          <span class="wf-stat-v mono">{{ formatDuration(waterfallData.longestGapMs) }}</span>
        </div>
      </div>

      <!-- 瀑布图：外层容器负责横向滚动，内层保持瀑布图所需宽度（勿动该结构） -->
      <div class="wf-chart overflow-x-auto">
        <div class="w-full overflow-x-auto">
          <div class="w-[800px] max-w-none">
            <!-- 时间轴标签 -->
            <div class="wf-axis">
              <span
                v-for="tick in timeTicks"
                :key="tick.label"
                class="wf-tick"
                :style="{ left: tick.position + '%' }"
              >
                {{ tick.label }}
              </span>
            </div>

            <!-- 节点行 -->
            <div
              v-for="(nodeRow, rowIdx) in nodeRows"
              :key="nodeRow.nodeIdx"
              class="wf-row"
            >
              <!-- 节点名单元格 -->
              <div class="wf-node" :title="nodes[rowIdx]">{{ nodes[rowIdx] }}</div>

              <!-- 时间线区域 -->
              <div class="wf-lane">
                <div
                  v-for="span in nodeRow.spans"
                  :key="span._key"
                  class="wf-span"
                  :class="getSpanClass(span, span._key)"
                  :style="getSpanStyle(span)"
                  :title="`[${span.level}] ${span.timestamp}\n${span.content}`"
                  @click="handleSpanClick(span)"
                >
                  <span v-if="getSpanWidth(span) > 40" class="wf-span-lv">
                    {{ span.level }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Span 列表 -->
      <el-table :data="spansWithIndex" stripe border size="small" max-height="400" class="wf-table" :row-class-name="getRowClassName">
        <el-table-column type="index" label="#" width="55">
          <template #default="{ $index }">
            <span :class="{ 'animate-pulse font-bold wf-err': spansWithIndex[$index].isFirstError }">
              {{ $index + 1 }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="timestamp" label="时间戳" width="200" show-overflow-tooltip>
          <template #default="{ row }"><span class="mono">{{ row.timestamp }}</span></template>
        </el-table-column>
        <el-table-column prop="level" label="级别" width="80">
          <template #default="{ row }">
            <el-tag size="small" :type="getLevelTagType(row.level)">{{ row.level || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="node" label="节点" width="160" show-overflow-tooltip />
        <el-table-column prop="service" label="服务" width="130" show-overflow-tooltip>
          <template #default="{ row }"><span class="wf-svc">{{ row.service }}</span></template>
        </el-table-column>
        <el-table-column prop="thread" label="线程" width="120" show-overflow-tooltip />
        <el-table-column prop="content" label="摘要" min-width="300" show-overflow-tooltip />
        <el-table-column label="操作" width="100" fixed="right" align="center">
          <template #default="{ row }">
            <button class="t-act" @click="handleSpanClick(row)">上下文</button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 日志上下文对话框 -->
    <el-dialog v-model="contextDialogVisible" :title="`日志上下文 — ${contextSpan?.node || ''}`" width="70%">
      <div v-if="contextLoading" class="wf-tip-wrap">
        <el-icon class="wf-spin"><Loading /></el-icon>
        <span class="wf-tip">加载中...</span>
      </div>
      <div v-else-if="contextLines.length > 0" class="wf-log">
        <div
          v-for="(line, idx) in contextLines"
          :key="idx"
          class="log-line"
          :class="getContextLineClass(line, idx)"
        >
          <span class="ln">{{ idx + 1 }}</span>
          <span class="lc">{{ line }}</span>
        </div>
      </div>
      <el-empty v-else description="未找到上下文日志，可能是本地未缓存该节点的日志文件" />
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { Loading } from '@element-plus/icons-vue'
import { traceWaterfall, logContext } from '@/api/logs'

const props = defineProps({
  traceId: { type: String, required: true },
  date: { type: String, required: true },
  item: { type: [Number, String], required: true },
  client: { type: [Number, String], default: 0 },
  maxPerNode: { type: Number, default: 5000 },
})

const loading = ref(false)
const errorMsg = ref('')
const waterfallData = ref({})
const spans = ref([])
const hasSearched = ref(false)
const contextDialogVisible = ref(false)
const contextLines = ref([])
const contextLoading = ref(false)
const contextSpan = ref(null)

// 计算节点列表（去重）
const nodes = computed(() => {
  const set = new Set()
  for (const s of spans.value) {
    set.add(s.node)
  }
  return Array.from(set)
})

// 按节点分组 spans
const nodeRows = computed(() => {
  const nodeIdxMap = {}
  nodes.value.forEach((n, i) => { nodeIdxMap[n] = i })
  const rows = []
  for (const s of spans.value) {
    const nodeIdx = nodeIdxMap[s.node]
    if (!rows.find(r => r.nodeIdx === nodeIdx)) {
      rows.push({ nodeIdx, spans: [] })
    }
    const row = rows.find(r => r.nodeIdx === nodeIdx)
    row.spans.push(s)
  }
  return rows
})

// 时间范围
const timeRange = computed(() => {
  if (spans.value.length === 0) return { min: 0, max: 0 }
  let min = Infinity
  let max = -Infinity
  for (const s of spans.value) {
    const ts = new Date(s.timestamp).getTime()
    if (!isNaN(ts)) {
      if (ts < min) min = ts
      if (ts > max) max = ts
    }
  }
  if (min === Infinity) return { min: 0, max: 0 }
  return { min, max }
})

// 时间刻度
const timeTicks = computed(() => {
  const { min, max } = timeRange.value
  if (min === 0 && max === 0) return []
  if (min === max) return [{ label: new Date(min).toLocaleTimeString(), position: 50 }]
  const count = 5
  const ticks = []
  for (let i = 0; i < count; i++) {
    const ts = min + (max - min) * i / (count - 1)
    const position = (i / (count - 1)) * 100
    const d = new Date(ts)
    const label = `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}:${d.getSeconds().toString().padStart(2, '0')}`
    ticks.push({ label, position })
  }
  return ticks
})

// spans with index and isFirstError
const spansWithIndex = computed(() => {
  const firstErrId = waterfallData.value?.firstError?.timestamp + waterfallData.value?.firstError?.node
  return spans.value.map((s, i) => ({
    ...s,
    _key: i,
    isFirstError: (s.timestamp + s.node) === firstErrId && s.isError,
  }))
})

function getSpanClass(span, spanIdx) {
  const classes = []
  // 最长耗时 span：用橙色描边高亮
  if (waterfallData.value.longestSpanIdx === spanIdx) {
    classes.push('longest-span')
  }
  if (span.isError) {
    classes.push('wf-lv-error')
  } else {
    switch (span.level) {
      case 'WARN': classes.push('wf-lv-warn'); break
      case 'INFO': classes.push('wf-lv-info'); break
      case 'DEBUG': classes.push('wf-lv-debug'); break
      default: classes.push('wf-lv-default')
    }
  }
  return classes.join(' ')
}

function getSpanStyle(span) {
  const { min, max } = timeRange.value
  const ts = new Date(span.timestamp).getTime()
  if (isNaN(ts) || min === max) {
    return { left: '0%', width: '100%' }
  }
  const pct = ((ts - min) / (max - min)) * 100
  return {
    left: Math.max(0, Math.min(95, pct)) + '%',
    width: '6px',
  }
}

function getSpanWidth(span) {
  // 用于判断 span 内部是否展示文字
  const { min, max } = timeRange.value
  const ts = new Date(span.timestamp).getTime()
  if (isNaN(ts) || min === max) return 100
  return 60 // 固定最小宽度以便展示
}

function getLevelTagType(level) {
  switch (level) {
    case 'ERROR':
    case 'FATAL':
      return 'danger'
    case 'WARN':
      return 'warning'
    case 'INFO':
      return 'success'
    case 'DEBUG':
      return 'info'
    default:
      return ''
  }
}

// formatDuration 将毫秒格式化为可读字符串。
function formatDuration(ms) {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  const min = Math.floor(ms / 60000)
  const sec = ((ms % 60000) / 1000).toFixed(1)
  return `${min}m${sec}s`
}

// getRowClassName 为最长耗时 span 所在行添加高亮类。
function getRowClassName({ row }) {
  if (waterfallData.value.longestSpanIdx === row._key) return 'longest-row'
  return ''
}

// getContextLineClass 为上下文日志行着色。
function getContextLineClass(line, idx) {
  const total = contextLines.value.length
  const refIdx = Math.floor(total / 2)
  if (idx === refIdx) return 'wf-row-ref'
  const upper = line.toUpperCase()
  if (upper.includes('ERROR') || upper.includes('FATAL')) return 'lv-error'
  if (upper.includes('WARN')) return 'lv-warn'
  return 'lv-muted'
}

// handleSpanClick 点击 span 后调用日志上下文接口，弹出对话框展示前后日志。
async function handleSpanClick(span) {
  contextSpan.value = span
  contextLines.value = []
  contextLoading.value = true
  contextDialogVisible.value = true
  try {
    const { data: resp } = await logContext(Number(props.item), {
      clientId: Number(props.client || 0),
      refTime: span.timestamp,
      date: props.date,
      before: 10,
      after: 10,
    })
    if (resp.code === 0 && resp.data?.list) {
      contextLines.value = resp.data.list
    }
  } catch {
    contextLines.value = []
  } finally {
    contextLoading.value = false
  }
}

async function fetchWaterfall() {
  if (!props.traceId || !props.date || !props.item) return
  loading.value = true
  errorMsg.value = ''
  spans.value = []
  waterfallData.value = {}
  try {
    const { data } = await traceWaterfall({
      traceId: props.traceId.trim(),
      date: props.date,
      item: Number(props.item),
      client: Number(props.client || 0),
      maxPerNode: props.maxPerNode,
    })
    if (data.code && data.code !== 0) {
      errorMsg.value = data.msg || '查询失败'
      return
    }
    const resp = data.data || {}
    waterfallData.value = resp
    spans.value = resp.spans || []
    hasSearched.value = true
  } catch {
    errorMsg.value = '检索失败，请确认服务端已启动'
  } finally {
    loading.value = false
  }
}

watch(() => [props.traceId, props.date, props.item], () => {
  if (props.traceId && props.date && props.item) {
    fetchWaterfall()
  }
}, { immediate: false })

onMounted(() => {
  if (props.traceId && props.date && props.item) {
    fetchWaterfall()
  }
})
</script>

<style scoped>
.wf {
  min-height: 200px;
}

/* ===== 提示 ===== */
.wf-tip-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 32px 0;
}
.wf-spin {
  font-size: 20px;
  color: var(--brand-500);
}
.wf-tip {
  font-size: var(--fs-base);
  color: var(--muted);
}

/* ===== 概要 ===== */
.wf-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
}
.wf-err {
  margin-top: 4px;
  font-size: var(--fs-xs);
  color: var(--ink-3);
  word-break: break-all;
}
.wf-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}
.wf-stat {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 14px;
  background: var(--panel-soft);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
}
.wf-stat-l {
  font-size: var(--fs-xs);
  color: var(--muted);
}
.wf-stat-v {
  font-size: var(--fs-md);
  font-weight: 650;
  color: var(--brand-600);
}
.wf-stat--warn {
  background: var(--warn-bg);
  border-color: var(--brand-200);
}
.wf-stat--warn .wf-stat-l,
.wf-stat--warn .wf-stat-v {
  color: var(--warn);
}

/* ===== 瀑布画布 ===== */
.wf-chart {
  position: relative;
  margin-bottom: 14px;
}
.wf-axis {
  position: relative;
  height: 24px;
  margin-left: 140px;
  border-bottom: 1px solid var(--line);
}
.wf-tick {
  position: absolute;
  top: 5px;
  transform: translateX(-50%);
  font-family: var(--mono);
  font-size: var(--fs-xs);
  color: var(--faint);
  white-space: nowrap;
}
.wf-row {
  display: flex;
  align-items: stretch;
  border-bottom: 1px solid var(--line-2);
  transition: background var(--transition-fast);
}
.wf-row:hover {
  background: var(--brand-50);
}
.wf-node {
  width: 140px;
  flex: none;
  padding: 9px 12px;
  border-right: 1px solid var(--line);
  font-family: var(--mono);
  font-size: var(--fs-xs);
  color: var(--ink-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.wf-lane {
  position: relative;
  flex: 1;
  height: 36px;
  background-image: repeating-linear-gradient(90deg, var(--line-2) 0 1px, transparent 1px 10%);
}
.wf-span {
  position: absolute;
  top: 8px;
  height: 20px;
  border-radius: 5px;
  cursor: pointer;
  transition: transform var(--transition-fast);
}
.wf-span:hover {
  transform: scaleY(1.25);
}
.wf-span-lv {
  display: block;
  padding: 0 4px;
  overflow: hidden;
  color: var(--panel);
  font-size: 10px;
  line-height: 20px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* 最长耗时 span 高亮 */
.wf-span.longest-span {
  outline: 2px solid var(--warn);
  outline-offset: 1px;
  z-index: 5;
}
:deep(.longest-row) {
  --el-table-tr-bg-color: var(--warn-bg);
}
:deep(.longest-row td) {
  background-color: var(--warn-bg) !important;
}

/* ===== 列表补充 ===== */
.wf-svc {
  color: var(--ink-2);
}
.wf-table .wf-err {
  color: var(--danger);
}

/* ===== 上下文日志 ===== */
.wf-log {
  max-height: 400px;
  overflow-y: auto;
  padding: 10px 12px;
  background: var(--ink);
  border-radius: var(--radius-sm);
}
.log-line {
  display: flex;
  gap: 10px;
  font-family: var(--mono);
  font-size: var(--fs-xs);
  line-height: 1.6;
  color: var(--gray-300);
  white-space: pre-wrap;
  word-break: break-all;
}
.log-line .ln {
  flex: none;
  color: var(--gray-500);
  user-select: none;
}
.wf-log .log-line.wf-row-ref {
  background-color: var(--warn-bg);
  color: var(--warn);
}
.wf-log .log-line.lv-error {
  color: var(--danger);
}
.wf-log .log-line.lv-warn {
  color: var(--warn);
}
.wf-log .log-line.lv-debug {
  color: var(--gray-500);
}
.wf-log .log-line.lv-muted {
  color: var(--gray-300);
}
</style>
