<template>
  <component :is="layout">
    <router-view />
  </component>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/AppLayout.vue'

const route = useRoute()

const layout = computed(() => {
  if (route.path.startsWith('/admin') && route.path !== '/admin/login') {
    return 'div'
  }
  return AppLayout
})
</script>

<style>
:root {
  --brand-pink: #ff69b4;
  --brand-dark: #c0487e;
  --brand-light: #ffb6d9;
  --el-color-primary: #ff69b4;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  color: #333;
  background: #f5f7fa;
}

a {
  color: var(--brand-pink);
  text-decoration: none;
}

a:hover {
  color: var(--brand-dark);
}
</style>
