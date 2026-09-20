<template>
  <el-container class="app-layout">
    <div class="announcement">
      <span>新客注册即享专属礼遇</span>
      <span class="announcement-dot"></span>
      <span>满 ¥199 免运费</span>
      <span class="announcement-dot"></span>
      <span>安心售后服务</span>
    </div>

    <el-header class="app-header">
      <div class="header-content">
        <router-link to="/" class="brand">
          <span class="brand-mark"><span>Y</span></span>
          <span class="brand-copy">
            <strong>优优我思</strong>
            <small>NAIL ATELIER</small>
          </span>
        </router-link>

        <nav class="main-nav">
          <router-link to="/">当季精选</router-link>
          <router-link to="/nail-profiles" v-if="userStore.isLoggedIn">我的甲型</router-link>
          <router-link to="/orders" v-if="userStore.isLoggedIn">我的订单</router-link>
        </nav>

        <div class="search-box">
          <el-input
            v-model="keyword"
            placeholder="搜索你的下一款心动美甲"
            class="search-input"
            clearable
            @keyup.enter="goSearch"
          >
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <button class="search-button" type="button" aria-label="搜索" @click="goSearch">
            <el-icon><Search /></el-icon>
          </button>
        </div>

        <div class="nav-right">
          <template v-if="userStore.isLoggedIn">
            <el-badge :value="cartStore.totalCount" :hidden="cartStore.totalCount === 0" class="cart-badge">
              <button class="icon-button" type="button" aria-label="购物车" @click="$router.push('/cart')">
                <el-icon :size="20"><ShoppingCart /></el-icon>
              </button>
            </el-badge>
            <el-dropdown @command="handleCommand">
              <button class="user-chip" type="button">
                <span class="user-avatar">{{ userInitial }}</span>
                <span class="user-name">{{ userStore.userInfo?.nickname || userStore.userInfo?.username }}</span>
                <el-icon><ArrowDown /></el-icon>
              </button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                  <el-dropdown-item command="nail-profiles">我的甲型档案</el-dropdown-item>
                  <el-dropdown-item command="orders">我的订单</el-dropdown-item>
                  <el-dropdown-item v-if="userStore.isAdmin" command="admin">后台管理</el-dropdown-item>
                  <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
          <template v-else>
            <el-button text class="login-button" @click="$router.push('/login')">登录</el-button>
            <el-button type="primary" round @click="$router.push('/register')">加入我们</el-button>
          </template>
        </div>
      </div>
    </el-header>

    <el-main class="app-main"><router-view /></el-main>

    <footer class="app-footer">
      <div class="footer-content">
        <div class="footer-brand">
          <div class="footer-logo"><span class="brand-mark"><span>Y</span></span><strong>优优我思</strong></div>
          <p>把每一次指尖选择，变成属于你的风格表达。</p>
        </div>
        <div class="footer-links">
          <div><strong>购物指南</strong><router-link to="/">当季精选</router-link><router-link to="/cart">购物车</router-link></div>
          <div><strong>会员服务</strong><router-link to="/profile">个人中心</router-link><router-link to="/orders">我的订单</router-link></div>
          <div><strong>品质承诺</strong><span>精选设计</span><span>安心售后</span></div>
        </div>
      </div>
      <div class="footer-bottom">© 2026 优优我思 Nail Atelier · 为每一种美而设计</div>
    </footer>
  </el-container>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Search, ShoppingCart, ArrowDown } from '@element-plus/icons-vue'
import { useUserStore } from '@/store/models/user'
import { useCartStore } from '@/store/models/cart'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const cartStore = useCartStore()
const keyword = ref(route.query.keyword || '')
const userInitial = computed(() => (userStore.userInfo?.nickname || userStore.userInfo?.username || 'U').slice(0, 1).toUpperCase())

watch(() => route.query.keyword, (val) => {
  keyword.value = val || ''
})

function goSearch() {
  const value = keyword.value.trim()
  router.push(value ? { path: '/', query: { keyword: value } } : '/')
}

function handleCommand(cmd) {
  if (cmd === 'profile') router.push('/profile')
  else if (cmd === 'nail-profiles') router.push('/nail-profiles')
  else if (cmd === 'orders') router.push('/orders')
  else if (cmd === 'admin') router.push('/admin')
  else if (cmd === 'logout') {
    userStore.logout()
    router.push('/')
  }
}
</script>

