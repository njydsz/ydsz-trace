<template>
  <div class="tasks-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l head-ico-wrap">
        <span class="col-ico"><el-icon :size="16"><List /></el-icon></span>
        <div>
          <h2>检索任务归档</h2>
          <p class="desc">查看历史检索任务状态与结果，支持重试与清理</p>
        </div>
      </div>
    </div>

    <!-- 筛选条 -->
    <div class="filter-bar">
      <el-select
        v-model="statusFilter"
        placeholder="全部状态"
        clearable
        class="status-select"
        @change="onFilterChange"
      >
        <el-option label="全部状态" value="" />
        <el-option label="执行中" value="running" />
        <el-option label="成功" value="success" />
        <el-option label="失败" value="failed" />
        <el-option label="排队中" value="pending" />
        <el-option label="已清理" value="purged" />
      </el-select>
      <div class="sp">
        <span v-if="hasInflightTask" class="hint">存在运行中任务，自动每 3 秒刷新</span>
        <el-button :icon="Refresh" :loading="loading" @click="loadTasks">刷新</el-button>
      </div>
    </div>

    <!-- 主表 -->
    <el-table :data="list" v-loading="loading" stripe border>
      <el-table-column prop="taskNo" label="任务编号" min-width="200" sortable>
        <template #default="{ row }"><span class="mono">{{ row.taskNo }}</span></template>
      </el-table-column>
      <el-table-column prop="itemName" label="日志项" min-width="140" show-overflow-tooltip />
      <el-table-column prop="logDate" label="日期" width="110" />
      <el-table-column label="关键词" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">
          <span class="cell-strong">{{ summaryOf(row) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="110" align="center">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)" effect="light" round>
            {{ statusText(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="节点" width="100" align="right" class-name="num">
        <template #default="{ row }">
          <span>{{ row.nodeDone }}/{{ row.nodeTotal }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="matchCount" label="匹配行数" width="110" align="right" class-name="num" sortable />
      <el-table-column prop="maxLines" label="上限" width="90" align="right" class-name="num" />
      <el-table-column prop="createdTime" label="创建时间" width="170" sortable />
      <el-table-column prop="finishedTime" label="结束时间" width="170">
        <template #default="{ row }">
          <span>{{ row.finishedTime || '—' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <div class="t-acts">
            <button class="t-act g" @click="onViewDetail(row)"><el-icon class="t-ico"><View /></el-icon>详情</button>
            <button class="t-act" :class="{ dis: !canRetry(row) }" :disabled="!canRetry(row)" @click="onRetry(row)"><el-icon class="t-ico"><RefreshRight /></el-icon>重试</button>
            <button class="t-act red" @click="onDelete(row)"><el-icon class="t-ico"><Delete /></el-icon>删除</button>
          </div>
        </template>
      </el-table-column>
      <template #empty>
        <div class="empty">暂无检索任务，调整筛选条件或稍后刷新</div>
      </template>
    </el-table>

    <div class="page-bar">
      <el-pagination
        v-model:current-page="pageNo"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="total"
        layout="total, sizes, prev, pager, next, jumper"
        background
        @current-change="loadTasks"
        @size-change="loadTasks"
      />
    </div>

    <!-- 任务详情 -->
    <el-dialog v-model="detailVisible" :title="`任务详情 ${selectedTask?.taskNo || ''}`" width="640px">
      <pre v-if="selectedTask" class="task-json">{{ JSON.stringify(selectedTask, null, 2) }}</pre>
      <template #footer>
        <el-button @click="detailVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
/**
 * 检索任务归档列表页：
 *  - 分页、按状态过滤
 *  - 存在运行中/排队任务时每 3 秒自动刷新
 *  - 支持查看详情 / 重试 / 删除
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, RefreshRight, View, Delete, List } from '@element-plus/icons-vue'
import { listTasks, retryTask, deleteTask, TASK_STATUS } from '@/api/tasks'

const list = ref([])
const total = ref(0)
const pageNo = ref(1)
const pageSize = ref(20)
const statusFilter = ref('')
const loading = ref(false)

const detailVisible = ref(false)
const selectedTask = ref(null)

let timer = null

const hasInflightTask = computed(() =>
  list.value.some(
    (t) => t.status === TASK_STATUS.RUNNING || t.status === TASK_STATUS.PENDING
  )
)

async function loadTasks() {
  if (loading.value) return
  loading.value = true
  try {
    const { data } = await listTasks({
      page: pageNo.value,
      pageSize: pageSize.value,
      status: statusFilter.value,
    })
    if (data && data.code === 0) {
      const payload = data.data || {}
      list.value = payload.list || []
      total.value = payload.totalCount || 0
    }
  } catch {
    // 401 等由 http 拦截器统一处理
  } finally {
    loading.value = false
  }
}

function onFilterChange() {
  pageNo.value = 1
  loadTasks()
}

function summaryOf(row) {
  if (row.queryExpr) {
    return `[布尔] ${row.queryExpr.slice(0, 80)}`
  }
  if (row.keyWord) {
    return row.regex ? `[正则] ${row.keyWord}` : row.keyWord
  }
  return '—'
}

function statusText(s) {
  switch (s) {
    case TASK_STATUS.RUNNING:
      return '执行中'
    case TASK_STATUS.SUCCESS:
      return '成功'
    case TASK_STATUS.FAILED:
      return '失败'
    case TASK_STATUS.PENDING:
      return '排队中'
    case TASK_STATUS.PURGED:
      return '已清理'
    default:
      return s || '未知'
  }
}

function statusType(s) {
  switch (s) {
    case TASK_STATUS.RUNNING:
      return 'primary'
    case TASK_STATUS.SUCCESS:
      return 'success'
    case TASK_STATUS.FAILED:
      return 'danger'
    case TASK_STATUS.PENDING:
      return 'warning'
    default:
      return 'info'
  }
}

function canRetry(row) {
  return row.status === TASK_STATUS.FAILED || row.status === TASK_STATUS.SUCCESS
}

function onViewDetail(row) {
  selectedTask.value = row
  detailVisible.value = true
}

async function onRetry(row) {
  try {
    await ElMessageBox.confirm(
      `确认创建任务 ${row.taskNo} 的重试任务？`,
      '重试检索',
      { type: 'warning' }
    )
  } catch {
    return
  }
  const { data } = await retryTask(row.taskNo)
  if (data && data.code === 0) {
    ElMessage.success(`已创建重试任务：${data.data?.taskNo || ''}`)
    loadTasks()
  } else {
    ElMessage.warning(data?.msg || '重试失败')
  }
}

async function onDelete(row) {
  try {
    await ElMessageBox.confirm(
      `确认删除任务 ${row.taskNo}？此操作不可恢复。`,
      '删除任务',
      { type: 'warning' }
    )
  } catch {
    return
  }
  const { data } = await deleteTask(row.taskNo)
  if (data && data.code === 0) {
    ElMessage.success('删除成功')
    loadTasks()
  } else {
    ElMessage.warning(data?.msg || '删除失败')
  }
}

function startPolling() {
  stopPolling()
  timer = setInterval(() => {
    if (hasInflightTask.value) {
      loadTasks()
    } else {
      stopPolling()
    }
  }, 3000)
}

function stopPolling() {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

onMounted(() => {
  loadTasks()
  startPolling()
})

onBeforeUnmount(() => {
  stopPolling()
})
</script>

<style scoped>
.status-select {
  width: 170px;
}
.hint {
  font-size: var(--fs-sm);
  color: var(--faint);
}
.head-ico-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
}
.t-ico {
  margin-right: 3px;
  vertical-align: -2px;
}
.cell-strong {
  color: var(--ink);
  font-weight: 500;
}
.page-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
.task-json {
  margin: 0;
  max-height: 384px;
  overflow: auto;
  padding: 14px;
  background: var(--panel-soft);
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  color: var(--ink-2);
  font-family: var(--mono);
  font-size: var(--fs-xs);
  line-height: 1.6;
}
</style>
