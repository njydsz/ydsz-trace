<template>
  <div class="tail-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l">
        <h2>实时日志追踪</h2>
        <p class="desc">通过 SSE 流式接收实时日志输出，支持正则过滤与日志级别筛选</p>
      </div>
      <div class="page-tools">
        <span class="pill" :class="streaming ? (paused ? 'p-amber' : 'p-green') : 'p-gray'">
          <i class="d"></i>{{ streaming ? (paused ? '已暂停' : '运行中') : '已停止' }}
        </span>
      </div>
    </div>

    <!-- 筛选区 -->
    <div class="filter-bar">
      <div class="filter-main">
        <el-form :model="form" label-position="top" class="grid-form">
          <el-form-item label="客户端">
            <el-select v-model="form.client" placeholder="选择客户端" style="width: 100%">
              <el-option v-for="c in clients" :key="c.id" :label="`${c.ip}:${c.port}`" :value="c.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="日志项">
            <el-select v-model="form.item" placeholder="选择日志项" style="width: 100%" :loading="itemsLoading">
              <el-option v-for="it in items" :key="it.id" :label="it.itemName" :value="it.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="日期">
            <el-date-picker v-model="form.date" type="date" value-format="YYYYMMDD" placeholder="选择日期" style="width: 100%" />
          </el-form-item>
        </el-form>

        <el-form :model="form" label-position="top" class="keyword-form">
          <el-form-item label="过滤关键词">
            <el-input v-model="form.key" placeholder="留空则显示全部" clearable />
          </el-form-item>
        </el-form>

        <div class="filter-row">
          <el-checkbox v-model="form.regex">
            <span>正则匹配</span>
          </el-checkbox>
          <el-select v-model="form.level" placeholder="不过滤级别" clearable style="width: 140px">
            <el-option label="DEBUG" value="DEBUG" />
            <el-option label="INFO" value="INFO" />
            <el-option label="WARN" value="WARN" />
            <el-option label="ERROR" value="ERROR" />
            <el-option label="FATAL" value="FATAL" />
          </el-select>
          <span class="switch-field">模板提取
            <el-switch v-model="form.extractTemplate" active-text="提取" inactive-text="完整" />
          </span>
        </div>
      </div>

      <div class="sp">
        <el-button :icon="VideoPause" :disabled="!streaming" @click="stopTail">停止追踪</el-button>
        <el-button type="primary" :icon="VideoPlay" :disabled="!canStart" @click="startTail">开始追踪</el-button>
      </div>
    </div>

    <!-- 实时日志流 -->
    <el-card shadow="never" class="stream-card">
      <template #header>
        <div class="card-h">
          <h3>实时日志流</h3>
          <span class="hint">显示 {{ displayLines.length }} / 总计 {{ totalCount }} 行</span>
          <span v-if="rateLimitedCount > 0" class="pill p-amber"><i class="d"></i>速率限制丢弃 {{ rateLimitedCount }} 行</span>
          <div class="r">
            <el-button :icon="paused ? Check : VideoPause" size="small" :disabled="!streaming" @click="togglePause">
              {{ paused ? '恢复' : '暂停接收' }}
            </el-button>
            <el-button :icon="Delete" size="small" @click="clearLog">清空</el-button>
          </div>
        </div>
      </template>
      <div class="log-viewer">
        <!-- V2.4-08 虚拟滚动：改用 DynamicScroller 支持可变行高。
             原因：日志开启 pre-wrap 后行高不再固定，固定的 item-size
             会导致滚动位置错乱与白屏。DynamicScroller 会实测每行高度。 -->
        <DynamicScroller
          ref="scrollerRef"
          class="log-scroller"
          :items="displayLines"
          :min-item-size="28"
          key-field="__lineKey"
          v-slot="{ item, index, active }"
        >
          <DynamicScrollerItem
            :item="item"
            :active="active"
            :data-index="index"
            :size-dependencies="[item.content, isMultiNode]"
          >
          <div
            class="log-line group"
            :class="getLineClass(item)"
          >
            <span class="log-index">{{ sortedIndexStart + index + 1 }}</span>
            <template v-if="isMultiNode">
              <span class="log-node">{{ item.ip }}:{{ item.port }}</span>
              <span v-if="item.rateLimited" class="log-warn">[限速丢弃 {{ item.droppedCount }}]</span>
              <span v-else-if="item.template && form.extractTemplate" class="log-tpl">{{ item.template }}</span>
            </template>
            <span class="log-content">
              <template v-for="(seg, si) in splitHighlight(item.rateLimited ? item.content : (item.content || item))" :key="si">
                <mark v-if="seg.hit">{{ seg.text }}</mark>
                <template v-else>{{ seg.text }}</template>
              </template>
            </span>
            <el-button
              :icon="CopyDocument"
              size="small"
              class="copy-hover-btn absolute right-1 top-1/2 -translate-y-1/2 opacity-0 group-hover:opacity-100 transition-opacity"
              @click.stop="handleCopy(item)"
            />
          </div>
          </DynamicScrollerItem>
        </DynamicScroller>
        <div v-if="displayLines.length === 0" class="empty">
          点击<span class="act" @click="startTail">开始追踪</span>查看实时日志
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, shallowRef, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { VideoPlay, VideoPause, Delete, CopyDocument, Check } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { DynamicScroller, DynamicScrollerItem } from 'vue-virtual-scroller'
import 'vue-virtual-scroller/dist/vue-virtual-scroller.css'
import { queryLogClients, queryItemsByClient } from '@/api/logs'
import { createSSE } from '@/api/sse'