<style scoped>
.app-layout { min-height: 100vh; display: flex; flex-direction: column; }
.announcement { height: 32px; display: flex; align-items: center; justify-content: center; gap: 12px; color: #fceef3; background: var(--brand-deep); font-size: 11px; letter-spacing: .08em; }
.announcement-dot { width: 3px; height: 3px; border-radius: 50%; background: #e9a8bf; }
.app-header { position: sticky; top: 0; z-index: 100; height: 74px; padding: 0 28px; border-bottom: 1px solid rgba(238, 229, 233, .88); background: rgba(255, 255, 255, .9); backdrop-filter: blur(18px); }
.header-content { max-width: 1280px; height: 100%; margin: 0 auto; display: flex; align-items: center; gap: 26px; }
.brand { display: inline-flex; align-items: center; gap: 10px; flex-shrink: 0; color: var(--brand-deep); }
.brand:hover { color: var(--brand-deep); }
.brand-mark { width: 38px; height: 38px; display: inline-flex; align-items: center; justify-content: center; border-radius: 13px 13px 18px 18px; color: #fff; background: linear-gradient(145deg, #de789e, #a83f69); box-shadow: 0 8px 18px rgba(173, 63, 105, .24); transform: rotate(-4deg); }
.brand-mark span { font-family: Georgia, serif; font-size: 21px; font-style: italic; transform: rotate(4deg); }
.brand-copy { display: flex; flex-direction: column; line-height: 1.05; }
.brand-copy strong { font-size: 19px; letter-spacing: .12em; }
.brand-copy small { margin-top: 4px; color: #a88e99; font-size: 8px; letter-spacing: .2em; }
.main-nav { display: flex; gap: 18px; flex-shrink: 0; }
.main-nav a { position: relative; color: #685a63; font-size: 13px; font-weight: 600; white-space: nowrap; }
.main-nav a::after { content: ""; position: absolute; right: 50%; bottom: -9px; left: 50%; height: 2px; border-radius: 2px; background: var(--brand-primary); transition: .2s ease; }
.main-nav a:hover::after, .main-nav a.router-link-active::after { right: 0; left: 0; }
.search-box { min-width: 220px; max-width: 390px; margin-left: auto; display: flex; flex: 1; }
.search-input :deep(.el-input__wrapper) { min-height: 42px; padding-left: 15px; border: 1px solid var(--line); border-right: 0; border-radius: 14px 0 0 14px; background: #fbf8f9; box-shadow: none; }
.search-button { width: 48px; border: 0; border-radius: 0 14px 14px 0; color: #fff; background: var(--brand-primary); cursor: pointer; transition: .2s; }
.search-button:hover { background: var(--brand-primary-hover); }
.nav-right { display: flex; align-items: center; gap: 10px; flex-shrink: 0; }
.icon-button { width: 42px; height: 42px; display: inline-flex; align-items: center; justify-content: center; border: 1px solid var(--line); border-radius: 14px; color: var(--brand-deep); background: #fff; cursor: pointer; transition: .2s; }
.icon-button:hover { color: var(--brand-primary); border-color: #e4b4c5; background: var(--brand-blush); }
.user-chip { height: 42px; display: inline-flex; align-items: center; gap: 8px; padding: 4px 10px 4px 5px; border: 1px solid var(--line); border-radius: 14px; color: var(--brand-ink); background: #fff; cursor: pointer; }
.user-avatar { width: 32px; height: 32px; display: inline-flex; align-items: center; justify-content: center; border-radius: 11px; color: #fff; background: linear-gradient(135deg, #df8eaa, #b74a73); font-size: 12px; font-weight: 700; }
.user-name { max-width: 90px; overflow: hidden; font-size: 12px; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.login-button { color: var(--brand-deep); }
.app-main { flex: 1; padding: 0; overflow: visible; }
.app-footer { margin-top: 70px; color: #d8c9cf; background: #35252e; }
.footer-content { max-width: 1200px; margin: 0 auto; padding: 52px 24px 38px; display: grid; grid-template-columns: 1.2fr 1fr; gap: 70px; }
.footer-logo { display: flex; align-items: center; gap: 12px; color: #fff; font-size: 20px; letter-spacing: .12em; }
.footer-brand p { max-width: 320px; margin-top: 16px; color: #a9959e; font-size: 13px; line-height: 1.8; }
.footer-links { display: grid; grid-template-columns: repeat(3, 1fr); gap: 34px; }
.footer-links div { display: flex; flex-direction: column; gap: 10px; }
.footer-links strong { margin-bottom: 4px; color: #fff; font-size: 13px; }
.footer-links a, .footer-links span { color: #bdaab2; font-size: 12px; }
.footer-links a:hover { color: #fff; }
.footer-bottom { padding: 18px 24px; border-top: 1px solid rgba(255,255,255,.08); color: #8f7c85; text-align: center; font-size: 11px; letter-spacing: .04em; }

@media (max-width: 980px) {
  .main-nav { display: none; }
  .header-content { gap: 14px; }
}

@media (max-width: 720px) {
  .announcement { gap: 7px; font-size: 9px; }
  .announcement span:nth-of-type(4), .announcement span:nth-of-type(5) { display: none; }
  .app-header { height: auto; padding: 10px 14px 12px; }
  .header-content { flex-wrap: wrap; }
  .brand-copy small { display: none; }
  .brand-copy strong { font-size: 16px; }
  .search-box { order: 3; min-width: 100%; max-width: none; }
  .nav-right { margin-left: auto; }
  .user-name { display: none; }
  .footer-content { grid-template-columns: 1fr; gap: 34px; padding-top: 38px; }
  .footer-links { gap: 18px; }
}
</style>
