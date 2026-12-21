<template>
  <div class="skeleton-loader" role="status" aria-busy="true" aria-label="加载中" data-testid="skeleton-loader">
    <!-- table 类型：模拟表格行 -->
    <div v-if="type === 'table'" class="sk-stack">
      <div
        v-for="i in count"
        :key="'row-' + i"
        class="flex items-center gap-3"
      >
        <div class="skeleton-line h-4 w-1/4 rounded" />
        <div class="skeleton-line h-4 w-1/3 rounded" />
        <div class="skeleton-line h-4 w-1/6 rounded" />
        <div class="skeleton-line h-4 w-1/5 rounded" />
      </div>
    </div>

    <!-- card 类型：模拟卡片网格 -->
    <div v-else-if="type === 'card'" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="i in count"
        :key="'card-' + i"
        class="sk-card"
      >
        <div class="skeleton-line h-5 w-2/3 rounded" />
        <div class="skeleton-line h-3 w-full rounded mt-3" />
        <div class="skeleton-line h-3 w-5/6 rounded mt-2" />
      </div>
    </div>

    <!-- text 类型：模拟文本段落 -->
    <div v-else-if="type === 'text'" class="sk-stack">
      <div
        v-for="i in count"
        :key="'text-' + i"
        class="skeleton-line h-3 rounded"
        :style="{ width: (100 - (i * 8)) + '%' }"
      />
    </div>

    <!-- circle 类型：模拟圆形头像/图标 -->
    <div v-else-if="type === 'circle'" class="flex items-center gap-4">
      <div
        v-for="i in count"
        :key="'circle-' + i"
        class="skeleton-line rounded-full"
        :style="{ width: '40px', height: '40px' }"
      />
    </div>

    <!-- chart 类型：模拟图表区域 -->
    <div v-else-if="type === 'chart'" class="sk-stack">
      <!-- 图表区域模拟 -->
      <div class="skeleton-box h-48 w-full rounded-lg" />
      <!-- 图例模拟 -->
      <div class="flex items-center gap-4">
        <div
          v-for="i in 3"
          :key="'legend-' + i"
          class="skeleton-line h-3 rounded"
          :style="{ width: (60 + i * 30) + 'px' }"
        />
      </div>
    </div>

    <!-- 默认回退：text 类型 -->
    <div v-else class="sk-stack">
      <div
        v-for="i in count"
        :key="'default-' + i"
        class="skeleton-line h-3 rounded"
        :style="{ width: (100 - (i * 8)) + '%' }"
      />
    </div>
  </div>
</template>

<script setup>
/**
 * SkeletonLoader — 通用骨架屏组件
 *
 * 底色 var(--neutral-200) + shimmer 渐变（var(--gray-200) → #fff）实现脉动加载效果，
 * 支持五种骨架形态。
 */
defineProps({
  /** 骨架屏类型：table | card | text | circle | chart */
  type: {
    type: String,
    default: 'text',
    validator: (val) => ['table', 'card', 'text', 'circle', 'chart'].includes(val),
  },
  /** 骨架条目数量 */
  count: {
    type: Number,
    default: 3,
    validator: (val) => val >= 1 && val <= 20,
  },
})
</script>

<style scoped>
.skeleton-loader {
  width: 100%;
}
.sk-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sk-card {
  background: var(--bg-card);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 16px;
  display: flex;
  flex-direction: column;
}
.skeleton-line,
.skeleton-box {
  position: relative;
  overflow: hidden;
  background: var(--neutral-200);
}
.skeleton-line::after,
.skeleton-box::after {
  content: "";
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, var(--gray-200) 25%, #fff 50%, var(--gray-200) 75%);
  background-size: 200% 100%;
  animation: sk-shimmer 1.4s ease-in-out infinite;
}
@keyframes sk-shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
@media (prefers-reduced-motion: reduce) {
  .skeleton-line::after,
  .skeleton-box::after {
    animation: none;
  }
}
</style>