// 环形缓冲区最大容量
const RING_BUFFER_SIZE = 2000

// route 必须在 setup 中获取，不能在 onMounted 内调用 useRoute()
const route = useRoute()

const clients = ref([])
const items = ref([])
const itemsLoading = ref(false)
const streaming = ref(false)
const paused = ref(false)
const totalCount = ref(0)

// 用 shallowRef 包裹行数组，避免深度响应式开销（SSE 高频推送）
// ringBuffer 存储完整的环形缓冲区，用于视图渲染
const ringBuffer = shallowRef([])
const scrollerRef = ref(null)

const displayLines = computed(() => ringBuffer.value)

const sortedIndexStart = ref(0)

// 当前 SSE 连接实例
let currentSSE = null
let msgCount = 0
const rateLimitedCount = ref(0)

// 是否是 client_id=0 的多节点模式
const isMultiNode = computed(() => form.client === 0)

const form = reactive({
  client: null,
  item: null,
  date: '',
  key: '',
  regex: false,
  level: '',
  extractTemplate: false,
})

const canStart = computed(() => form.client && form.item && form.date)

async function loadClients() {
  try {
    const { data } = await queryLogClients()
    clients.value = data.data || []
  } catch {
    ElMessage.error('加载客户端列表失败')
  }
}

async function loadItems() {
  try {
    itemsLoading.value = true
    if (form.client) {
      const { data } = await queryItemsByClient(form.client)
      items.value = data.data || []
    }
  } catch {
    items.value = []
  } finally {
    itemsLoading.value = false
  }
}

function startTail() {
  if (!canStart.value) {
    ElMessage.warning('请选择客户端、日志项和日期')
    return
  }

  stopTail()
  streaming.value = true
  paused.value = false
  ringBuffer.value = []
  msgCount = 0
  totalCount.value = 0
  sortedIndexStart.value = 0

  // 使用安全 SSE 封装（自带 CSRF 防护 + 401 处理 + 自动重连）
  currentSSE = createSSE('/logs/tail', {
    method: 'POST',
    body: {
      client: Number(form.client),
      item: Number(form.item),
      date: form.date,
      key: form.key,
      regex: form.regex,
      level: form.level,
      ...(form.extractTemplate ? { extract: 'template' } : {}),
    },
    onMessage: (event, data) => {
      if (!streaming.value) return
      handleEvent({ event, data })
    },
    onError: (err) => {
      if (streaming.value) {
        ElMessage.error('流读取失败: ' + err.message)
      }
      streaming.value = false
    },
    onClose: () => {
      streaming.value = false
    },
    maxRetries: 3,
    retryInterval: 3000,
  })
}

