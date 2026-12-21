<template>
  <div class="dashboard-insight">
    <!-- 顶部摘要卡片 -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
      <div class="insight-card">
        <div class="ic-l">在线客户端</div>
        <div class="ic-v text-success">
          {{ health.onlineClients }}/{{ health.totalClients }}
        </div>
      </div>
      <div class="insight-card">
        <div class="ic-l">监控日志项</div>
        <div class="ic-v">{{ health.totalItems }}</div>
      </div>
      <div class="insight-card">
        <div class="ic-l">近期任务</div>
        <div class="ic-v">
          <span class="text-success">{{ health.tasksRecent.success }}</span>
          <span class="ic-sub"> / {{ health.tasksRecent.total }}</span>
        </div>
      </div>
      <div class="insight-card">
        <div class="ic-l">失败任务</div>
        <div class="ic-v" :class="health.tasksRecent.failed > 0 ? 'text-danger' : 'text-muted'">
          {{ health.tasksRecent.failed }}
        </div>
      </div>
    </div>

    <!-- 模板趋势 + 异常时间线 -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <!-- 模板趋势 -->
      <div class="panel-card">
        <h3 class="sec-t">Top 模板趋势</h3>
        <div v-if="loading" class="state-loading">
          <el-icon class="animate-spin"><Loading /></el-icon>
        </div>
        <div v-else-if="trends.length === 0" class="state-empty">
          暂无模板数据
        </div>
        <div v-else class="trend-list">
          <div
            v-for="(item, idx) in trends"
            :key="item.hash"
            class="trend-item"
          >
            <span class="rk" :class="idx < 3 ? 'on' : ''">{{ idx + 1 }}</span>
            <span
              class="trend-level-tag"
              :class="getLevelTagClass(item.level)"
            >{{ item.level || '-' }}</span>
            <div class="trend-content">
              <div class="trend-sample" :title="item.sample">
                {{ item.sample }}
              </div>
              <div class="bar">
                <i :style="{ width: Math.min(100, Math.round((item.count / Math.max(1, trends[0].count)) * 100)) + '%' }"></i>
              </div>
              <div class="trend-meta">
                {{ item.lastTime }} · 命中 {{ item.count.toLocaleString() }} 次
              </div>
            </div>
            <span class="trend-count">{{ item.count.toLocaleString() }}</span>
          </div>
        </div>
      </div>

      <!-- 异常事件时间线 -->
      <div class="panel-card">
        <h3 class="sec-t">异常事件时间线（{{ rangeLabel }}）</h3>
        <div v-if="loading" class="state-loading">
          <el-icon class="animate-spin"><Loading /></el-icon>
        </div>
        <div v-else-if="timeline.length === 0" class="state-empty">
          {{ rangeLabel }}内无异常事件
        </div>
        <div v-else class="tl-wrap">
          <div class="tl-line"></div>
          <div
            v-for="point in timeline"
            :key="point.timeBucket"
            class="timeline-point"
          >
            <span class="timeline-dot"></span>
            <span class="timeline-time mono">{{ point.timeBucket }}</span>
            <span class="timeline-count">
              <b class="text-danger">{{ point.count }}</b> 次异常
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- V2.2-06 异常概览 + 反馈自适应状态 -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div class="panel-card">
        <h3 class="sec-t">异常概览</h3>
        <div class="flex items-center gap-4 mb-3">
          <div class="anomaly-total" :class="anomaly.total > 0 ? 'text-danger' : 'text-success'">
            {{ anomaly.total }}
          </div>
          <div class="flex flex-wrap gap-2">
            <el-tag
              v-for="(count, type) in anomaly.byType"
              :key="type"
              size="small"
              :type="anomalyTagType(type)"
            >
              {{ anomalyTypeLabel(type) }} {{ count }}
            </el-tag>
            <span v-if="!anomaly.byType || !Object.keys(anomaly.byType).length" class="text-xs text-muted">
              无异常
            </span>
          </div>
        </div>
        <div v-if="anomaly.recent && anomaly.recent.length" class="space-y-1.5">
          <div
            v-for="item in anomaly.recent"
            :key="item.id"
            class="recent-row"
          >
            <span class="mono shrink-0">{{ formatBriefTime(item.time) }}</span>
            <span class="truncate" :title="item.description">{{ item.description }}</span>
          </div>
        </div>
      </div>

      <div class="panel-card">
        <h3 class="sec-t">阈值自适应</h3>
        <p class="hint-text">
          用户标记的误报会自动抬高对应模板的检测阈值，减少同类噪声。
        </p>
        <div class="fb-grid">
          <div class="fb-box fb-warn">
            <div class="fb-v">{{ feedback.falsePositive }}</div>
            <div class="fb-l">误报标记</div>
          </div>
          <div class="fb-box fb-ok">
            <div class="fb-v">{{ feedback.truePositive }}</div>
            <div class="fb-l">确认异常</div>
          </div>
          <div class="fb-box fb-gray">
            <div class="fb-v">{{ feedback.ignored }}</div>
            <div class="fb-l">已忽略</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 服务健康度总览 -->
    <div class="panel-card">
      <h3 class="sec-t">服务健康度总览</h3>
      <div v-if="health.clientHealth.length === 0" class="state-empty">
        暂无客户端数据
      </div>
      <div v-else class="flex flex-wrap gap-2">
        <div
          v-for="client in health.clientHealth"
          :key="client.id"
          class="client-badge"
          :class="client.online ? 'online' : 'offline'"
          :title="client.label"
        >
          <span class="indicator"></span>
          <span class="label">{{ client.label }}</span>
        </div>
      </div>
    </div>

    <!-- 时间范围切换 -->
    <div class="flex items-center gap-2 justify-end pt-2">
      <span class="text-xs text-muted">时间范围：</span>
      <el-radio-group v-model="timeRange" size="small" @change="loadInsight">
        <el-radio-button label="1h">1小时</el-radio-button>
        <el-radio-button label="6h">6小时</el-radio-button>
        <el-radio-button label="24h">24小时</el-radio-button>
        <el-radio-button label="7d">7天</el-radio-button>
      </el-radio-group>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Loading } from '@element-plus/icons-vue'
