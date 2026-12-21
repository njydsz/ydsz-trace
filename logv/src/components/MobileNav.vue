<template>
  <nav
    class="mn"
    :style="{ paddingBottom: 'max(0.5rem, env(safe-area-inset-bottom))' }"
  >
    <ul class="mn-list">
      <li v-for="tab in tabs" :key="tab.path" class="mn-item">
        <router-link
          :to="tab.path"
          class="mn-link"
          active-class="mn-link--active"
        >
          <span class="mn-ico">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <component :is="tab.icon" />
            </svg>
          </span>
          <span class="mn-label">{{ tab.label }}</span>
        </router-link>
      </li>
    </ul>
  </nav>
</template>

<script setup>
// 移动端底部导航。
//
// V2.1-07 修复：原先指向 /search /stats /history /settings 等不存在的路由，
// 点击后全部落到 catch-all → /dashboard，属于死链。现改为真实存在的路由。
//
// 路径必须与 router/index.js 中的子路由一致：
//   /conversation 对话工作台、/logs 历史检索、/tail 实时追踪、
//   /alerts 预警、/dashboard 平台总览
import { h } from 'vue'

function icon(paths) {
  return () => h('svg', {
    width: '22',
    height: '22',
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    'stroke-width': '2',
    'stroke-linecap': 'round',
    'stroke-linejoin': 'round',
  }, paths.map((d) => h('path', { d })))
}

const tabs = [
  {
    path: '/conversation',
    label: '对话',
    icon: icon(['M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z']),
  },
  {
    path: '/logs',
    label: '检索',
    icon: icon(['M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z', 'M21 21l-4.35-4.35']),
  },
  {
    path: '/tail',
    label: '实时',
    icon: icon(['M13 2L3 14h9l-1 8 10-12h-9l1-8z']),
  },
  {
    path: '/alerts',
    label: '预警',
    icon: icon(['M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9', 'M13.73 21a2 2 0 0 1-3.46 0']),
  },
  {
    path: '/dashboard',
    label: '总览',
    icon: icon(['M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z', 'M9 22V12h6v10']),
  },
]
</script>

<style scoped>
.mn {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 50;
  background: var(--panel);
  border-top: 1px solid var(--line);
  box-shadow: var(--shadow-md);
}
@media (min-width: 768px) {
  .mn {
    display: none;
  }
}
.mn-list {
  display: flex;
  align-items: center;
  height: 56px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.mn-item {
  flex: 1;
  min-width: 0;
}
.mn-link {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  height: 100%;
  color: var(--muted);
  font-size: 10.5px;
  font-weight: 500;
  text-decoration: none;
  transition: color var(--transition-fast), background var(--transition-fast);
}
.mn-link:hover {
  color: var(--ink-2);
}
.mn-link--active {
  color: var(--brand-600);
  background: var(--brand-50);
  font-weight: 600;
}
.mn-link--active::before {
  content: "";
  position: absolute;
  top: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 28px;
  height: 2px;
  border-radius: 0 0 2px 2px;
  background: var(--brand-500);
}
.mn-ico {
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.mn-ico svg {
  width: 20px;
  height: 20px;
  display: block;
}
.mn-label {
  line-height: 1;
}
</style>
