<template>
  <div class="items-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l head-ico-wrap">
        <span class="col-ico"><el-icon :size="16"><Document /></el-icon></span>
        <div>
          <h2>采集路径配置</h2>
          <p class="desc">管理各节点上的日志采集路径与文件匹配规则</p>
        </div>
      </div>
      <div class="page-tools">
        <el-button type="primary" :icon="Plus" @click="openAdd">新增日志项</el-button>
      </div>
    </div>

    <!-- 筛选条 -->
    <div class="filter-bar">
      <el-input
        v-model="searchText"
        placeholder="搜索名称、日志路径、前缀"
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
        <el-button type="danger" :icon="Delete" @click="handleBatchDelete">删除所选</el-button>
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
        <el-table-column type="selection" width="50" />
        <el-table-column prop="id" label="ID" width="80" align="right" class-name="num" />
        <el-table-column prop="itemName" label="名称" min-width="140" show-overflow-tooltip />
        <el-table-column prop="itemDesc" label="描述" min-width="140" show-overflow-tooltip />
        <el-table-column label="客户端" width="150">
          <template #default="{ row }"><span class="cell-strong">{{ clientName(row.clientId) }}</span></template>
        </el-table-column>
        <el-table-column prop="logPath" label="日志路径" min-width="200" show-overflow-tooltip />
        <el-table-column prop="logPrefix" label="前缀" width="100" />
        <el-table-column prop="logSuffix" label="后缀" width="100" />
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === '1' ? 'success' : 'info'" size="small">
              {{ row.status === '1' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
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
          <div class="empty">暂无日志项，<span class="act" @click="openAdd">新增日志项</span></div>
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
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑日志项' : '新增日志项'" width="520px">
      <el-form :model="form" label-width="90px">
        <div class="sec-t">归属与命名</div>
        <el-form-item label="所属客户端" required>
          <el-select v-model="form.clientId" placeholder="选择客户端" style="width: 100%">
            <el-option v-for="c in clients" :key="c.id" :label="`${c.ip}:${c.port}`" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.itemName" placeholder="日志项名称" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.itemDesc" placeholder="用途说明（可选）" />
        </el-form-item>
        <div class="sec-t">路径规则</div>
        <el-form-item label="日志路径">
          <el-input v-model="form.logPath" placeholder="/var/log/app/" />
        </el-form-item>
        <el-form-item label="文件前缀">
          <el-input v-model="form.logPrefix" placeholder="app." />
        </el-form-item>
        <el-form-item label="文件后缀">
          <el-input v-model="form.logSuffix" placeholder=".log" />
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

/** 采集路径配置页：按节点分组管理日志采集路径，增删改查、启用/禁用切换。搜索过滤、批量删除。绑定所属节点必填。 */
<script setup>
import { ref, reactive, onMounted, computed, nextTick } from 'vue'
import { Plus, Edit, Delete, Switch, Search, Document } from '@element-plus/icons-vue'
import { useRouteQuery } from '@/composables/useRouteQuery'
import { ElMessage, ElMessageBox } from 'element-plus'
import { queryItems, addItem, updateItem, deleteItem, changeItemStatus } from '@/api/item'
import { queryAllClients } from '@/api/client'

const list = ref([])
const clients = ref([])
const clientMap = ref({})
const total = ref(0)
const page = ref(1)
const limit = ref(10)
const loading = ref(false)
const searchText = ref('')
const selectedRows = ref([])
const tableRef = ref(null)
const dialogVisible = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const statusOn = ref('1')

const form = reactive({
  id: 0,
  clientId: null,
  itemName: '',
  itemDesc: '',
  logPath: '',
  logPrefix: '',
  logSuffix: '',
  status: '1',
})

function clientName(id) {
  return clientMap.value[id] || id
}

// filterItems 按关键词过滤日志项列表，覆盖 itemName + logPath + logPrefix 字段。
function filterItems(items, keyword) {
  const kw = keyword.trim().toLowerCase()
  if (!kw) return items
  return items.filter(
    (item) =>
      (item.itemName || '').toLowerCase().includes(kw) ||
      (item.logPath || '').toLowerCase().includes(kw) ||
      (item.logPrefix || '').toLowerCase().includes(kw)
  )
}

const filteredList = computed(() => filterItems(list.value, searchText.value))

function handleSelectionChange(selection) {
  selectedRows.value = selection
}

async function handleBatchDelete() {
  const ids = selectedRows.value.map((r) => r.id)
  try {
    await ElMessageBox.confirm(`确认删除所选 ${ids.length} 个日志项？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  loading.value = true
  try {
    await Promise.all(ids.map((id) => deleteItem(id)))
    ElMessage.success(`已删除 ${ids.length} 个日志项`)
    await load()
    selectedRows.value = []
    tableRef.value?.clearSelection()
  } finally {
    loading.value = false
  }
}

async function loadClients() {
  const { data } = await queryAllClients()
  const arr = Array.isArray(data) ? data : data.data || []
  clients.value = arr
  arr.forEach((c) => {
    clientMap.value[c.id] = `${c.ip}:${c.port}`
  })
}

async function load() {
  loading.value = true
  try {
    const { data } = await queryItems(page.value, limit.value)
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
  form.clientId = null
  form.itemName = ''
  form.itemDesc = ''
  form.logPath = ''
  form.logPrefix = ''
  form.logSuffix = ''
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
  form.clientId = row.clientId
  form.itemName = row.itemName
  form.itemDesc = row.itemDesc
  form.logPath = row.logPath
  form.logPrefix = row.logPrefix
  form.logSuffix = row.logSuffix
  form.status = row.status || '1'
  statusOn.value = form.status
  dialogVisible.value = true
}

async function save() {
  if (!form.clientId || !form.itemName) {
    ElMessage.warning('请填写所属客户端和名称')
    return
  }
  saving.value = true
  form.status = statusOn.value
  try {
    const payload = { ...form }
    const { data } = isEdit.value ? await updateItem(payload) : await addItem(payload)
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
  await changeItemStatus(row.id, newStatus)
  ElMessage.success('状态已更新')
  load()
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(`确认删除日志项 ${row.itemName} ？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  const { data } = await deleteItem(row.id)
  if (data.code === 0) {
    ElMessage.success('删除成功')
    load()
  } else {
    ElMessage.error(data.msg || '删除失败')
  }
}

// 全局搜索跳转（V2.1-07）：?id=12 时定位并高亮对应行
const { itemID } = useRouteQuery()

onMounted(async () => {
  loadClients()
  await load()
  highlightById()
})

async function highlightById() {
  if (!itemID.value) return
  await nextTick()
  const target = list.value.find((row) => row.id === itemID.value)
  if (target) {
    highlightId.value = itemID.value
    ElMessage.success(`已定位到日志项：${target.itemName || target.id}`)
    setTimeout(() => { highlightId.value = null }, 4000)
  }
}

// highlightId 用于表格行的临时高亮定位。
const highlightId = ref(null)

// rowClassName 为命中定位的 row 附加高亮类。
function rowClassName({ row }) {
  return row.id === highlightId.value ? 'row-highlighted' : ''
}
</script>

<style scoped>
.search-input {
  width: 340px;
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
