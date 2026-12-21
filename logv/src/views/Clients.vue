<template>
  <div class="clients-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l">
        <h2>日志节点配置</h2>
        <p class="desc">管理所有已注册的日志采集节点</p>
      </div>
      <div class="page-tools">
        <el-button type="primary" :icon="Plus" @click="openAdd">新增节点</el-button>
      </div>
    </div>

    <!-- 筛选条 -->
    <div class="filter-bar">
      <el-input
        v-model="searchText"
        placeholder="搜索名称、IP、端口、来源..."
        :debounce="200"
        clearable
        :prefix-icon="Search"
        class="search-input"
      />
      <div class="sp">
        <button class="t-act g" @click="searchText = ''">重置</button>
      </div>
    </div>

    <!-- 批量操作 -->
    <transition name="fade">
      <div v-if="selectedRows.length > 0" class="batch">
        <span class="batch-text">已选 <strong>{{ selectedRows.length }}</strong> 项</span>
        <el-button type="success" size="small" :icon="Check" @click="handleBatchEnable">启用</el-button>
        <el-button type="warning" size="small" :icon="Close" @click="handleBatchDisable">禁用</el-button>
        <el-button type="danger" size="small" :icon="Delete" @click="handleBatchDelete">删除</el-button>
      </div>
    </transition>

    <!-- 主表 -->
    <el-card shadow="never" class="table-card">
      <el-skeleton :rows="6" animated v-if="loading && list.length === 0" />
      <el-table
        v-if="!(loading && list.length === 0)"
        :data="filteredList"
        v-loading="loading"
        stripe
        border
        :row-class-name="rowClassName"
        @selection-change="handleSelectionChange"
        ref="tableRef"
      >
        <el-table-column type="selection" width="48" />
        <el-table-column prop="id" label="ID" width="70" align="right" class-name="num" />
        <el-table-column prop="name" label="名称" min-width="140" show-overflow-tooltip />
        <el-table-column prop="ip" label="IP 地址" width="140">
          <template #default="{ row }">
            <code class="ip-code">{{ row.ip }}</code>
          </template>
        </el-table-column>
        <el-table-column prop="port" label="端口" width="90" align="right" class-name="num" />
        <el-table-column prop="source" label="来源" width="110" show-overflow-tooltip />
        <el-table-column label="密钥" width="130">
          <template #default="{ row }">
            <span v-if="row.vkey" class="vkey-mask">{{ maskSecret(row.vkey) }}</span>
            <span v-else class="cell-muted">未设置</span>
          </template>
        </el-table-column>
        <el-table-column prop="info" label="备注" min-width="130" show-overflow-tooltip />
        <el-table-column label="在线" width="90" align="center">
          <template #default="{ row }">
            <span class="status-dot" :class="row.online === '1' ? 'status-dot--on' : 'status-dot--off'" />
            <span class="status-text">{{ row.online === '1' ? '在线' : '离线' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === '1' ? 'success' : 'info'" size="small">
              {{ row.status === '1' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdTime" label="创建时间" width="170" />
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="{ row }">
            <div class="t-acts">
              <button class="t-act" @click="openEdit(row)"><el-icon class="t-ico"><Edit /></el-icon>编辑</button>
              <button class="t-act g" @click="toggleStatus(row)"><el-icon class="t-ico"><Switch /></el-icon>{{ row.status === '1' ? '禁用' : '启用' }}</button>
              <button class="t-act red" @click="remove(row)">删除</button>
            </div>
          </template>
        </el-table-column>
        <template #empty>
          <div class="empty">暂无节点，<span class="act" @click="openAdd">新增节点</span></div>
        </template>
      </el-table>

      <div class="page-bar">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="limit"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          background
          @current-change="load"
          @size-change="load"
        />
      </div>
    </el-card>

    <!-- 新增/编辑 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑节点' : '新增节点'" width="500px">
      <el-form :model="form" label-width="90px">
        <div class="sec-t">基本信息</div>
        <el-form-item label="IP" required>
          <el-input v-model="form.ip" placeholder="客户端 IP 地址" />
        </el-form-item>
        <el-form-item label="端口" required>
          <el-input v-model="form.port" placeholder="默认 2020" />
        </el-form-item>
        <el-form-item label="密钥">
          <el-input v-model="form.vkey" placeholder="与 logc 配置一致" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.info" placeholder="备注信息（可选）" />
        </el-form-item>
        <div class="sec-t">状态</div>
        <el-form-item label="启用">
          <el-switch
            v-model="statusOn"
            active-value="1"
            inactive-value="0"
            active-text="启用"
            inactive-text="禁用"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
/** 日志节点配置页 v2.0：列表展示、增删改查、启用/禁用切换。搜索过滤、批量操作。删除前弹确认框。 */
import { ref, reactive, onMounted, computed, nextTick } from 'vue'
import { Plus, Edit, Delete, Switch, Search, Check, Close } from '@element-plus/icons-vue'
import { useRouteQuery } from '@/composables/useRouteQuery'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  queryClients,
  addClient,
  updateClient,
  deleteClient,
  changeClientStatus,
} from '@/api/client'

const list = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(10)
const loading = ref(false)
const searchText = ref('')
const selectedRows = ref([])
const tableRef = ref(null)

function maskSecret(vkey) {
  if (!vkey) return ''
  return '******'
}

function filterClients(clients, keyword) {
  const kw = keyword.trim().toLowerCase()
  if (!kw) return clients
  return clients.filter(
    (c) =>
      (c.name || '').toLowerCase().includes(kw) ||
      (c.ip || '').toLowerCase().includes(kw) ||
      String(c.port || '').includes(kw) ||
      (c.source || '').toLowerCase().includes(kw)
  )
}

const filteredList = computed(() => filterClients(list.value, searchText.value))

function handleSelectionChange(selection) {
  selectedRows.value = selection
}

async function handleBatchEnable() {
  const ids = selectedRows.value.map((r) => r.id)
  loading.value = true
  try {
    await Promise.all(ids.map((id) => changeClientStatus(id, 1)))
    ElMessage.success(`已启用 ${ids.length} 个客户端`)
    searchText.value = ''
    await load()
    selectedRows.value = []
    tableRef.value?.clearSelection()
  } finally {
    loading.value = false
  }
}

async function handleBatchDisable() {
  const ids = selectedRows.value.map((r) => r.id)
  loading.value = true
  try {
    await Promise.all(ids.map((id) => changeClientStatus(id, 0)))
    ElMessage.success(`已禁用 ${ids.length} 个客户端`)
    searchText.value = ''
    await load()
    selectedRows.value = []
    tableRef.value?.clearSelection()
  } finally {
    loading.value = false
  }
}

async function handleBatchDelete() {
  const ids = selectedRows.value.map((r) => r.id)
  try {
    await ElMessageBox.confirm(`确认删除所选 ${ids.length} 个客户端？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  loading.value = true
  try {
    await Promise.all(ids.map((id) => deleteClient(id)))
    ElMessage.success(`已删除 ${ids.length} 个客户端`)
    searchText.value = ''
    await load()
    selectedRows.value = []
    tableRef.value?.clearSelection()
  } finally {
    loading.value = false
  }
}

const dialogVisible = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const statusOn = ref('1')
const form = reactive({ id: 0, ip: '', port: '2020', vkey: '', info: '', status: '1' })

async function load() {
  loading.value = true
  try {
    const { data } = await queryClients(page.value, limit.value)
    if (data.code === 0 && data.data) {
      list.value = data.data.list || []
      total.value = data.data.totalCount || 0
    }
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.id = 0
  form.ip = ''
  form.port = '2020'
  form.vkey = ''
  form.info = ''
  form.status = '1'
  statusOn.value = '1'
}

function openAdd() {
  isEdit.value = false
  resetForm()
  dialogVisible.value = true
}

function openEdit(row) {
  isEdit.value = true
  form.id = row.id
  form.ip = row.ip
  form.port = row.port
  form.vkey = row.vkey
  form.info = row.info
  form.status = row.status || '1'
  statusOn.value = form.status
  dialogVisible.value = true
}

async function save() {
  if (!form.ip || !form.port) {
    ElMessage.warning('请填写 IP 和端口')
    return
  }
  saving.value = true
  form.status = statusOn.value
  try {
    const payload = { ...form }
    const { data } = isEdit.value ? await updateClient(payload) : await addClient(payload)
    if (data.code === 0) {
      ElMessage.success(data.msg)
      dialogVisible.value = false
      load()
    } else {
      ElMessage.error(data.msg || '保存失败')
    }
  } finally {
    saving.value = false
  }
}

async function toggleStatus(row) {
  const newStatus = row.status === '1' ? 0 : 1
  await changeClientStatus(row.id, newStatus)
  ElMessage.success('状态已更新')
  load()
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(`确认删除客户端 ${row.ip}:${row.port}？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  const { data } = await deleteClient(row.id)
  if (data.code === 0) {
    ElMessage.success('删除成功')
    load()
  } else {
    ElMessage.error(data.msg || '删除失败')
  }
}

// 全局搜索跳转（V2.1-07）：?id=12 时定位并高亮对应行
const { itemID: clientIDFromQuery } = useRouteQuery()

onMounted(async () => {
  await load()
  highlightById()
})

async function highlightById() {
  if (!clientIDFromQuery.value) return
  await nextTick()
  const target = list.value.find((row) => row.id === clientIDFromQuery.value)
  if (target) {
    highlightId.value = clientIDFromQuery.value
    ElMessage.success(`已定位到节点：${target.ip}:${target.port}`)
    setTimeout(() => { highlightId.value = null }, 4000)
  }
}

// highlightId 用于表格行的临时高亮定位。
const highlightId = ref(null)

function rowClassName({ row }) {
  return row.id === highlightId.value ? 'row-highlighted' : ''
}
</script>

<style scoped>
.search-input {
  width: 320px;
  max-width: 100%;
}

.batch {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  margin-bottom: 10px;
  background: var(--brand-50);
  border: 1px solid var(--brand-100);
  border-radius: var(--radius-sm);
  font-size: var(--fs-sm);
  animation: slideIn 0.2s ease;
}
.batch-text {
  color: var(--ink-2);
}
.batch-text strong {
  color: var(--brand-600);
  font-variant-numeric: tabular-nums;
}

.t-ico {
  margin-right: 3px;
  vertical-align: -2px;
}

.ip-code {
  font-family: var(--mono);
  font-size: var(--fs-xs);
  color: var(--brand-700);
  background: var(--brand-50);
  padding: 2px 6px;
  border-radius: 4px;
}
.vkey-mask {
  font-family: var(--mono);
  font-size: var(--fs-xs);
  color: var(--faint);
}
.cell-muted {
  color: var(--faint);
  font-size: var(--fs-xs);
}

.status-dot {
  display: inline-block;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  margin-right: 5px;
  vertical-align: middle;
}
.status-dot--on {
  background: var(--ok);
  box-shadow: 0 0 0 2px var(--ok-bg);
}
.status-dot--off {
  background: var(--gray-300);
}
.status-text {
  font-size: var(--fs-sm);
  color: var(--ink-3);
  vertical-align: middle;
}

.page-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}

/* 全局搜索定位高亮（V2.1-07） */
:deep(.row-highlighted) > td {
  background-color: var(--brand-50) !important;
  transition: background-color 0.4s ease;
}

@keyframes slideIn {
  from { opacity: 0; transform: translateX(-8px); }
  to { opacity: 1; transform: translateX(0); }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