function handleEvent({ event, data }) {
  switch (event) {
    case 'connected':
      ElMessage.success('追踪已连接')
      break
    case 'line':
      try {
        const parsed = JSON.parse(data)
        msgCount++
        totalCount.value = msgCount
        if (!paused.value) {
          appendToRing(parsed)
        }
        if (parsed.rateLimited && parsed.droppedCount) {
          rateLimitedCount.value += parsed.droppedCount
        }
      } catch {
        // 兼容旧格式（纯字符串行）
        msgCount++
        totalCount.value = msgCount
        if (!paused.value) {
          appendToRing(data)
        }
      }
      break
    case 'error':
      ElMessage.error(data)
      stopTail()
      break
    case 'done':
      ElMessage.info('追踪结束')
      streaming.value = false
      break
  }
}

// 环形缓冲区写入 - 使用 splice 避免深度响应
function appendToRing(line) {
  const buf = ringBuffer.value
  const lineKey = `${Date.now()}_${msgCount}`
  // 为每行添加唯一 key 供 RecycleScroller 使用
  const lineWithKey = (typeof line === 'object' && line !== null)
    ? { ...line, __lineKey: lineKey }
    : { content: line, __lineKey: lineKey }

  if (buf.length < RING_BUFFER_SIZE) {
    // 未满时直接追加
    ringBuffer.value = [...buf, lineWithKey]
  } else {
    // 满了之后，在新数组中替换最早的元素
    const newArr = buf.slice(1)
    newArr.push(lineWithKey)
    ringBuffer.value = newArr
    sortedIndexStart.value++
  }

  // 滚动到底部
  scrollToBottom()
}

async function scrollToBottom() {
  await nextTick()
  if (scrollerRef.value) {
    scrollerRef.value.scrollTop = scrollerRef.value.scrollHeight
  }
}

function togglePause() {
  paused.value = !paused.value
  if (!paused.value) {
    ElMessage.info('已恢复接收')
  } else {
    ElMessage.info('已暂停接收，继续追踪但不更新视图')
  }
}

function stopTail() {
  streaming.value = false
  paused.value = false
  // 关闭 SSE 连接（sse.js 封装会自动清理 reader 和 abort controller）
  if (currentSSE) {
    currentSSE.close()
    currentSSE = null
  }
}

function clearLog() {
  ringBuffer.value = []
  msgCount = 0
  totalCount.value = 0
  sortedIndexStart.value = 0
  rateLimitedCount.value = 0
}

function getLineClass(line) {
  if (!line) return ''
  const text = typeof line === 'object' ? (line.content || '') : String(line)
  if (line.rateLimited) return 'lv-warn italic'
  const upper = text.toUpperCase()
  if (upper.includes('FATAL')) return 'lv-error font-bold'
  if (upper.includes('ERROR')) return 'lv-error'
  if (upper.includes('WARN')) return 'lv-warn'
  if (upper.includes('DEBUG')) return 'lv-debug'
  if (upper.includes('INFO')) return 'lv-info'
  return 'lv-muted'
}

