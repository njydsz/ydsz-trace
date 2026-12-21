<template>
  <div class="result-card">
    <div class="rc-head">
      <span class="rc-title">{{ title }}</span>
      <span v-if="subtitle" class="rc-hint">{{ subtitle }}</span>
      <span class="pill" :class="Number(count) > 0 ? 'p-green' : 'p-gray'">
        <span class="d"></span>{{ Number(count) > 0 ? '命中' : '无结果' }}
      </span>
    </div>
    <div class="rc-value num">{{ count }}</div>
    <div v-if="details" class="rc-details">{{ details }}</div>
  </div>
</template>

<script setup>
/**
 * 查询结果统计卡片：用于在助手气泡中展示命中行数、过滤条件等概要信息。
 */
defineProps({
  title: { type: String, default: '命中行数' },
  subtitle: { type: String, default: '' },
  count: { type: [Number, String], required: true },
  details: { type: String, default: '' },
})
</script>

<style scoped>
.result-card {
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  box-shadow: var(--shadow-card);
  padding: 12px 14px;
}
.rc-head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.rc-title {
  font-size: 15px;
  font-weight: 650;
  color: var(--ink);
  letter-spacing: -0.1px;
  white-space: nowrap;
}
.rc-hint {
  font-size: 11.5px;
  color: var(--faint);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
.rc-head .pill {
  margin-left: auto;
  flex: none;
}
.rc-value {
  margin-top: 8px;
  font-size: 27px;
  font-weight: 700;
  letter-spacing: -0.6px;
  line-height: 1.1;
  color: var(--ink);
  font-variant-numeric: tabular-nums;
}
.rc-details {
  margin-top: 6px;
  font-size: 11.5px;
  color: var(--faint);
}
</style>
