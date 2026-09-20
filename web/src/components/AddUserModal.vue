<template>
  <div v-if="visible" class="modal-overlay">
    <div class="modal-content">
      <div class="modal-header">
        <h3>新增用户</h3>
      </div>
      <div class="modal-body">
        <div class="form-group">
          <label>用户名 *</label>
          <input type="text" v-model="form.username" placeholder="请输入用户名">
        </div>
        <div class="form-group">
          <label>密码 *</label>
          <input type="password" v-model="form.password" placeholder="请输入密码（至少6位）">
        </div>
        <div class="form-group">
          <label>确认密码 *</label>
          <input type="password" v-model="form.confirmPassword" placeholder="请再次输入密码">
        </div>
        <div class="form-group">
          <label>昵称</label>
          <input type="text" v-model="form.nickname" placeholder="请输入昵称">
        </div>
        <div class="form-group">
          <label>手机号</label>
          <input type="text" v-model="form.phone" placeholder="请输入手机号">
        </div>
        <div class="form-group">
          <label>邮箱</label>
          <input type="email" v-model="form.email" placeholder="请输入邮箱">
        </div>
        <div class="form-group">
          <label>用户角色</label>
          <select v-model="form.role">
            <option value="user">普通用户</option>
            <option value="admin">管理员</option>
          </select>
        </div>
      </div>
      <div class="modal-footer">
        <button class="btn-cancel" @click="handleClose">取消</button>
        <button class="btn-submit" @click="handleSubmit">确定</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive } from 'vue'

const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'success'])

const form = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  nickname: '',
  phone: '',
  email: '',
  role: 'user'
})

const resetForm = () => {
  form.username = ''
  form.password = ''
  form.confirmPassword = ''
  form.nickname = ''
  form.phone = ''
  form.email = ''
  form.role = 'user'
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const handleSubmit = async () => {
  // 验证用户名
  if (!form.username) {
    alert('请输入用户名')
    return
  }
  
  // 验证密码
  if (!form.password) {
    alert('请输入密码')
    return
  }
  
  // 验证密码长度
  if (form.password.length < 6) {
    alert('密码长度至少6位')
    return
  }
  
  // 验证确认密码
  if (!form.confirmPassword) {
    alert('请输入确认密码')
    return
  }
  
  // 验证两次密码一致
  if (form.password !== form.confirmPassword) {
    alert('两次输入的密码不一致')
    return
  }
  
  try {
    const response = await fetch('/api/admin/users', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        username: form.username,
        password: form.password,
        nickname: form.nickname,
        phone: form.phone,
        email: form.email,
        role: form.role
      })
    })
    const result = await response.json()
    if (response.ok) {
      alert('用户创建成功')
      resetForm()
      emit('success')
      emit('close')
    } else {
      alert(result.error || '创建用户失败')
    }
  } catch (error) {
    console.error('创建用户失败:', error)
    alert('创建用户失败')
  }
}

// 阻止键盘事件关闭弹窗
import { onMounted, onUnmounted } from 'vue'
const handleKeydown = (e) => {
  // 阻止 ESC 键关闭
  if (e.key === 'Escape') {
    e.preventDefault()
  }
}

onMounted(() => {
  // 禁用页面滚动
  document.body.style.overflow = 'hidden'
  document.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  document.body.style.overflow = ''
  document.removeEventListener('keydown', handleKeydown)
})

// 监听visible变化，重置表单
import { watch } from 'vue'
watch(() => props.visible, (newVal) => {
  if (!newVal) {
    resetForm()
  }
})
</script>

<style scoped>
/* 模态框样式 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-color: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  cursor: not-allowed;
}

.modal-content {
  cursor: default;
}

.modal-content {
  background-color: white;
  border-radius: 8px;
  width: 450px;
  max-width: 90%;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  border-bottom: 1px solid #eee;
}

.modal-header h3 {
  margin: 0;
  font-size: 16px;
}

.modal-close {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #999;
  line-height: 1;
}

.modal-body {
  padding: 20px;
}

.form-group {
  margin-bottom: 15px;
}

.form-group label {
  display: block;
  margin-bottom: 5px;
  font-size: 14px;
  color: #333;
}

.form-group input,
.form-group select {
  width: 100%;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  box-sizing: border-box;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 15px 20px;
  border-top: 1px solid #eee;
}

.btn-cancel {
  padding: 8px 20px;
  border: 1px solid #ddd;
  background-color: white;
  color: #666;
  border-radius: 4px;
  cursor: pointer;
}

.btn-submit {
  padding: 8px 20px;
  background-color: #3498db;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.btn-cancel:hover {
  background-color: #f8f9fa;
}

.btn-submit:hover {
  background-color: #2980b9;
}
</style>