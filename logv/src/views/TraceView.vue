<template>
  <div class="trace-view">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l">
        <h2 data-testid="trace-title">日志链路追踪</h2>
        <p class="desc" data-testid="trace-subtitle">根据 TraceId 跨节点聚合调用链日志，支持分组视图与瀑布视图</p>
      </div>
    </div>

    <!-- 检索条件 -->
    <div class="filter-bar trace-filter">
      <div class="tf-field tf-id">
        <label>Trace ID</label>
        <input
          v-model="form.traceId"
          type="text"
          placeholder="输入要追踪的 traceId"
          data-testid="trace-id-input"
        />
      </div>
      <div class="tf-field">
        <label>日期</label>
        <input
          v-model="form.date"
          type="date"
          @change="form.date = $event.target.value.replace(/-/g, '')"
        />
      </div>
      <div class="tf-field">
        <label>客户端</label>
        <select v-model="form.client" @change="onClientChange">
          <option :value="0">全部客户端（并发检索）</option>
          <option v-for="c in clients" :key="c.id" :value="c.id">{{ c.ip }}:{{ c.port }}</option>
        </select>
      </div>
      <div class="tf-field">
        <label>日志项</label>
        <select v-model="form.item" :disabled="itemsLoading">
          <option :value="null" disabled>{{ itemsLoading ? '加载中...' : '选择日志项' }}</option>
          <option v-for="it in items" :key="it.id" :value="it.id">{{ it.itemName }}</option>
        </select>
      </div>
      <label class="regex-check">
        <input type="checkbox" v-model="form.regex" />
        <span>正则匹配<em>把 traceId 作为正则表达式</em></span>
      </label>
      <div class="sp">
        <button class="t-act g" @click="resetForm">清空</button>
        <el-button type="primary" :disabled="loading" data-testid="trace-submit" @click="onTrace">
          <svg v-if="!loading" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M9 19l-7-7 7-7M15 5l7 7-7 7"/>
          </svg>
          <svg v-else class="spin" width="16" height="16" viewBox="0 0 24 24" fill="none">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
          </svg>
          追踪调用链
        </el-button>
      </div>
    </div>

    <!-- 结果卡 -->
    <el-card v-if="result" shadow="never" class="result-card" data-testid="trace-result">
      <div class="result-tabs">
        <button
          class="rtab"
          :class="{ on: resultViewType === 'node' }"
          data-testid="trace-view-node"
          @click="resultViewType = 'node'"
        >
          节点分组
        </button>
        <button
          class="rtab"
          :class="{ on: resultViewType === 'waterfall' }"
          data-testid="trace-view-waterfall"
          @click="resultViewType = 'waterfall'"
        >
          瀑布视图
        </button>
      </div>

      <!-- 节点分组视图 -->
      <div v-if="resultViewType === 'node'">
        <div class="sec-t">命中概览</div>
        <div class="meta-line">
          <span>TraceId <code>{{ result.traceId }}</code></span>
          <span>共 <b>{{ result.Total }}</b> 行命中</span>
          <span>涉及 <b>{{ result.Nodes }}</b> 个节点</span>
          <span>展示 <b>{{ result.Results.length }}</b> 个节点</span>
        </div>

        <div v-if="result.Results.length === 0" class="empty">
          未找到匹配 traceId 的日志行，<span class="act" @click="resetForm">重新检索</span>
        </div>

        <div v-for="group in result.Results" :key="group.Node" class="node-group">
          <div class="node-head">
            <span class="pill p-brand">{{ group.Node }}</span>
            <span class="node-count">{{ group.Count }} 行</span>
          </div>
          <div class="log-box">
            <div
              v-for="(line, idx) in group.Lines"
              :key="idx"
              class="log-line"
              :class="getLineClass(line)"
            >
              <span class="ln">{{ idx + 1 }}</span>
              <span class="lc">{{ line }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 瀑布视图 -->
      <div v-if="resultViewType === 'waterfall'">
        <TraceWaterfallView
          :trace-id="form.traceId.trim()"
          :date="form.date"
          :item="form.item"
          :client="form.client"
          :max-per-node="5000"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { queryLogClients, queryItemsByClient, traceLogs } from '@/api/logs'
import TraceWaterfallView from '@/components/TraceWaterfallView.vue'

const route = useRoute()

const clients = ref([])
const items = ref([])
const itemsLoading = ref(false)
const loading = ref(false)
const result = ref(null)
const resultViewType = ref('node')

const form = reactive({
  traceId: '',
  date: '',
  client: 0,
  item: null,
  regex: false,
})

onMounted(() => {
  loadClients()
  applyRouteQuery()
})

function applyRouteQuery() {
  const q = route.query
  if (!q) return
  if (q.traceId) form.traceId = String(q.traceId)
  if (q.date) form.date = String(q.date)
  if (q.client) form.client = Number(q.client)
  if (q.item) form.item = Number(q.item)
  if (q.regex === '1' || q.regex === 'true') form.regex = true
  // 如果 URL query 已包含所有必要参数，自动发起追踪
  if (form.traceId && form.date && form.item) {
    onTrace()
  }
}

async function loadClients() {
  try {
    const { data } = await queryLogClients()
    clients.value = data.data || []
  } catch {
    /* ignore */
  }
}

async function onClientChange() {
  form.item = null
  itemsLoading.value = true
  try {
    if (form.client && form.client !== 0) {
      const { data } = await queryItemsByClient(form.client)
      items.value = data.data || []
    } else {
      items.value = []
    }
  } catch {
    items.value = []
  } finally {
    itemsLoading.value = false
  }
}

function resetForm() {
  form.traceId = ''
  form.date = ''
  form.client = 0
  form.item = null
  form.regex = false
  result.value = null
}

async function onTrace() {
  if (!form.traceId.trim()) {
    ElMessage.warning('请输入 traceId')
    return
  }
  if (!form.date) {
    ElMessage.warning('请选择日期')
    return
  }
  if (!form.item) {
    ElMessage.warning('请选择日志项')
    return
  }
  loading.value = true
  result.value = null
  try {
    const { data } = await traceLogs({
      traceId: form.traceId.trim(),
      date: form.date,
      client: form.client || 0,
      item: form.item,
      regex: form.regex,
    })
    if (data.code && data.code !== 0) {
      ElMessage.error(data.msg || '追踪失败')
      return
    }
    result.value = data.data || { traceId: form.traceId, Nodes: 0, Total: 0, Results: [] }
    if (result.value.Total === 0) {
      ElMessage.info('未找到匹配该 traceId 的日志行')
    } else {
      ElMessage.success(`追踪完成，共 ${result.value.Total} 行`)
    }
  } catch {
    ElMessage.error('追踪请求失败，请确认服务端已启动')
  } finally {
    loading.value = false
  }
}

function getLineClass(line) {
  if (!line) return ''
  const upper = line.toUpperCase()
  if (upper.includes('ERROR') || upper.includes('FATAL')) return 'lv-error'
  if (upper.includes('WARN')) return 'lv-warn'
  if (upper.includes('DEBUG')) return 'lv-debug'
  if (upper.includes('INFO')) return 'lv-info'
  return 'lv-muted'
}
</script>

<style scoped>
.trace-filter {
  align-items: flex-end;
  gap: 12px 14px;
}
.tf-field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 170px;
}
.tf-id {
  flex: 1 1 260px;
}
.tf-field label {
  font-size: var(--fs-sm);
  font-weight: 550;
  color: var(--muted);
}
.tf-field input,
.tf-field select {
  height: 36px;
  padding: 0 11px;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: var(--panel);
  color: var(--ink);
  font: inherit;
  outline: none;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}
