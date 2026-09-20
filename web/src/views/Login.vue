<template>
  <AuthShell title="欢迎回来" description="继续探索你的专属美甲灵感，让每一次选择都更接近理想中的自己。">
    <div class="auth-form-heading"><span>MEMBER LOGIN</span><h2>会员登录</h2><p>使用你的账号继续旅程</p></div>
    <el-form ref="formRef" :model="form" :rules="rules" class="auth-form" label-position="top">
      <el-form-item label="用户名" prop="username">
        <el-input v-model="form.username" placeholder="请输入用户名" :prefix-icon="User" />
      </el-form-item>
      <el-form-item label="密码" prop="password">
        <el-input v-model="form.password" type="password" placeholder="请输入密码" show-password :prefix-icon="Lock" @keyup.enter="handleLogin" />
      </el-form-item>
      <el-form-item><el-button class="submit-button" type="primary" round :loading="loading" @click="handleLogin">登录</el-button></el-form-item>
    </el-form>
    <div class="auth-footer">还没有账号？<router-link to="/register">立即注册</router-link></div>
  </AuthShell>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import AuthShell from '@/components/AuthShell.vue'
import { useUserStore } from '@/store/models/user'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const formRef = ref(null)
const loading = ref(false)
const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

async function handleLogin() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  loading.value = true
  try {
    const res = await userStore.login({ ...form })
    if (res.code === 0) {
      ElMessage.success('欢迎回来')
      const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/') ? route.query.redirect : '/'
      router.push(redirect)
    }
  } finally {
    loading.value = false
  }
}
</script>
