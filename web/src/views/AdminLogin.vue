<template>
  <AuthShell admin eyebrow="SECURE ACCESS" title="管理中心" description="面向优优我思运营人员的安全管理入口。" >
    <div class="auth-form-heading"><span>ADMIN PORTAL</span><h2>管理员登录</h2><p>请输入授权管理账号</p></div>
    <el-form ref="formRef" :model="form" :rules="rules" class="auth-form" label-position="top">
      <el-form-item label="管理员账号" prop="username"><el-input v-model="form.username" placeholder="请输入管理员账号" :prefix-icon="User" /></el-form-item>
      <el-form-item label="密码" prop="password"><el-input v-model="form.password" type="password" placeholder="请输入密码" show-password :prefix-icon="Lock" @keyup.enter="handleLogin" /></el-form-item>
      <el-form-item><el-button class="submit-button" type="primary" round :loading="loading" @click="handleLogin">进入管理中心</el-button></el-form-item>
    </el-form>
    <div class="auth-footer"><router-link to="/">← 返回商城首页</router-link></div>
  </AuthShell>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import AuthShell from '@/components/AuthShell.vue'
import { useUserStore } from '@/store/models/user'

const router = useRouter()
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
      if (res.data?.user?.role !== 'admin') {
        ElMessage.error('该账号没有管理员权限')
        userStore.logout()
        return
      }
      ElMessage.success('欢迎进入管理中心')
      router.push('/admin')
    }
  } finally {
    loading.value = false
  }
}
</script>
