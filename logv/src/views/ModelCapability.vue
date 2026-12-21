<template>
  <div class="mc-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="ph-l">
        <h2>模型能力配置</h2>
        <p class="desc">管理 AI 模型接入参数，支持对话(chat)、向量嵌入(embedding)、重排序(rerank) 三类能力</p>
      </div>
      <div class="page-tools">
        <el-button type="primary" @click="openAdd">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
          </svg>
          新增配置
        </el-button>
      </div>
    </div>

    <!-- 主卡片 -->
    <el-card shadow="never" class="mc-card">
      <!-- 筛选条 -->
      <div class="filter-bar">
        <el-input
          v-model="searchText"
          placeholder="搜索名称、模型、提供商"
          clearable
          class="mc-search"
        />
        <div class="mc-seg">
          <button
            v-for="opt in [{label:'全部',value:''},{label:'对话',value:'chat'},{label:'嵌入',value:'embedding'},{label:'重排序',value:'rerank'}]"
            :key="opt.value"
            class="mc-seg-btn"
            :class="{ on: capabilityFilter === opt.value }"
            @click="capabilityFilter = opt.value; onCapabilityFilterChange()"
          >
            {{ opt.label }}
          </button>
        </div>
        <div class="sp">
          <span class="mc-total">共 {{ total }} 条</span>
          <button class="t-act g" @click="searchText = ''; capabilityFilter = ''; onCapabilityFilterChange()">重置</button>
        </div>
      </div>

      <!-- 骨架屏 -->
      <el-skeleton :rows="6" animated v-if="loading && list.length === 0" />

      <!-- 数据表格 -->
      <el-table v-if="!(loading && list.length === 0)" :data="list" v-loading="loading" stripe border class="mc-table">
        <el-table-column prop="id" label="ID" width="70" align="right" class-name="num" />
        <el-table-column prop="name" label="配置名称" min-width="150" show-overflow-tooltip />
        <el-table-column label="提供商" width="110">
          <template #default="{ row }">
            <span class="mc-provider">{{ providerLabel(row.provider) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="modelId" label="模型 ID" min-width="150" show-overflow-tooltip>
          <template #default="{ row }"><span class="mono">{{ row.modelId }}</span></template>
        </el-table-column>
        <el-table-column label="能力类型" width="110" align="center">
          <template #default="{ row }">
            <span :class="capabilityTagClass(row.capability)" class="pill">
              {{ capabilityLabel(row.capability) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="温度" width="80" align="right" class-name="num">
          <template #default="{ row }">{{ row.temperature }}</template>
        </el-table-column>
        <el-table-column label="最大 Token" width="110" align="right" class-name="num">
          <template #default="{ row }">{{ formatMaxTokens(row.maxTokens) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <button
              class="pill mc-status"
              :class="row.enabled === 1 ? 'p-green' : 'p-gray'"
              @click="toggleStatus(row)"
            >
              {{ row.enabled === 1 ? '启用' : '停用' }}
            </button>
          </template>
        </el-table-column>
        <el-table-column label="连通性" width="110" align="center">
          <template #default="{ row }">
            <button
              class="mc-check"
              :class="row._selfCheckStatus"
              :disabled="row._selfChecking"
              @click="handleSelfCheck(row)"
            >
              <span v-if="row._selfChecking" class="mc-spin"></span>
              <span v-else>{{ selfCheckLabel(row) }}</span>
            </button>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right" align="center">
          <template #default="{ row }">
            <div class="t-acts">
              <button class="t-act" @click="openEdit(row)">编辑</button>
              <button class="t-act red" @click="remove(row)">删除</button>
            </div>
          </template>
        </el-table-column>
        <template #empty>
          <div class="empty">暂无模型能力配置，<span class="act" @click="openAdd">新增配置</span></div>
        </template>
      </el-table>

      <!-- 分页 -->
      <div v-if="list.length > 0" class="mc-page-bar">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="limit"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          background
          @current-change="load"
          @size-change="limit = $event; page = 1; load()"
        />
      </div>
    </el-card>

    <!-- 新增/编辑 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑模型能力配置' : '新增模型能力配置'" width="560px">
      <el-form :model="form" label-width="90px">
        <div class="sec-t">基本信息</div>
        <el-form-item label="配置名称" required>
          <el-input v-model="form.name" maxlength="64" placeholder="如：GPT-4o、本地 Embedding" />
          <div class="hint">长度 2~64 字符</div>
        </el-form-item>
        <el-form-item label="提供商" required>
          <el-select v-model="form.provider" style="width: 100%">
            <el-option value="openai">OpenAI</el-option>
            <el-option value="anthropic">Anthropic</el-option>
            <el-option value="ollama">Ollama (本地)</el-option>
            <el-option value="custom">自定义</el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="模型 ID" required>
          <el-input v-model="form.modelId" placeholder="如 gpt-4o, claude-3-sonnet" />
        </el-form-item>
        <el-form-item label="能力类型" required>
          <div class="mc-caps">
            <label v-for="cap in [{v:'chat',l:'对话'},{v:'embedding',l:'向量嵌入'},{v:'rerank',l:'重排序'}]" :key="cap.v" class="mc-cap">
              <input type="radio" v-model="form.capability" :value="cap.v" />
              <span>{{ cap.l }}</span>
            </label>
          </div>
        </el-form-item>

        <div class="sec-t">接口配置</div>
        <el-form-item label="API 密钥">
          <el-input
            v-model="form.apiKey"
            :type="apiKeyVisible ? 'text' : 'password'"
            placeholder="留空表示不修改（编辑时）"
          >
            <template #append>
              <button type="button" class="hint-btn" @click="apiKeyVisible = !apiKeyVisible">
                <svg v-if="apiKeyVisible" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M17.94 17.94A10.07 10.07 0 0112 20c-7 0-11-8-11-8a18.45 18.45 0 015.06-5.94M9.9 4.24A9.12 9.12 0 0112 4c7 0 11 8 11 8a18.5 18.5 0 01-2.16 3.19m-6.72-1.07a3 3 0 11-4.24-4.24"/>
                  <line x1="1" y1="1" x2="23" y2="23"/>
                </svg>
                <svg v-else width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/>
                </svg>
              </button>
            </template>
          </el-input>
          <div class="hint">密钥将以加密形式存储</div>
        </el-form-item>
        <el-form-item label="API 端点">
          <el-input v-model="form.baseUrl" placeholder="留空使用提供商默认端点" />
        </el-form-item>

        <div class="sec-t">参数</div>
        <el-form-item label="采样温度">
          <el-input v-model.number="form.temperature" type="number" :min="0" :max="2" :step="0.1" class="mc-temp" />
          <div class="hint">当前 {{ form.temperature }}</div>
        </el-form-item>
        <el-form-item label="最大 Token">
          <el-input-number v-model="form.maxTokens" :min="256" :max="128000" :step="512" />
        </el-form-item>

        <div class="sec-t">状态</div>
        <el-form-item label="启用">
          <el-switch
            v-model="form.enabled"
            :active-value="1"
            :inactive-value="0"
            active-text="启用"
            inactive-text="停用"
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
/**
 * 模型能力配置页：管理 AI 模型(LLM/Embedding) 的接入参数。
 * 支持 chat/embedding/rerank 三类能力的配置 CRUD 与启停切换。
 */
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listModelCapabilities,
  addModelCapability,
  updateModelCapability,
  deleteModelCapability,
  toggleModelCapability,
  selfCheckModelCapability,
} from '@/api/aimodel'

const list = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(10)
const loading = ref(false)
const searchText = ref('')
const capabilityFilter = ref('')

const dialogVisible = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const apiKeyVisible = ref(false)

const form = reactive({
  id: 0,
  name: '',
  provider: 'openai',
  modelId: '',
  apiKey: '',
  baseUrl: '',
  temperature: 0.7,
  maxTokens: 4096,
  enabled: 1,
  capability: 'chat',
})

// providerLabel 将提供商英文标识转为中文显示。
function providerLabel(provider) {
  const map = { openai: 'OpenAI', anthropic: 'Anthropic', ollama: 'Ollama', custom: '自定义' }
  return map[provider] || provider
}

// capabilityLabel 显示能力类型中文。
function capabilityLabel(cap) {
  const map = { chat: '对话', embedding: '嵌入', rerank: '重排序' }
  return map[cap] || cap
}

// capabilityTagClass 返回能力类型对应的徽标样式。
function capabilityTagClass(cap) {
  const map = {
    chat: 'cap-chat',
    embedding: 'cap-embedding',
    rerank: 'cap-rerank',
  }
  return map[cap] || 'cap-default'
}

// formatMaxTokens 格式化 Token 数显示。
function formatMaxTokens(v) {
  if (!v) return '-'
  if (v >= 1000) return (v / 1000).toFixed(0) + 'K'
  return String(v)
}

// onCapabilityFilterChange 能力类型筛选变更后重新加载第一页。
function onCapabilityFilterChange() {
  page.value = 1
  load()
}

async function load() {
  loading.value = true
  try {
    const params = { pageNo: page.value, pageSize: limit.value }
    if (searchText.value.trim()) params.keyword = searchText.value.trim()
    if (capabilityFilter.value) params.capability = capabilityFilter.value
    const { data } = await listModelCapabilities(params)
    if (data.code === 0 && data.data) {
      list.value = data.data.list || []
      total.value = data.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.id = 0
  form.name = ''
  form.provider = 'openai'
  form.modelId = ''
  form.apiKey = ''
  form.baseUrl = ''
  form.temperature = 0.7
  form.maxTokens = 4096
  form.enabled = 1
  form.capability = 'chat'
  apiKeyVisible.value = false
}

function openAdd() {
  isEdit.value = false
  resetForm()
  dialogVisible.value = true
}

function openEdit(row) {
  isEdit.value = true
  form.id = row.id
  form.name = row.name || ''
  form.provider = row.provider || 'openai'
  form.modelId = row.modelId || ''
  form.apiKey = ''
  form.baseUrl = row.baseUrl || ''
  form.temperature = row.temperature ?? 0.7
  form.maxTokens = row.maxTokens || 4096
  form.enabled = row.enabled ?? 1
  form.capability = row.capability || 'chat'
  apiKeyVisible.value = false
  dialogVisible.value = true
}

async function save() {
  // 简单前端校验
  if (!form.name || form.name.length < 2 || form.name.length > 64) {
    ElMessage.warning('请输入 2~64 字符的配置名称')
    return
  }
  if (!form.provider) {
    ElMessage.warning('请选择提供商')
    return
  }
  if (!form.modelId) {
    ElMessage.warning('请输入模型 ID')
    return
  }
  if (!form.capability) {
    ElMessage.warning('请选择能力类型')
    return
  }
  saving.value = true
  try {
    const payload = { ...form }
    // 编辑时 apiKey 为空表示不更新
    if (isEdit.value && !payload.apiKey) {
      delete payload.apiKey
    }
    const apiFn = isEdit.value ? updateModelCapability : addModelCapability
    const { data } = await apiFn(payload)
    if (data.code === 0) {
      ElMessage.success(data.message || '保存成功')
      dialogVisible.value = false
      load()
    } else {
      ElMessage.error(data.message || data.msg || '保存失败')
    }
  } finally {
    saving.value = false
  }
}

async function toggleStatus(row) {
  const newEnabled = row.enabled === 1 ? 0 : 1
  try {
    const { data } = await toggleModelCapability(row.id, newEnabled)
    if (data.code === 0) {
      ElMessage.success(newEnabled === 1 ? '已启用' : '已禁用')
      row.enabled = newEnabled
    } else {
      ElMessage.error(data.message || data.msg || '操作失败')
    }
  } catch {
    /* 失败时 UI 手动回滚，通过 v-bind 重新渲染 */
    row.enabled = row.enabled === 1 ? 1 : 0
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(`确认删除模型能力配置「${row.name}」？删除后关联的 AI 功能将不可用。`, '确认删除', { type: 'warning' })
  } catch {
    return
  }
  const { data } = await deleteModelCapability(row.id)
  if (data.code === 0) {
    ElMessage.success('删除成功')
    load()
  } else {
    ElMessage.error(data.message || data.msg || '删除失败')
  }
}

// selfCheckLabel 根据自检状态返回按钮文本。
function selfCheckLabel(row) {
  if (row._selfChecking) return '检测中'
  if (row._selfCheckStatus === 'ok') return '✓ 可达'
  if (row._selfCheckStatus === 'fail') return '✗ 不可达'
  return '自检'
}

// handleSelfCheck 执行连通性自检并展示结果提示。
async function handleSelfCheck(row) {
  row._selfChecking = true
  try {
    const { data } = await selfCheckModelCapability(row.id)
    if (data.code === 0 && data.data) {
      const reachable = data.data.reachable
      row._selfCheckStatus = reachable ? 'ok' : 'fail'
      const latency = data.data.latencyMs !== undefined && data.data.latencyMs !== null ? ` (${data.data.latencyMs}ms)` : ''
      if (reachable) {
        ElMessage.success(`模型「${row.name}」可达${latency}：${data.data.message}`)
      } else {
        ElMessage.error(`模型「${row.name}」不可达：${data.data.message}`)
      }
    } else {
      row._selfCheckStatus = 'fail'
      ElMessage.error(data.message || '自检失败')
    }
  } catch (err) {
    row._selfCheckStatus = 'fail'
    ElMessage.error('自检请求失败：' + (err?.message || err))
  } finally {
    row._selfChecking = false
  }
}

onMounted(load)
</script>

<style scoped>
.mc-search {
  width: 280px;
  max-width: 100%;
}
.mc-seg {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  background: var(--gray-100);
  border-radius: var(--radius-sm);
}
.mc-seg-btn {
  height: 30px;
  padding: 0 12px;
  border: 0;
  border-radius: 8px;
  background: none;
  cursor: pointer;
  font-size: var(--fs-sm);
  font-weight: 500;
  color: var(--muted);
  transition: background var(--transition-fast), color var(--transition-fast);
}
.mc-seg-btn:hover {
  color: var(--ink-2);
}
.mc-seg-btn.on {
  background: var(--panel);
  color: var(--brand-600);
  font-weight: 650;
  box-shadow: var(--shadow-sm);
}
.mc-total {
  font-size: var(--fs-sm);
  color: var(--faint);
  font-variant-numeric: tabular-nums;
}

.mc-provider {
  display: inline-block;
  padding: 2px 8px;
  background: var(--line-2);
  border-radius: 6px;
  font-size: var(--fs-xs);
  font-weight: 550;
  color: var(--ink-2);
}
.pill.mc-status {
  cursor: pointer;
  border: 0;
  font-family: inherit;
}
.mc-check {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  padding: 0;
  cursor: pointer;
  font-size: var(--fs-sm);
  font-weight: 550;
  color: var(--muted);
}
.mc-check:hover {
  color: var(--brand-600);
}
.mc-check.ok {
  color: var(--ok);
}
.mc-check.fail {
  color: var(--danger);
}
.mc-check:disabled {
  cursor: default;
}
.mc-spin {
  width: 12px;
  height: 12px;
  border: 2px solid var(--brand-200);
  border-top-color: var(--brand-500);
  border-radius: 50%;
  animation: mc-spin 0.8s linear infinite;
}
@keyframes mc-spin {
  to { transform: rotate(360deg); }
}

.mc-caps {
  display: flex;
  gap: 16px;
}
.mc-cap {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  font-size: var(--fs-base);
  color: var(--ink-2);
}
.mc-cap input {
  accent-color: var(--brand-600);
}
.mc-temp {
  width: 120px;
}
.hint {
  font-size: var(--fs-xs);
  color: var(--faint);
  line-height: 1.5;
  margin-top: 4px;
}
.hint-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: none;
  cursor: pointer;
  color: var(--faint);
  padding: 0 4px;
}
.hint-btn:hover {
  color: var(--ink-2);
}

/* 表单分区标题与字段标签 */
.sec-t {
  margin-top: 6px;
}
:deep(.el-form-item__label) {
  font-size: var(--fs-sm);
  color: var(--muted);
}
:deep(.el-form-item) {
  margin-bottom: 14px;
}

.mc-page-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
