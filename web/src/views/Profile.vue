<template>
  <div class="profile-page">
    <section class="profile-hero">
      <div class="profile-avatar">{{ initial }}</div>
      <div class="profile-intro">
        <span>MEMBER PROFILE</span>
        <h1>{{ userStore.userInfo?.nickname || userStore.userInfo?.username }}</h1>
        <p>@{{ userStore.userInfo?.username }} · {{ userStore.isAdmin ? '管理员会员' : '优优我思会员' }}</p>
      </div>
      <div class="member-mark">YOUYOU<br><strong>MEMBER</strong></div>
    </section>

    <div class="profile-grid">
      <section class="info-card">
        <div class="card-heading"><div><span>PERSONAL INFO</span><h2>个人信息</h2></div><el-tag :type="userStore.isAdmin ? 'warning' : 'primary'" round>{{ userStore.isAdmin ? '管理员' : '普通会员' }}</el-tag></div>
        <div class="info-list">
          <div><small>用户名</small><strong>{{ userStore.userInfo?.username || '-' }}</strong></div>
          <div><small>昵称</small><strong>{{ userStore.userInfo?.nickname || '尚未设置' }}</strong></div>
          <div><small>手机号</small><strong>{{ userStore.userInfo?.phone || '尚未设置' }}</strong></div>
          <div><small>邮箱</small><strong>{{ userStore.userInfo?.email || '尚未设置' }}</strong></div>
        </div>
      </section>

      <aside class="quick-card">
        <span>QUICK ACCESS</span><h2>快捷入口</h2>
        <button type="button" @click="$router.push('/orders')"><i>01</i><p><strong>我的订单</strong><small>查看订单进度与历史</small></p><b>→</b></button>
        <button type="button" @click="$router.push('/nail-profiles')"><i>02</i><p><strong>我的甲型档案</strong><small>管理十指尺寸与测量记录</small></p><b>→</b></button>
        <button type="button" @click="$router.push('/cart')"><i>03</i><p><strong>购物车</strong><small>继续完成你的选择</small></p><b>→</b></button>
        <button v-if="userStore.isAdmin" type="button" @click="$router.push('/admin')"><i>04</i><p><strong>后台管理</strong><small>进入经营管理中心</small></p><b>→</b></button>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useUserStore } from '@/store/models/user'

const userStore = useUserStore()
const initial = computed(() => (userStore.userInfo?.nickname || userStore.userInfo?.username || 'U').slice(0, 1).toUpperCase())
</script>

<style scoped>
.profile-page { max-width: 1040px; min-height: 650px; margin: 0 auto; padding: 54px 24px 60px; }
.profile-hero { position: relative; min-height: 230px; padding: 44px; display: flex; align-items: center; gap: 26px; overflow: hidden; border-radius: 28px; color: #fff; background: linear-gradient(135deg, #5b3042, #8d425f 58%, #d27a9b); box-shadow: var(--shadow-md); }
.profile-hero::after { content: ""; position: absolute; width: 300px; height: 300px; right: -60px; top: -120px; border: 1px solid rgba(255,255,255,.18); border-radius: 50%; box-shadow: 0 0 0 55px rgba(255,255,255,.04); }
.profile-avatar { width: 98px; height: 98px; display: flex; align-items: center; justify-content: center; flex-shrink: 0; border: 2px solid rgba(255,255,255,.55); border-radius: 34px; color: #7e3854; background: #fceaf0; font-family: Georgia, serif; font-size: 42px; font-style: italic; box-shadow: 0 18px 35px rgba(38,15,24,.2); transform: rotate(-4deg); }
.profile-intro { position: relative; z-index: 1; }
.profile-intro > span { color: #efbdcf; font-size: 9px; font-weight: 800; letter-spacing: .22em; }
.profile-intro h1 { margin: 9px 0 8px; font-family: Georgia, "Songti SC", serif; font-size: 37px; font-weight: 500; }
.profile-intro p { color: #e1c7d1; font-size: 12px; }
.member-mark { position: relative; z-index: 1; margin-left: auto; color: rgba(255,255,255,.5); font-family: Georgia, serif; font-size: 11px; line-height: 1.5; letter-spacing: .2em; text-align: right; }
.member-mark strong { color: #fff; font-size: 20px; }
.profile-grid { margin-top: 22px; display: grid; grid-template-columns: 1.2fr .8fr; gap: 22px; }
.info-card, .quick-card { padding: 28px; border: 1px solid var(--line); border-radius: 22px; background: #fff; box-shadow: var(--shadow-sm); }
.card-heading { display: flex; align-items: flex-start; justify-content: space-between; }
.card-heading span, .quick-card > span { color: var(--brand-primary); font-size: 9px; font-weight: 800; letter-spacing: .2em; }
.card-heading h2, .quick-card h2 { margin-top: 7px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 24px; font-weight: 500; }
.info-list { margin-top: 24px; display: grid; grid-template-columns: repeat(2, 1fr); gap: 14px; }
.info-list > div { padding: 17px; display: flex; flex-direction: column; border-radius: 14px; background: #fbf8f9; }
.info-list small { color: #ad99a1; font-size: 9px; }
.info-list strong { margin-top: 7px; color: #66535c; font-size: 13px; }
.quick-card > button { width: 100%; margin-top: 13px; padding: 14px 6px; display: flex; align-items: center; gap: 12px; border: 0; border-top: 1px solid var(--line); color: inherit; background: transparent; text-align: left; cursor: pointer; }
.quick-card > button:first-of-type { margin-top: 18px; }
.quick-card i { color: #c7879f; font-family: Georgia, serif; font-size: 12px; font-style: normal; }
.quick-card p { display: flex; flex: 1; flex-direction: column; }
.quick-card strong { color: var(--brand-deep); font-size: 13px; }
.quick-card small { margin-top: 3px; color: #aa969f; font-size: 9px; }
.quick-card b { color: var(--brand-primary); font-size: 16px; transition: transform .2s; }
.quick-card button:hover b { transform: translateX(4px); }

@media (max-width: 760px) {
  .profile-page { padding: 36px 14px; }
  .profile-hero { padding: 32px 24px; }
  .member-mark { display: none; }
  .profile-grid { grid-template-columns: 1fr; }
}

@media (max-width: 520px) {
  .profile-hero { align-items: flex-start; flex-direction: column; }
  .profile-avatar { width: 76px; height: 76px; border-radius: 26px; font-size: 32px; }
  .info-list { grid-template-columns: 1fr; }
}
</style>
