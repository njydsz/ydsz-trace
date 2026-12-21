<template>
  <div class="alerts-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l head-ico-wrap">
        <span class="col-ico"><el-icon :size="16"><Bell /></el-icon></span>
        <div>
          <h2>智能日志预警</h2>
          <p class="desc">配置日志告警规则，自动检测异常并推送通知</p>
        </div>
      </div>
    </div>

    <!-- 配额摘要 -->
    <div class="quota">
      <span class="pill p-brand"><span class="d"></span>启用规则 · {{ quota.enabled }}</span>
      <span class="pill p-green"><span class="d"></span>近 24h 触发 · {{ quota.firedToday }}</span>
      <span class="pill p-red"><span class="d"></span>近 24h 失败 · {{ quota.failedToday }}</span>
      <el-button :icon="Refresh" size="small" @click="loadQuota">刷新摘要</el-button>
    </div>

    <el-tabs v-model="activeTab" class="alerts-tabs">
      <!-- 规则 -->
      <el-tab-pane label="日志预警规则" name="rules">
        <div class="filter-bar">
          <el-select
            v-model="ruleForm.itemId"
            placeholder="选择日志项"
            class="item-select"
            :loading="itemsLoading"
          >
            <el-option v-for="it in items" :key="it.id" :label="it.itemName" :value="it.id" />
          </el-select>
          <div class="sp">
            <el-button :icon="Refresh" @click="loadRules">刷新</el-button>
            <el-button type="primary" :icon="Plus" @click="onAddRule">新增规则</el-button>
          </div>
        </div>

        <el-table :data="rules" v-loading="loading" stripe border>
          <el-table-column prop="id" label="ID" width="70" align="right" class-name="num" />
          <el-table-column prop="name" label="名称" min-width="140" show-overflow-tooltip />
          <el-table-column label="日志项" min-width="140" show-overflow-tooltip>
            <template #default="{ row }">
              <span>{{ row.itemName || '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="匹配条件" min-width="220" show-overflow-tooltip>
            <template #default="{ row }">
              <span>{{ ruleSummary(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="阈值" width="90" align="right" class-name="num">
            <template #default="{ row }">
              <span>≥ {{ row.threshold }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="intervalSec" label="评估间隔" width="110" align="right" class-name="num">
            <template #default="{ row }"><span>{{ row.intervalSec }}s</span></template>
          </el-table-column>
          <el-table-column prop="lastFired" label="最近触发" width="170" />
          <el-table-column label="启用" width="90" align="center">
            <template #default="{ row }">
              <el-switch
                :model-value="row.enabled === 1"
                @change="onToggle(row)"
              />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="280" fixed="right">
            <template #default="{ row }">
              <div class="t-acts">
                <button class="t-act g" @click="onAIDiagnose(row)"><el-icon class="t-ico"><MagicStick /></el-icon>AI 诊断</button>
                <button class="t-act g" @click="onTestFire(row)"><el-icon class="t-ico"><Promotion /></el-icon>测试触发</button>
                <button class="t-act" @click="onEditRule(row)"><el-icon class="t-ico"><Edit /></el-icon>编辑</button>
                <button class="t-act red" @click="onDeleteRule(row)"><el-icon class="t-ico"><Delete /></el-icon>删除</button>
              </div>
            </template>
          </el-table-column>
          <template #empty>
            <div class="empty">暂无预警规则，<span class="act" @click="onAddRule">新增规则</span></div>
          </template>
        </el-table>

        <div class="page-bar">
          <el-pagination
            v-model:current-page="pageNo"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50]"
            :total="total"
            layout="total, sizes, prev, pager, next"
            background
            @current-change="loadRules"
            @size-change="loadRules"
          />
        </div>
      </el-tab-pane>

      <!-- 投递记录 -->
      <el-tab-pane label="预警投递记录" name="events">
        <div class="filter-bar">
          <el-select
            v-model="eventStatusFilter"
            placeholder="全部状态"
            clearable
            class="status-select"
            @change="loadEvents"
          >
            <el-option label="成功" value="ok" />
            <el-option label="失败" value="fail" />
          </el-select>
          <div class="sp">
            <el-button :icon="Refresh" @click="loadEvents">刷新</el-button>
          </div>
        </div>

        <el-table :data="events" v-loading="eventsLoading" stripe border>
          <el-table-column prop="id" label="ID" width="70" align="right" class-name="num" />
          <el-table-column prop="ruleName" label="规则" min-width="140" show-overflow-tooltip />
          <el-table-column prop="matchCount" label="命中" width="90" align="right" class-name="num" />
          <el-table-column label="状态" width="100" align="center">
            <template #default="{ row }">
              <el-tag :type="row.status === 'ok' ? 'success' : 'danger'" effect="light" round>
                {{ row.status === 'ok' ? '成功' : '失败' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="httpCode" label="HTTP" width="90" align="right" class-name="num" />
          <el-table-column prop="sampleText" label="样本" min-width="220" show-overflow-tooltip />
          <el-table-column prop="errorMsg" label="错误" min-width="180" show-overflow-tooltip />
          <el-table-column prop="firedTime" label="触发时间" width="170" />
          <el-table-column label="操作" width="90" fixed="right" align="center">
            <template #default="{ row }">
              <button class="t-act red" @click="onDeleteEvent(row)">删除</button>
            </template>
          </el-table-column>
          <template #empty>
            <div class="empty">暂无投递记录</div>
          </template>
        </el-table>

        <div class="page-bar">
          <el-pagination
            v-model:current-page="eventPageNo"
            v-model:page-size="eventPageSize"
            :page-sizes="[10, 20, 50]"
            :total="eventTotal"
            layout="total, sizes, prev, pager, next"
            background
            @current-change="loadEvents"
            @size-change="loadEvents"
          />
        </div>
      </el-tab-pane>

      <el-tab-pane label="异常时间线" name="timeline">
        <AnomalyTimeline @drill-down="onTimelineDrillDown" />
      </el-tab-pane>

      <el-tab-pane label="静默窗口" name="maintenance">
        <MaintenanceWindowConfig />
      </el-tab-pane>
    </el-tabs>

    <!-- 新增/编辑规则 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑规则' : '新增规则'" width="560px">
      <el-form :model="form" label-width="100px">
        <div class="sec-t">基本信息</div>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="如: ERROR 过多告警" />
        </el-form-item>
        <el-form-item label="日志项" required>
          <el-select v-model="form.itemId" placeholder="选择日志项" style="width: 100%">
            <el-option v-for="it in items" :key="it.id" :label="it.itemName" :value="it.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="客户端">
          <el-select v-model="form.clientId" placeholder="全部客户端" clearable style="width: 100%">
            <el-option label="全部客户端（聚合）" :value="0" />
            <el-option v-for="c in clients" :key="c.id" :label="`${c.ip}:${c.port}`" :value="c.id" />
          </el-select>
        </el-form-item>

        <div class="sec-t">触发条件</div>
        <el-form-item label="关键词">
          <el-input v-model="form.keyWord" placeholder="匹配的关键字或正则表达式" />
        </el-form-item>
        <el-form-item label="正则模式">
          <el-switch v-model="form.regex" active-text="正则" inactive-text="包含" />
        </el-form-item>
        <el-form-item label="日志级别">
          <el-select v-model="form.level" placeholder="不过滤" clearable style="width: 100%">
            <el-option v-for="lv in ['DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL']" :key="lv" :label="lv" :value="lv" />
          </el-select>
        </el-form-item>
        <el-form-item label="触发阈值">
          <el-input-number v-model="form.threshold" :min="1" :max="10000" />
          <span class="hint-inline">命中达到该数量触发</span>
        </el-form-item>
        <el-form-item label="评估间隔(秒)">
          <el-input-number v-model="form.intervalSec" :min="60" :max="86400" />
        </el-form-item>

        <div class="sec-t">通知配置</div>
        <el-form-item label="通知渠道">
          <el-select v-model="form.channel" placeholder="选择渠道" style="width: 100%">
            <el-option v-for="ch in channels" :key="ch.id" :label="ch.name" :value="ch.id">
              <span>{{ ch.name }}</span>
              <span class="hint-inline">{{ ch.desc }}</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="Webhook" required>
          <el-input v-model="form.webhookUrl" placeholder="https://your-webhook/hook">
            <template #append>
              <el-button
                :loading="channelTesting"
                :disabled="!form.webhookUrl || !form.channel"
                @click="onTestChannel"
              >
                测试
              </el-button>
            </template>
          </el-input>
          <div class="hint">钉钉/企微开启加签时，在 URL 后附加 <code>&secret=SECxxx</code></div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="onSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
/**
 * 智能日志预警页：规则管理 (CRUD / toggle / test-fire) + 投递事件历史。
 */
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Plus, Promotion, Delete, Edit, Bell, MagicStick } from '@element-plus/icons-vue'
import {
  listRules, addRule, updateRule, deleteRule, toggleRule, testFireRule,
  listEvents, deleteEvent, getQuota, listChannels, testChannel,
} from '@/api/alert'
import { queryAllItems } from '@/api/item'
import { queryAllClients } from '@/api/client'
import AnomalyTimeline from '@/components/AnomalyTimeline.vue'
import MaintenanceWindowConfig from '@/components/MaintenanceWindowConfig.vue'

const activeTab = ref('rules')
const rules = ref([])
const events = ref([])
const items = ref([])
const clients = ref([])
const quota = ref({ enabled: 0, firedToday: 0, failedToday: 0 })

const loading = ref(false)
const eventsLoading = ref(false)
const itemsLoading = ref(false)

const pageNo = ref(1)
const pageSize = ref(20)
const total = ref(0)
const eventPageNo = ref(1)
const eventPageSize = ref(20)
const eventTotal = ref(0)
const eventStatusFilter = ref('')

const dialogVisible = ref(false)
const editingId = ref(null)

const ruleForm = reactive({ itemId: null })
const form = reactive({
  name: '',
  itemId: null,
  clientId: 0,
  keyWord: '',
  regex: false,
  level: '',
  threshold: 10,
  intervalSec: 300,
  webhookUrl: '',
  channel: 'webhook',
})

// 支持的通知渠道（V2.2-05）
const channels = ref([])
const channelTesting = ref(false)

const router = useRouter()

async function loadRules() {
  loading.value = true
  try {
    const { data } = await listRules({ pageNo: pageNo.value, pageSize: pageSize.value })
    if (data && data.code === 0) {
      const p = data.data || {}
      rules.value = p.list || []
      total.value = p.totalCount || 0
    }
  } finally {
    loading.value = false
  }
}

async function loadEvents() {
  eventsLoading.value = true
  try {
    const { data } = await listEvents({
      pageNo: eventPageNo.value,
      pageSize: eventPageSize.value,
      status: eventStatusFilter.value,
    })
    if (data && data.code === 0) {
      const p = data.data || {}
      events.value = p.list || []
      eventTotal.value = p.totalCount || 0
    }
  } finally {
    eventsLoading.value = false
  }
}

async function loadQuota() {
  const { data } = await getQuota()
  if (data && data.code === 0) {
    quota.value = data.data || { enabled: 0, firedToday: 0, failedToday: 0 }
  }
}

function ruleSummary(r) {
  const parts = []
  const isRegex = r.regex === 1 || r.regex === true
  if (r.keyWord) parts.push(isRegex ? `[正则] ${r.keyWord}` : r.keyWord)
  if (r.level) parts.push(`[${r.level}]`)
  return parts.length ? parts.join(' ') : '—'
}

function onAddRule() {
  editingId.value = null
  Object.assign(form, {
    name: '', itemId: ruleForm.itemId || null, clientId: 0,
    keyWord: '', regex: false, level: '',
    threshold: 10, intervalSec: 300, webhookUrl: '',
  })
  dialogVisible.value = true
}

async function onEditRule(row) {
  editingId.value = row.id
  Object.assign(form, {
    name: row.name,
    itemId: row.itemId,
    clientId: row.clientId || 0,
    keyWord: row.keyWord || '',
    regex: !!row.regex,
    level: row.level || '',
    threshold: row.threshold || 10,
    intervalSec: row.intervalSec || 300,
    webhookUrl: row.webhookUrl || '',
    channel: row.channel || 'webhook',
  })
  dialogVisible.value = true
}

async function onSubmit() {
  if (!form.name) return ElMessage.warning('请输入规则名称')
  if (!form.itemId) return ElMessage.warning('请选择日志项')
  if (!form.webhookUrl) return ElMessage.warning('请输入 webhook URL')
  try {
    if (editingId.value) {
      await updateRule(editingId.value, { ...form })
      ElMessage.success('更新成功')
    } else {
      await addRule({ ...form })
      ElMessage.success('新增成功')
    }
    dialogVisible.value = false
    loadRules()
  } catch {
    ElMessage.error('操作失败')
  }
}

async function onToggle(row) {
  const next = row.enabled === 1 ? 0 : 1
  await toggleRule(row.id, next)
  row.enabled = next
  ElMessage.success(next ? '已启用' : '已禁用')
}

async function onTestFire(row) {
  try {
    await ElMessageBox.confirm(`手动触发规则 ${row.name} 一次`, '测试触发', { type: 'info' })
  } catch {
    return
  }
  await testFireRule(row.id)
  ElMessage.success('已提交测试，请稍后查看投递记录')
}

async function onDeleteRule(row) {
  try {
    await ElMessageBox.confirm(`确认删除规则 ${row.name}？`, '删除规则', { type: 'warning' })
  } catch {
    return
  }
  await deleteRule(row.id)
  ElMessage.success('删除成功')
  loadRules()
}

async function onDeleteEvent(row) {
  try {
    await ElMessageBox.confirm('确认删除该投递记录？', '删除', { type: 'warning' })
  } catch {
    return
  }
  await deleteEvent(row.id)
  ElMessage.success('删除成功')
  loadEvents()
}

// onAIDiagnose 跳转对话工作台并携带告警规则 ID，预填首轮诊断问题。
function onAIDiagnose(row) {
  router.push({
    path: '/conversation',
    query: { alertId: String(row.id), ruleName: row.name || '' },
  })
}

// 加载支持的通知渠道清单
async function loadChannels() {
  try {
    const { data } = await listChannels()
    channels.value = data.data?.channels || []
  } catch {
    // 渠道清单加载失败时回退到基础选项，不阻塞主流程
    channels.value = [
      { id: 'webhook', name: '通用 Webhook', desc: 'POST JSON' },
      { id: 'dingtalk', name: '钉钉群机器人', desc: '' },
      { id: 'wecom', name: '企业微信机器人', desc: '' },
      { id: 'feishu', name: '飞书群机器人', desc: '' },
      { id: 'email', name: '邮件（SMTP）', desc: '' },
    ]
  }
}

// 渠道连通性测试（V2.2-05）：真实发一条测试消息并展示结果
async function onTestChannel() {
  channelTesting.value = true
  try {
    const { data } = await testChannel({
      channel: form.channel,
      webhookUrl: form.webhookUrl,
    })
    const r = data.data || {}
    if (r.success) {
      ElMessage.success(`投递成功（HTTP ${r.statusCode}，${r.costMs}ms）`)
    } else {
      ElMessage.error(`投递失败：${r.error || r.body || `HTTP ${r.statusCode}`}`)
    }
  } catch {
    ElMessage.error('测试请求失败')
  } finally {
    channelTesting.value = false
  }
}

// 异常时间线下钻：跳转到检索页并带上模板 hash 作为过滤条件
function onTimelineDrillDown(point) {
  router.push({
    path: '/logs',
    query: {
      item: point.itemId ? String(point.itemId) : '',
      query: point.templateHash ? `template:${point.templateHash}` : '',
    },
  })
}

// loadItems / loadClients 加载下拉数据，供规则表单选择日志项与客户端。
// 历史问题：只声明了 items/clients 却从未加载，导致无法选择 itemId。
async function loadItems() {
  try {
    const { data } = await queryAllItems()
    const payload = data?.data
    items.value = Array.isArray(payload) ? payload : payload?.list || []
  } catch {
    items.value = []
  }
}

async function loadClients() {
  try {
    const { data } = await queryAllClients()
    const payload = data?.data
    clients.value = Array.isArray(payload) ? payload : payload?.list || []
  } catch {
    clients.value = []
  }
}

onMounted(() => {
  loadRules()
  loadEvents()
  loadQuota()
  loadChannels()
  loadItems()
  loadClients()
})
</script>

<style scoped>
.head-ico-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
}
.t-ico {
  margin-right: 3px;
  vertical-align: -2px;
}
.quota {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}
.alerts-tabs {
  margin-top: 2px;
}
.item-select {
  width: 240px;
}
.status-select {
  width: 150px;
}
.page-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
.hint {
  font-size: var(--fs-xs);
  color: var(--faint);
  line-height: 1.5;
  margin-top: 4px;
}
.hint code {
  font-family: var(--mono);
  color: var(--brand-700);
}
.hint-inline {
  font-size: var(--fs-xs);
  color: var(--faint);
  margin-left: 8px;
}
</style>
