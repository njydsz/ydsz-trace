<template>
  <div :class="{ 'pb-16': isMobile && showTabBar }">
    <router-view />
    <MobileNav v-if="isMobile && showTabBar" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useBreakpoint } from '@/composables/useBreakpoint'
import MobileNav from '@/components/MobileNav.vue'

const { isMobile } = useBreakpoint()
const route = useRoute()

// 登录页为独立全屏布局，不挂载底部导航（V2 视觉走查修正）。
const showTabBar = computed(() => route.path !== '/login')
</script>