import { dashboardInsight } from '@/api/logs'

const emit = defineEmits(['loaded'])

const loading = ref(false)
const timeRange = ref('24h')
const trends = ref([])
const timeline = ref([])
const health = ref({
  totalClients: 0,
  onlineClients: 0,
  totalItems: 0,
  tasksRecent: { total: 0, success: 0, failed: 0 },
  clientHealth: [],
})
const anomaly = ref({ total: 0, byType: {}, recent: [] })
const feedback = ref({ falsePositive: 0, truePositive: 0, ignored: 0 })

const RANGE_LABELS = { '1h': '近 1 小时', '6h': '近 6 小时', '24h': '近 24 小时', '7d': '近 7 天' }

const rangeLabel = computed(() => RANGE_LABELS[timeRange.value] || '近 24 小时')

function formatBriefTime(t) {
  return t ? String(t).slice(5, 16) : '-'
}

function anomalyTypeLabel(type) {
  if (type === 'new') return '新增'
  if (type === 'disappear') return '消失'
  if (type === 'spike') return '突增'
  return type || '-'
}

function anomalyTagType(type) {
  if (type === 'new') return 'info'
  if (type === 'disappear') return 'warning'
  return 'danger'
}

async function loadInsight() {
  loading.value = true
  try {
    const { data: resp } = await dashboardInsight({ timeRange: timeRange.value })
    if (resp.code === 0 && resp.data) {
      trends.value = resp.data.templateTrends || []
      timeline.value = resp.data.errorTimeline || []
      health.value = resp.data.serviceHealth || {
        totalClients: 0, onlineClients: 0, totalItems: 0,
        tasksRecent: { total: 0, success: 0, failed: 0 },
        clientHealth: [],
      }
      // V2.2-06 异常概览与反馈统计（后端可能未实现时降级为空）
      anomaly.value = resp.data.anomalyOverview || { total: 0, byType: {}, recent: [] }
      feedback.value = resp.data.feedbackStats || { falsePositive: 0, truePositive: 0, ignored: 0 }
    }
  } catch (err) {
    console.error('DashboardInsight 加载失败:', err)
  } finally {
    loading.value = false
    emit('loaded')
  }
}

function getLevelTagClass(level) {
  switch (level) {
    case 'ERROR':
    case 'FATAL':
      return 'tag-danger'
    case 'WARN':
      return 'tag-warning'
    case 'INFO':
      return 'tag-success'
    default:
      return 'tag-default'
  }
}

onMounted(() => {
  loadInsight()
})
</script>

<style scoped>
.dashboard-insight {
  padding: 0;
}

