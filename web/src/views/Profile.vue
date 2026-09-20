<template>
  <div class="profile-page">
    <h2>个人中心</h2>
    <el-card class="profile-card" shadow="never">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="用户名">{{ userStore.userInfo?.username }}</el-descriptions-item>
        <el-descriptions-item label="昵称">{{ userStore.userInfo?.nickname || '-' }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{ userStore.userInfo?.phone || '-' }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ userStore.userInfo?.email || '-' }}</el-descriptions-item>
        <el-descriptions-item label="角色">
          <el-tag :type="userStore.isAdmin ? 'warning' : 'info'" size="small">
            {{ userStore.isAdmin ? '管理员' : '普通用户' }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>
    <div class="profile-links">
      <el-button @click="$router.push('/orders')">我的订单</el-button>
      <el-button @click="$router.push('/cart')">购物车</el-button>
      <el-button v-if="userStore.isAdmin" type="warning" @click="$router.push('/admin')">后台管理</el-button>
    </div>
  </div>
</template>

<script setup>
import { useUserStore } from '@/store/models/user'

const userStore = useUserStore()
</script>

<style scoped>
.profile-page {
  max-width: 600px;
  margin: 0 auto;
  padding: 20px;
}

.profile-page h2 {
  margin-bottom: 24px;
  color: #333;
}

.profile-card {
  margin-bottom: 24px;
}

.profile-links {
  display: flex;
  gap: 12px;
}
</style>
