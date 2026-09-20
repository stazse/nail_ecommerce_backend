<template>
  <div v-if="visible" class="modal-overlay">
    <div class="modal-content">
      <div class="modal-header">
        <h3>编辑用户</h3>
      </div>
      <div class="modal-body">
        <div class="form-group">
          <label>用户名</label>
          <input type="text" :value="form.username" disabled class="disabled-input">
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
        
      </div>
      <div class="modal-footer">
        <button class="btn-cancel" @click="handleClose">取消</button>
        <button class="btn-submit" @click="handleSubmit">确定</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted, onUnmounted, watch } from 'vue'

const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  user: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['close', 'success'])

const originalUser = ref({})

const form = reactive({
  id: 0,
  username: '',
  nickname: '',
  phone: '',
  email: ''
})

const resetForm = () => {
  form.id = originalUser.value.ID || 0
  form.username = originalUser.value.username || ''
  form.nickname = originalUser.value.nickname || ''
  form.phone = originalUser.value.phone || ''
  form.email = originalUser.value.email || ''
}

watch(() => props.visible, (newVal) => {
  if (newVal) {
    // 保存原始数据
    originalUser.value = { ...props.user }
    resetForm()
  }
})

const handleClose = () => {
  emit('close')
}

const handleSubmit = async () => {
  if (!form.id) {
    alert('用户ID无效')
    return
  }
  
  try {
    const response = await fetch('/api/admin/users', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ID: form.id,
        username: form.username,
        nickname: form.nickname,
        phone: form.phone,
        email: form.email
      })
    })
    
    if (response.ok) {
      alert('更新成功')
      emit('success', { ...form })
      emit('close')
    } else {
      const result = await response.json()
      alert(result.error || '更新失败')
    }
  } catch (error) {
    console.error('更新用户失败:', error)
    alert('更新失败')
  }
}

const handleKeydown = (e) => {
  if (e.key === 'Escape') {
    e.preventDefault()
  }
}

onMounted(() => {
  document.body.style.overflow = 'hidden'
  document.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  document.body.style.overflow = ''
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<style scoped>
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

.form-group .disabled-input {
  background-color: #f5f5f5;
  color: #999;
  cursor: not-allowed;
}

.form-group label input[type="checkbox"] {
  width: auto;
  margin-right: 5px;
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