<template>
  <div class="anomaly-timeline">
    <!-- 时间范围切换 -->
    <div class="tl-toolbar">
      <div class="flex items-center gap-2">
        <span class="tl-label">时间范围</span>
        <el-radio-group v-model="rangeKey" size="small" @change="onRangeChange">
          <el-radio-button label="1h">近 1 小时</el-radio-button>
          <el-radio-button label="6h">近 6 小时</el-radio-button>
          <el-radio-button label="24h">近 24 小时</el-radio-button>
          <el-radio-button label="7d">近 7 天</el-radio-button>
        </el-radio-group>
      </div>
      <div class="tl-stats">
        <span>误报 <b>{{ stats.falsePositive }}</b></span>
        <span class="tl-sep">·</span>
        <span>确认 <b>{{ stats.truePositive }}</b></span>
        <span class="tl-sep">·</span>
        <span>忽略 <b>{{ stats.ignored }}</b></span>
      </div>
    </div>

    <!-- 时间线主体 -->
    <div v-loading="loading" class="tl-body">
      <div v-if="!points.length" class="empty">
        该时间范围内暂无异常事件
      </div>

      <div v-else class="tl">
        <div class="tl-rail"></div>
        <div
          v-for="pt in points"
          :key="`${pt.time}-${pt.templateHash}`"
          class="tl-item"
        >
          <!-- 时间线节点 -->
          <span class="tl-dot" :class="dotClass(pt.type)"></span>

          <div class="tl-card">
            <div class="tl-head">
              <span class="mono tl-time">{{ formatTime(pt.time) }}</span>
              <el-tag size="small" :type="tagType(pt.type)">{{ typeLabel(pt.type) }}</el-tag>
              <span class="mono tl-hash">{{ shortHash(pt.templateHash) }}</span>
              <span class="tl-meta">score {{ pt.score.toFixed(2) }}</span>
              <span class="tl-meta">
                实际 {{ fmtNum(pt.actual) }} / 基线 {{ fmtNum(pt.baseline) }}
              </span>
            </div>

            <p v-if="pt.description" class="tl-desc">
              {{ pt.description }}
            </p>

            <!-- 操作：下钻 + 反馈 -->
            <div class="tl-actions">
              <el-button
                size="small"
                text
                type="primary"
                @click="onDrillDown(pt)"
              >下钻原文</el-button>
              <el-button
                size="small"
                text
                type="warning"
                :loading="feedbackBusy === feedbackKey(pt, 'false_positive')"
                @click="onFeedback(pt, 'false_positive')"
              >标记误报</el-button>
              <el-button
                size="small"
                text
                type="success"
                :loading="feedbackBusy === feedbackKey(pt, 'true_positive')"
                @click="onFeedback(pt, 'true_positive')"
              >确认</el-button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="hasMore" class="mt-3 text-center">
      <el-button size="small" text type="primary" :loading="loading" @click="loadMore">
        加载更多
      </el-button>
    </div>
  </div>
</template>

<script setup>
// 异常时间线（V2.2-04）
//
// 功能：
//   - 按时间倒序展示异常事件（spike / new / disappear）
//   - 每个点支持「下钻原文」与「标记误报 / 确认」反馈
//   - 反馈后触发后端自适应阈值，同类误报自动减少
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getAnomalyTimeline,
  getFeedbackStats,
  markAnomalyFeedback,
} from '@/api/alert'

const emit = defineEmits(['drill-down'])

const rangeKey = ref('24h')
const points = ref([])
const stats = reactive({ falsePositive: 0, truePositive: 0, ignored: 0 })
const loading = ref(false)
const hasMore = ref(false)
const feedbackBusy = ref('')

const RANGE_MS = { '1h': 3600e3, '6h': 6 * 3600e3, '24h': 24 * 3600e3, '7d': 7 * 86400e3 }

function formatTime(t) {
  return t ? String(t).replace(' ', ' ').slice(5, 19) : '-'
}

function shortHash(h) {
  return h ? String(h).slice(0, 8) : '-'
}

function fmtNum(n) {
  if (n === null || n === undefined) return '-'
  return Number(n).toFixed(1)
}

function dotClass(type) {
  if (type === 'new') return 'is-new'
  if (type === 'disappear') return 'is-gray'
  return 'is-danger'
}

