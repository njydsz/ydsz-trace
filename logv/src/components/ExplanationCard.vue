<template>
  <div class="explain-card">
    <div class="sec-t">检索解释</div>
    <div class="kvrow">
      <span class="k">用户意图</span>
      <span class="v">{{ userIntent }}</span>
    </div>
    <div class="kvrow">
      <span class="k">DSL 条件</span>
      <span class="v"><span class="mono">{{ dslConditions }}</span></span>
    </div>
    <div class="kvrow">
      <span class="k">匹配行数</span>
      <span class="v">
        <span class="pill" :class="matchCount > 0 ? 'p-green' : 'p-gray'">
          <span class="d"></span>{{ matchCount }} 行
        </span>
      </span>
    </div>
  </div>
</template>

<script setup>
/**
 * FR-501 自然语言转 DSL 解释卡。
 * 将用户自然语言意图翻译为后端检索条件，以标签可视化"理解→条件→结果"。
 */
defineProps({
  userIntent: { type: String, required: true },
  dslConditions: { type: String, required: true },
  matchCount: { type: Number, required: true },
})
</script>

<style scoped>
.explain-card {
  margin-top: 8px;
  padding: 12px 14px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
  box-shadow: var(--shadow-card);
}
.explain-card .sec-t {
  font-size: 12px;
  margin-bottom: 6px;
}
.explain-card .kvrow {
  padding: 7px 0;
  font-size: 13px;
}
.explain-card .kvrow .v {
  min-width: 0;
  word-break: break-all;
}
</style>