// escapeRegExp 转义正则元字符，用于普通关键字模式。
function escapeRegExp(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

// splitHighlight 按关键字把日志文本切成 { text, hit } 片段，命中段用 <mark> 高亮。
// regex 模式交由用户自负责任（非法正则自动降级为普通匹配）。
function splitHighlight(text) {
  const raw = text === null || text === undefined ? '' : String(text)
  const kw = (form.key || '').trim()
  if (!kw) return [{ text: raw, hit: false }]
  let re
  try {
    re = new RegExp(form.regex ? kw : escapeRegExp(kw), 'gi')
  } catch {
    re = new RegExp(escapeRegExp(kw), 'gi')
  }
  const parts = []
  let last = 0
  for (const m of raw.matchAll(re)) {
    const idx = m.index
    if (idx > last) parts.push({ text: raw.slice(last, idx), hit: false })
    parts.push({ text: m[0], hit: true })
    last = idx + m[0].length
  }
  if (last < raw.length) parts.push({ text: raw.slice(last), hit: false })
  return parts.length ? parts : [{ text: raw, hit: false }]
}

async function handleCopy(line) {
  // DynamicScroller 的元素可能是对象（多节点模式）或字符串（单节点模式）
  const text = typeof line === 'string' ? line : (line?.content || '')
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch {
    ElMessage.error('复制失败')
  }
}

onMounted(() => {
  loadClients()
  applyRouteQuery()
})

async function applyRouteQuery() {
  // 从 URL query 预填表单（由检索页“定位到 Tail”联动传入）
  const query = route.query
  if (!query) return
  if (query.client) {
    form.client = Number(query.client)
    await loadItems()
  }
  if (query.item) form.item = Number(query.item)
  if (query.date) form.date = String(query.date)
  if (query.key) form.key = String(query.key)
  if (query.level) form.level = String(query.level)
  if (query.regex === '1' || query.regex === 'true') form.regex = true
}

onUnmounted(() => {
  stopTail()
})
</script>

<style scoped>
/* ===== 筛选区 ===== */
.filter-bar { align-items: flex-start; }
.filter-main {
  flex: 1 1 620px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.filter-main :deep(.el-form) { margin-bottom: 0; }
.filter-main :deep(.el-form-item) { margin-bottom: 0; }
.filter-main :deep(.el-form-item__label) {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-secondary);
  padding-bottom: 4px;
}
.grid-form {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0 20px;
}
.keyword-form { margin: 0; }
.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.filter-row :deep(.el-checkbox__label) {
  font-size: 13px;
  color: var(--ink-2);
}
.switch-field {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-secondary);
}
@media (max-width: 768px) {
  .grid-form { grid-template-columns: 1fr; }
}

/* ===== 卡头 ===== */
.card-h {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.card-h h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
  letter-spacing: -0.1px;
  color: var(--ink);
}
.card-h .hint { font-size: 12px; color: var(--faint); }
.card-h .r {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 8px;
}

/* ===== 日志流 ===== */
.log-viewer {
  position: relative;
  height: 500px;
  overflow: hidden;
  padding: 8px;
  background: var(--panel-soft);
  border: 1px solid var(--border-light);
  border-radius: var(--radius-sm);
  font-family: var(--mono);
  font-size: 12.5px;
}
.log-scroller {
  flex: 1;
  height: 100%;
}
.log-line {
  display: flex;
  align-items: flex-start;
  /* V2.4-08：去掉固定 height，改由 DynamicScroller 实测行高。
     保留 min-height 作为 min-item-size 的对应值。 */
  min-height: 28px;
  padding: 0 4px;
  white-space: pre-wrap;
  word-break: break-all;
  line-height: 1.5;
  font-size: 12px;
  border-radius: 4px;
  overflow: hidden;
  transition: background var(--transition-fast);
}
.log-line:hover { background: var(--brand-50); }
/* 级别配色统一走设计令牌 */
.log-line.lv-error { color: var(--danger); font-weight: 600; }
.log-line.lv-warn { color: var(--warn); }
.log-line.lv-info { color: var(--ok); }
.log-line.lv-debug { color: var(--faint); }
.log-line.lv-muted { color: var(--ink-3); }
.log-index {
  margin-right: 8px;
  color: var(--faint);
  user-select: none;
  font-variant-numeric: tabular-nums;
}
.log-node {
  margin-right: 4px;
  color: var(--blue);
  font-size: 11.5px;
}
.log-warn {
  margin-right: 4px;
  color: var(--warn);
  font-size: 11.5px;
}
.log-tpl {
  margin-right: 4px;
  color: var(--violet);
  font-size: 11.5px;
}
.log-content { display: inline; }
.log-content mark {
  background: var(--brand-100);
  color: var(--brand-700);
  border-radius: 2px;
  padding: 0 1px;
}
.copy-hover-btn {
  background-color: var(--bg-card-muted);
  border: none;
  color: var(--muted);
  width: 24px;
  height: 24px;
}
.copy-hover-btn:hover {
  background-color: var(--brand-50) !important;
  color: var(--brand-600) !important;
}

/* ===== 空态 ===== */
.empty {
  padding: 36px 16px;
  text-align: center;
  color: var(--faint);
  font-size: 12.5px;
}
.empty .act {
  color: var(--brand-600);
  font-weight: 550;
  cursor: pointer;
}
</style>
