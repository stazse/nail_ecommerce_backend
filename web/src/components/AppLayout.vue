<template>
  <el-container class="app-layout">
    <el-header class="app-header">
      <div class="header-content">
        <router-link to="/" class="logo">优优我思</router-link>
        <div class="search-box">
          <el-input
            v-model="keyword"
            placeholder="搜索美甲商品..."
            class="search-input"
            clearable
            @keyup.enter="goSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" @click="goSearch">搜索</el-button>
        </div>
        <div class="nav-right">
          <template v-if="userStore.isLoggedIn">
            <el-badge :value="cartStore.totalCount" :hidden="cartStore.totalCount === 0" class="cart-badge">
              <el-button text @click="$router.push('/cart')">
                <el-icon :size="22"><ShoppingCart /></el-icon>
              </el-button>
            </el-badge>
            <el-dropdown @command="handleCommand">
              <span class="user-dropdown">
                {{ userStore.userInfo?.nickname || userStore.userInfo?.username }}
                <el-icon><ArrowDown /></el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                  <el-dropdown-item command="orders">我的订单</el-dropdown-item>
                  <el-dropdown-item v-if="userStore.isAdmin" command="admin">后台管理</el-dropdown-item>
                  <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
          <template v-else>
            <el-button text @click="$router.push('/login')">登录</el-button>
            <el-button text @click="$router.push('/register')">注册</el-button>
            <el-button text @click="$router.push('/admin/login')">管理员</el-button>
          </template>
        </div>
      </div>
    </el-header>
    <el-main>
      <router-view />
    </el-main>
    <el-footer class="app-footer">
      <p>&copy; 2026 优优我思 Nail Ecommerce. All rights reserved.</p>
    </el-footer>
  </el-container>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Search, ShoppingCart, ArrowDown } from '@element-plus/icons-vue'
import { useUserStore } from '@/store/models/user'
import { useCartStore } from '@/store/models/cart'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const cartStore = useCartStore()

const keyword = ref(route.query.keyword || '')

watch(() => route.query.keyword, (val) => {
  keyword.value = val || ''
})

function goSearch() {
  if (keyword.value.trim()) {
    router.push({ path: '/', query: { keyword: keyword.value.trim() } })
  } else {
    router.push('/')
  }
}

function handleCommand(cmd) {
  if (cmd === 'profile') router.push('/profile')
  else if (cmd === 'orders') router.push('/orders')
  else if (cmd === 'admin') router.push('/admin')
  else if (cmd === 'logout') {
    userStore.logout()
    router.push('/')
  }
}
</script>

<style scoped>
.app-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  background: #fff;
  border-bottom: 1px solid #f0f0f0;
  box-shadow: 0 1px 4px rgba(0,0,0,0.04);
  padding: 0 20px;
  height: 64px;
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-content {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  height: 100%;
  gap: 24px;
}

.logo {
  font-size: 24px;
  font-weight: bold;
  color: #ff69b4;
  text-decoration: none;
  flex-shrink: 0;
}

.search-box {
  flex: 1;
  max-width: 500px;
  display: flex;
  gap: 0;
}

.search-box .search-input {
  flex: 1;
}

.search-box .search-input :deep(.el-input__wrapper) {
  border-radius: 4px 0 0 4px;
}

.search-box .el-button {
  border-radius: 0 4px 4px 0;
  margin-left: -1px;
  background-color: #ff69b4;
  border-color: #ff69b4;
}

.search-box .el-button:hover {
  background-color: #e85d9a;
  border-color: #e85d9a;
}

.nav-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.cart-badge {
  margin-right: 4px;
}

.user-dropdown {
  cursor: pointer;
  color: #333;
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
}

.app-footer {
  text-align: center;
  padding: 20px;
  color: #999;
  font-size: 13px;
  border-top: 1px solid #f0f0f0;
  margin-top: auto;
}
</style>