/* ===== KPI 摘要卡 ===== */
.insight-card {
  background: var(--bg-card);
  border-radius: var(--radius);
  border: 1px solid var(--border-card);
  box-shadow: var(--shadow-card);
  padding: 12px 16px;
  text-align: center;
}
.ic-l {
  font-size: var(--fs-sm);
  color: var(--muted);
  font-weight: 500;
}
.ic-v {
  margin-top: 4px;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.25;
  color: var(--ink);
  font-variant-numeric: tabular-nums;
}
.ic-sub {
  font-size: var(--fs-sm);
  font-weight: 500;
  color: var(--faint);
}

/* ===== 面板卡 ===== */
.panel-card {
  background: var(--bg-card);
  border-radius: var(--radius);
  border: 1px solid var(--border-card);
  box-shadow: var(--shadow-card);
  padding: 16px 18px;
}
.panel-card .sec-t {
  margin-bottom: 12px;
}

.state-loading {
  display: flex;
  justify-content: center;
  padding: 24px 0;
  color: var(--brand-500);
  font-size: 22px;
}
.state-empty {
  text-align: center;
  color: var(--muted);
  font-size: var(--fs-base);
  padding: 24px 0;
}

/* ===== 模板趋势 ===== */
.trend-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.trend-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border-radius: var(--radius-sm);
  transition: background var(--transition-fast);
}
.trend-item:hover {
  background: var(--bg-card-hover);
}
.trend-level-tag {
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 6px;
  flex-shrink: 0;
  font-weight: 550;
}
.tag-danger { background: var(--danger-bg); color: var(--danger); }
.tag-warning { background: var(--warn-bg); color: var(--warn); }
.tag-success { background: var(--ok-bg); color: var(--ok); }
.tag-default { background: var(--bg-card-muted); color: var(--muted); }
.trend-content {
  flex: 1;
  min-width: 0;
}
.trend-sample {
  font-size: var(--fs-sm);
  color: var(--ink-2);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.trend-content .bar {
  margin-top: 4px;
  flex: none;
}
.trend-meta {
  font-size: 10.5px;
  color: var(--muted);
  margin-top: 2px;
}
.trend-count {
  font-size: var(--fs-sm);
  font-weight: 700;
  color: var(--ink);
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}

/* ===== 异常时间线 ===== */
.tl-wrap {
  position: relative;
  padding-left: 16px;
}
.tl-line {
  position: absolute;
  left: 5px;
  top: 10px;
  bottom: 10px;
  width: 2px;
  border-radius: 2px;
  background: var(--line);
}
.timeline-point {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 5px 0;
  position: relative;
}
.timeline-dot {
  position: absolute;
  left: -16px;
  top: 50%;
  transform: translateY(-50%);
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid #fff;
  background: var(--brand-500);
  flex-shrink: 0;
}
.timeline-time {
  color: var(--muted);
  min-width: 70px;
  font-size: 11.5px;
}
.timeline-count {
  color: var(--muted);
  font-size: var(--fs-sm);
}
.timeline-count b {
  font-variant-numeric: tabular-nums;
}

/* ===== 异常概览 ===== */
.anomaly-total {
  font-size: 26px;
  font-weight: 700;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
}
.recent-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: var(--fs-sm);
}
.recent-row .mono {
  color: var(--muted);
}
.recent-row .truncate {
  color: var(--ink-2);
}

/* ===== 阈值自适应 ===== */
.hint-text {
  font-size: var(--fs-sm);
  color: var(--muted);
  margin: 0 0 12px;
}
.fb-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  text-align: center;
}
.fb-box {
  border-radius: var(--radius-sm);
  padding: 8px 6px;
}
.fb-v {
  font-size: 18px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}
.fb-l {
  font-size: 10.5px;
  color: var(--muted);
  margin-top: 2px;
}
.fb-warn { background: var(--warn-bg); }
.fb-warn .fb-v { color: var(--warn); }
.fb-ok { background: var(--ok-bg); }
.fb-ok .fb-v { color: var(--ok); }
.fb-gray { background: var(--bg-card-muted); }
.fb-gray .fb-v { color: var(--ink-3); }

/* ===== 服务健康度 ===== */
.client-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 11px;
  border: 1px solid var(--line);
  max-width: 180px;
  background: var(--bg-card);
}
.client-badge.online { background: var(--ok-bg); border-color: var(--ok-bg); }
.client-badge.offline { background: var(--danger-bg); border-color: var(--danger-bg); }
.client-badge .indicator {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}
.client-badge.online .indicator { background: var(--ok); }
.client-badge.offline .indicator { background: var(--danger); }
.client-badge .label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--ink-2);
  font-family: var(--mono);
}
</style>