.tf-field input:focus,
.tf-field select:focus {
  border-color: var(--brand-500);
  box-shadow: 0 0 0 3px var(--brand-50);
}
.tf-field input:disabled,
.tf-field select:disabled {
  color: var(--faint);
  background: var(--panel-soft);
}
.regex-check {
  display: flex;
  align-items: center;
  gap: 7px;
  padding-bottom: 8px;
  cursor: pointer;
  user-select: none;
}
.regex-check input {
  width: 14px;
  height: 14px;
  accent-color: var(--brand-600);
}
.regex-check span {
  font-size: var(--fs-base);
  color: var(--ink-2);
}
.regex-check em {
  font-style: normal;
  color: var(--faint);
  margin-left: 4px;
  font-size: var(--fs-xs);
}
.spin {
  animation: spin 0.9s linear infinite;
}
@keyframes spin {
  to { transform: rotate(360deg); }
}

.result-card {
  margin-top: 4px;
}
.result-tabs {
  display: flex;
  gap: 24px;
  border-bottom: 1px solid var(--line);
  margin-bottom: 14px;
}
.rtab {
  padding: 0 2px 10px;
  border: 0;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  background: none;
  cursor: pointer;
  font-size: var(--fs-md);
  font-weight: 550;
  color: var(--muted);
  transition: color var(--transition-fast), border-color var(--transition-fast);
}
.rtab:hover {
  color: var(--ink-2);
}
.rtab.on {
  color: var(--brand-600);
  border-bottom-color: var(--brand-600);
}
.meta-line {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 18px;
  margin-bottom: 14px;
  font-size: var(--fs-base);
  color: var(--ink-2);
}
.meta-line b {
  color: var(--ink);
  font-variant-numeric: tabular-nums;
}
.meta-line code {
  font-family: var(--mono);
  background: var(--line-2);
  color: var(--brand-700);
  border-radius: 4px;
  padding: 1px 6px;
}
.node-group {
  margin-bottom: 16px;
}
.node-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.node-count {
  font-size: var(--fs-sm);
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.log-box {
  max-height: 400px;
  overflow: auto;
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
</style>