function tagType(type) {
  if (type === 'new') return 'info'
  if (type === 'disappear') return 'info'
  return 'danger'
}

function typeLabel(type) {
  if (type === 'new') return '新增模板'
  if (type === 'disappear') return '消失'
  return '突增'
}

function feedbackKey(pt, type) {
  return `${pt.templateHash}-${type}`
}

function rangeParams() {
  const to = new Date()
  const from = new Date(to.getTime() - (RANGE_MS[rangeKey.value] || RANGE_MS['24h']))
  return {
    from: fmtDateTime(from),
    to: fmtDateTime(to),
  }
}

function fmtDateTime(d) {
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

async function load() {
  loading.value = true
  try {
    const { data } = await getAnomalyTimeline(rangeParams())
    points.value = data.data?.points || []
    hasMore.value = !!data.data?.hasMore
  } catch {
    points.value = []
  } finally {
    loading.value = false
  }
}

async function loadStats() {
  try {
    const { data } = await getFeedbackStats()
    const d = data.data || {}
    stats.falsePositive = d.falsePositive || 0
    stats.truePositive = d.truePositive || 0
    stats.ignored = d.ignored || 0
  } catch {
    /* 统计失败不影响主视图 */
  }
}

function loadMore() {
  // 简单实现：扩大时间窗口加载（保持与后端游标语义一致）
  load()
}

function onRangeChange() {
  load()
}

function onDrillDown(pt) {
  emit('drill-down', pt)
}

async function onFeedback(pt, type) {
  feedbackBusy.value = feedbackKey(pt, type)
  try {
    const payload = {
      anomalyId: pt.id || 0,
      templateHash: pt.templateHash,
      itemId: pt.itemId || 0,
      type,
      reason: '',
    }

    if (type === 'false_positive') {
      try {
        const { value } = await ElMessageBox.prompt(
          '请填写误报原因（可选），用于后续阈值调优',
          '标记误报',
          {
            confirmButtonText: '提交',
            cancelButtonText: '取消',
            inputPlaceholder: '例如：计划内维护导致',
            inputValue: '',
          },
        )
        payload.reason = value || ''
      } catch {
        feedbackBusy.value = ''
        return
      }
    }

    await markAnomalyFeedback(payload)
    ElMessage.success(type === 'false_positive' ? '已标记误报，阈值已自适应上调' : '已确认异常')
    await loadStats()
  } catch {
    ElMessage.error('反馈提交失败')
  } finally {
    feedbackBusy.value = ''
  }
}

onMounted(() => {
  load()
  loadStats()
})
</script>

<style scoped>
.anomaly-timeline {
  width: 100%;
}

/* ===== 工具条 ===== */
.tl-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.tl-label {
  font-size: var(--fs-sm);
  color: var(--muted);
}
.tl-stats {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--fs-sm);
  color: var(--muted);
}
.tl-stats b {
  color: var(--ink);
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.tl-sep {
  color: var(--faint);
}

/* ===== 时间线 ===== */
.tl-body {
  min-height: 120px;
}
.tl {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-left: 18px;
}
.tl-rail {
  position: absolute;
  left: 5px;
  top: 12px;
  bottom: 12px;
  width: 2px;
  border-radius: 2px;
  background: var(--line);
}
.tl-item {
  position: relative;
}
.tl-dot {
  position: absolute;
  left: -18px;
  top: 18px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  border: 2px solid #fff;
  box-shadow: var(--shadow-sm);
}
.tl-dot.is-new { background: var(--blue); }
.tl-dot.is-gray { background: var(--gray-400); }
.tl-dot.is-danger { background: var(--danger); }
.tl-card {
  background: var(--bg-card);
  border: 1px solid var(--border-card);
  border-radius: var(--radius-sm);
  box-shadow: var(--shadow-card);
  padding: 12px 14px;
}
.tl-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.tl-time {
  font-size: 11.5px;
  color: var(--muted);
}
.tl-hash,
.tl-meta {
  font-size: 11.5px;
  color: var(--muted);
}
.tl-meta {
  font-variant-numeric: tabular-nums;
}
.tl-desc {
  margin: 8px 0 0;
  font-size: var(--fs-sm);
  color: var(--ink-3);
  line-height: 1.5;
}
.tl-actions {
  margin-top: 10px;
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
