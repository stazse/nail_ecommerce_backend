<template>
  <div class="admin-login-container">
    <h1>管理员登录</h1>
    <form @submit.prevent="handleSubmit">
      <div class="form-group">
        <label>用户名</label>
        <input v-model="form.username" type="text" placeholder="请输入用户名" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input v-model="form.password" type="password" placeholder="请输入密码" />
      </div>
      <button type="submit">登录</button>
    </form>
    <p v-if="message" :class="messageType">{{ message }}</p>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { login } from '../api/user'

const form = ref({
  username: '',
  password: ''
})

const message = ref('')
const messageType = ref('success')

const handleSubmit = async () => {
  try {
    const response = await login(form.value)
    if (response.user && response.user.role === 'admin') {
      localStorage.setItem('token', 'admin_token')
      localStorage.setItem('role', 'admin')
      window.location.href = '/admin'
    } else {
      message.value = '非管理员账号'
      messageType.value = 'error'
    }
  } catch (error) {
    message.value = '登录失败，请检查用户名和密码'
    messageType.value = 'error'
  }
}
</script>

<style scoped>
.admin-login-container {
  max-width: 400px;
  margin: 100px auto;
  padding: 30px;
  border: 1px solid #ddd;
  border-radius: 8px;
}

.form-group {
  margin-bottom: 15px;
}

.form-group label {
  display: block;
  margin-bottom: 5px;
}

.form-group input {
  width: 100%;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
}

button {
  width: 100%;
  padding: 10px;
  background-color: #3498db;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

button:hover {
  background-color: #2980b9;
}

.success {
  color: green;
}

.error {
  color: red;
}
</style>