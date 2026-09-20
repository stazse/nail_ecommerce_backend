<template>
  <div class="register-container">
    <h1>用户注册</h1>
    <form @submit.prevent="handleSubmit">
      <div class="form-group">
        <label>用户名</label>
        <input v-model="form.username" type="text" placeholder="请输入用户名" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input v-model="form.password" type="password" placeholder="请输入密码" />
      </div>
      <div class="form-group">
        <label>昵称</label>
        <input v-model="form.nickname" type="text" placeholder="请输入昵称" />
      </div>
      <div class="form-group">
        <label>手机号</label>
        <input v-model="form.phone" type="tel" placeholder="请输入手机号" />
      </div>
      <div class="form-group">
        <label>邮箱</label>
        <input v-model="form.email" type="email" placeholder="请输入邮箱" />
      </div>
      <button type="submit">注册</button>
    </form>
    <p v-if="message" :class="messageType">{{ message }}</p>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { register } from '../api/user'

const form = ref({
  username: '',
  password: '',
  nickname: '',
  phone: '',
  email: ''
})

const message = ref('')
const messageType = ref('success')

const handleSubmit = async () => {
  try {
    await register(form.value)
    message.value = '注册成功!'
    messageType.value = 'success'
    form.value = { username: '', password: '', nickname: '', phone: '', email: '' }
  } catch (error) {
    message.value = '注册失败，请重试'
    messageType.value = 'error'
  }
}
</script>

<style scoped>
.register-container {
  max-width: 400px;
  margin: 50px auto;
  padding: 20px;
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