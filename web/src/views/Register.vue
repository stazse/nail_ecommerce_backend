<template>
  <AuthShell title="成为会员" description="保存你的心动选择，轻松管理订单，和我们一起发现更多指尖灵感。">
    <div class="auth-form-heading"><span>CREATE ACCOUNT</span><h2>加入优优我思</h2><p>几步完成注册，开启专属体验</p></div>
    <el-form ref="formRef" :model="form" :rules="rules" class="auth-form" label-position="top">
      <div class="form-grid">
        <el-form-item label="用户名" prop="username"><el-input v-model="form.username" placeholder="至少3个字符" :prefix-icon="User" /></el-form-item>
        <el-form-item label="昵称"><el-input v-model="form.nickname" placeholder="给自己一个好听的名字" :prefix-icon="User" /></el-form-item>
        <el-form-item label="密码" prop="password"><el-input v-model="form.password" type="password" placeholder="至少6个字符" show-password :prefix-icon="Lock" /></el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword"><el-input v-model="form.confirmPassword" type="password" placeholder="再次输入密码" show-password :prefix-icon="Lock" /></el-form-item>
        <el-form-item label="手机号"><el-input v-model="form.phone" placeholder="选填" :prefix-icon="Phone" /></el-form-item>
        <el-form-item label="邮箱"><el-input v-model="form.email" placeholder="选填" :prefix-icon="Message" /></el-form-item>
      </div>
      <el-form-item><el-button class="submit-button" type="primary" round :loading="loading" @click="handleRegister">创建账号</el-button></el-form-item>
    </el-form>
    <div class="auth-footer">已经是会员？<router-link to="/login">立即登录</router-link></div>
  </AuthShell>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock, Phone, Message } from '@element-plus/icons-vue'
import AuthShell from '@/components/AuthShell.vue'
import { useUserStore } from '@/store/models/user'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref(null)
const loading = ref(false)
const form = reactive({ username: '', password: '', confirmPassword: '', nickname: '', phone: '', email: '' })
const validatePassword = (rule, value, callback) => {
  if (!value) callback(new Error('请输入密码'))
  else if (value.length < 6) callback(new Error('密码至少6个字符'))
  else callback()
}
const validateConfirm = (rule, value, callback) => {
  if (!value) callback(new Error('请确认密码'))
  else if (value !== form.password) callback(new Error('两次密码不一致'))
  else callback()
}
const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }, { min: 3, message: '至少3个字符', trigger: 'blur' }],
  password: [{ required: true, validator: validatePassword, trigger: 'blur' }],
  confirmPassword: [{ required: true, validator: validateConfirm, trigger: 'blur' }]
}

async function handleRegister() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  loading.value = true
  try {
    const res = await userStore.register({
      username: form.username, password: form.password, nickname: form.nickname, phone: form.phone, email: form.email
    })
    if (res.code === 0) {
      ElMessage.success('注册成功，请登录')
      router.push('/login')
    }
  } finally {
    loading.value = false
  }
}
</script>
