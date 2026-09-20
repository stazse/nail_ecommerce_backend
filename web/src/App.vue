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
  --brand-primary: #c94f7c;
  --brand-primary-hover: #ad3f69;
  --brand-deep: #562b3c;
  --brand-ink: #2f2530;
  --brand-muted: #786c75;
  --brand-soft: #f8dfe8;
  --brand-blush: #fff4f7;
  --surface: #ffffff;
  --surface-soft: #fbf8f9;
  --line: #eee5e9;
  --shadow-sm: 0 8px 24px rgba(82, 43, 60, 0.07);
  --shadow-md: 0 18px 50px rgba(82, 43, 60, 0.12);
  --radius-sm: 10px;
  --radius-md: 18px;
  --radius-lg: 28px;
  --brand-pink: var(--brand-primary);
  --brand-dark: var(--brand-primary-hover);
  --brand-light: var(--brand-soft);
  --el-color-primary: #c94f7c;
  --el-color-primary-light-3: #d97fa0;
  --el-color-primary-light-5: #e5a6bb;
  --el-color-primary-light-7: #f1ceda;
  --el-color-primary-light-8: #f7e0e8;
  --el-color-primary-light-9: #fcf2f5;
  --el-color-primary-dark-2: #a53e66;
  --el-border-radius-base: 10px;
  --el-border-color: #eee5e9;
  --el-fill-color-light: #fbf7f9;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  min-width: 320px;
  font-family: Inter, "PingFang SC", "Microsoft YaHei", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  color: var(--brand-ink);
  background:
    radial-gradient(circle at 8% 8%, rgba(248, 223, 232, 0.55), transparent 24rem),
    var(--surface-soft);
  -webkit-font-smoothing: antialiased;
}

a {
  color: var(--brand-pink);
  text-decoration: none;
}

a:hover {
  color: var(--brand-dark);
}

button,
input,
textarea {
  font: inherit;
}

::selection {
  color: #fff;
  background: var(--brand-primary);
}

::-webkit-scrollbar {
  width: 10px;
  height: 10px;
}

::-webkit-scrollbar-thumb {
  border: 2px solid transparent;
  border-radius: 999px;
  background: #d9c7ce;
  background-clip: padding-box;
}

.el-button {
  font-weight: 600;
}

.el-button--primary {
  box-shadow: 0 8px 18px rgba(201, 79, 124, 0.2);
}

.el-card {
  --el-card-border-color: var(--line);
}

.el-dialog {
  border-radius: var(--radius-md);
}
</style>
