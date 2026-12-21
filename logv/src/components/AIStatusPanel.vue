<template>
  <div class="ai-status-panel">
    <div class="panel-h">
      <h3 class="panel-title">
        <span class="title-ico">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2a4 4 0 0 1 4 4v1a2 2 0 0 1 2 2v2a2 2 0 0 1-2 2h-8a2 2 0 0 1-2-2v-2a2 2 0 0 1 2-2V6a4 4 0 0 1 4-4z"/>
            <path d="M8 14v4"/><path d="M16 14v4"/>
          </svg>
        </span>
        AI 四层智能引擎
      </h3>
      <span class="text-xs text-muted">近 24h {{ total24h }} 次调用</span>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-4">
      <el-icon class="animate-spin loading-ico"><Loading /></el-icon>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3">
      <div
        v-for="(layer, idx) in layers"
        :key="layer.layer"
        class="layer-card"
      >
        <!-- 层名 + 状态 pill -->
        <div class="flex items-start justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <span class="step-num">{{ idx + 1 }}</span>
            <span class="text-sm font-medium truncate">{{ layer.name }}</span>
          </div>
          <span
            class="pill flex-shrink-0"
            :class="layer.status === 'active' ? 'p-green' : layer.status === 'degraded' ? 'p-amber' : 'p-gray'"
          >
            <span class="d"></span>
            {{ layer.status === 'active' ? '运行中' : layer.status === 'degraded' ? '降级' : '未激活' }}
          </span>
        </div>

        <!-- 描述 -->
        <p class="text-xs text-muted leading-snug line-clamp-2 min-h-[2rem]">{{ layer.description }}</p>

        <!-- 算法标签 -->
        <div v-if="layer.algorithms && layer.algorithms.length" class="flex flex-wrap gap-1">
          <span
            v-for="alg in layer.algorithms"
            :key="alg"
            class="alg-tag"
          >{{ alg }}</span>
        </div>

        <!-- 底部：模型 + 调用量 -->
        <div class="layer-foot">
          <span class="truncate">{{ layer.model || '—' }}</span>
          <span class="num flex-shrink-0 ml-2">{{ layer.callCount24H ?? 0 }} 次/24h</span>
        </div>
      </div>
    </div>

    <div v-if="generatedAt" class="mt-3 text-xs text-muted text-right">
      更新于 {{ generatedAt }}
    </div>
  </div>
</template>

<script setup>
/**
 * AIStatusPanel 展示 L0-L3 智能漏斗各层运行状态。
 *
 * 数据源: GET /admin/ai/status
 * 层说明:
 *   L0 rule: Drain 模板匹配（始终 active）
 *   L1 stats: 基线 + 突变检测（有数据时 active）
 *   L2 embedding: 向量化 + 余弦相似度（当前未实现 HNSW，算法以 algorithms 字段为准）
 *   L3 generation: NL2DSL 规则解析（Reasoning agent / 根因推理待 V2.3）
 */
import { ref, onMounted } from 'vue'
import { Loading } from '@element-plus/icons-vue'
import { fetchAIStatus } from '@/api/aimodel'

const loading = ref(false)
const layers = ref([])
const total24h = ref(0)
const generatedAt = ref('')

onMounted(async () => {
  loading.value = true
  try {
    const { data } = await fetchAIStatus()
    if (data && data.code === 0 && data.data) {
      layers.value = data.data.layers || []
      total24h.value = data.data.total24H || 0
      generatedAt.value = data.data.generatedAt || ''
    }
  } catch {
    layers.value = []
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.ai-status-panel {
  padding: 0;
}
.panel-h {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.panel-title {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
  color: var(--ink);
  display: flex;
  align-items: center;
  gap: 8px;
}
.title-ico {
  color: var(--brand-600);
  display: inline-flex;
  flex: none;
}
.loading-ico {
  color: var(--brand-500);
}
.layer-card {
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  box-shadow: var(--shadow-card);
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}
.layer-card:hover {
  border-color: var(--brand-200);
  box-shadow: var(--shadow-md);
}
.alg-tag {
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 6px;
  background: var(--bg-card-muted);
  color: var(--muted);
  font-weight: 500;
}
.layer-foot {
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid var(--line-2);
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: var(--fs-sm);
  color: var(--muted);
}
</style>
