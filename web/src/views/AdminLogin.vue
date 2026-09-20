<template>
  <div class="admin-login-page">
    <el-card class="admin-login-card" shadow="always">
      <template #header>
        <h2 class="card-title">管理员登录</h2>
      </template>
      <el-form :model="form" :rules="rules" ref="formRef" label-position="top">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" placeholder="请输入管理员账号" :prefix-icon="User" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="form.password" type="password" placeholder="请输入密码" show-password :prefix-icon="Lock" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="handleLogin" style="width: 100%">
            管理员登录
          </el-button>
        </el-form-item>
      </el-form>
      <div class="card-footer">
        <router-link to="/">返回首页</router-link>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { useUserStore } from '@/store/models/user'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref(null)
const loading = ref(false)

const form = reactive({
  username: '',
  password: ''
})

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
        ElMessage.error('非管理员账号')
        userStore.logout()
        return
      }
      ElMessage.success('登录成功')
      router.push('/admin')
    }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.admin-login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.admin-login-card {
  width: 400px;
  border-radius: 12px;
}

.card-title {
  text-align: center;
  margin: 0;
  color: #667eea;
}

.card-footer {
  text-align: center;
  font-size: 14px;
}

.card-footer a {
  color: #667eea;
}
</style>
