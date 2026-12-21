<template>
  <div
    v-if="visible"
    class="sh-panel"
    data-testid="search-history-dropdown-panel"
  >
    <!-- 收藏列表 -->
    <div v-if="store.favorites.length > 0" class="sh-sec">
      <div class="sh-group">收藏</div>
      <div
        v-for="(fav, idx) in store.favorites"
        :key="'fav-' + idx"
        class="sh-item"
        @click="handleSelect(fav)"
      >
        <el-icon class="sh-ico ic-star flex-shrink-0" @click.stop="handleUnfavorite(fav)"><Star /></el-icon>
        <span class="sh-q mono">{{ fav.name || fav.query }}</span>
        <span class="sh-meta">
          {{ fav.params?.itemName || fav.params?.item || '' }}
        </span>
      </div>
    </div>

    <!-- 历史列表 -->
    <div class="sh-sec">
      <div class="sh-group-row">
        <span class="sh-group">搜索历史</span>
        <button
          v-if="store.history.length > 0"
          class="t-act red sh-clear"
          @click="handleClear"
        >
          清空
        </button>
      </div>
      <div v-if="store.history.length === 0" class="sh-empty">暂无搜索历史</div>
      <div
        v-for="entry in store.history"
        :key="entry.query + entry.timestamp"
        class="sh-item"
        @click="handleSelect(entry)"
      >
        <el-icon class="sh-ico ic-clock flex-shrink-0"><Clock /></el-icon>
        <span class="sh-q mono">
          {{ entry.query }}
          <span v-if="entry.params?.itemName" class="sh-sub">{{ entry.params.itemName }}</span>
        </span>
        <span v-if="entry.hitCount" class="sh-meta num">{{ entry.hitCount }} 条</span>
        <el-icon
          class="sh-op ic-star flex-shrink-0"
          @click.stop="handleFavorite(entry)"
        ><Star /></el-icon>
        <el-icon
          class="sh-op ic-close flex-shrink-0"
          @click.stop="handleRemove(entry)"
        ><Close /></el-icon>
      </div>
    </div>
  </div>
</template>

<script setup>
/**
 * SearchHistoryDropdown — 搜索历史与收藏下拉面板
 * 在搜索框聚焦时显示，每条记录可点击执行查询，
 * 收藏条目带星标，历史条目支持删除与收藏。
 */
import { ref } from 'vue'
import { Clock, Star, Close } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useSearchHistory } from '@/store/searchHistory'

const emit = defineEmits(['select', 'close'])
const store = useSearchHistory()
const visible = ref(false)

function show() {
  store.load()
  visible.value = true
}

function hide() {
  visible.value = false
}

function handleSelect(entry) {
  emit('select', { query: entry.query, params: entry.params || {} })
  hide()
}

function handleFavorite(entry) {
  const added = store.toggleFavorite(entry)
  ElMessage.success(added ? '已收藏' : '取消收藏')
}

function handleUnfavorite(entry) {
  store.toggleFavorite(entry)
  ElMessage.success('取消收藏')
}

function handleRemove(entry) {
  store.remove(entry.query, entry.timestamp)
}

function handleClear() {
  store.clearHistory()
  ElMessage.success('已清空搜索历史')
}

defineExpose({ show, hide })
</script>

<style scoped>
.sh-panel {
  position: absolute;
  left: 0;
  top: 100%;
  z-index: 50;
  width: 100%;
  max-height: 320px;
  overflow-y: auto;
  margin-top: 4px;
  padding: 6px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  box-shadow: var(--shadow-pop);
}
.sh-sec + .sh-sec {
  border-top: 1px solid var(--line-2);
  margin-top: 4px;
  padding-top: 4px;
}
.sh-group-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px;
  margin-bottom: 4px;
}
.sh-group {
  font-size: 12px;
  font-weight: 650;
  color: var(--muted);
}
.sh-clear {
  font-size: 12px;
}
.sh-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 8px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background var(--transition-fast);
}
.sh-item:hover {
  background: var(--bg-aside-hover);
}
.sh-ico {
  font-size: 14px;
}
.sh-q {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  color: var(--ink);
}
.sh-sub {
  margin-left: 6px;
  font-family: var(--font);
  font-size: 11.5px;
  color: var(--faint);
}
.sh-meta {
  flex: none;
  font-size: 11.5px;
  color: var(--faint);
}
.sh-op {
  font-size: 14px;
  opacity: 0;
  transition: opacity var(--transition-fast);
}
.sh-item:hover .sh-op {
  opacity: 1;
}
.ic-star { color: var(--warn); }
.ic-clock { color: var(--faint); }
.ic-close { color: var(--faint); }
.sh-item:hover .ic-close:hover { color: var(--danger); }
.sh-empty {
  padding: 16px 0;
  text-align: center;
  font-size: 12.5px;
  color: var(--faint);
}
</style>
