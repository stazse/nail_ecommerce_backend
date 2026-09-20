<template>
  <div v-if="visible" class="modal-overlay">
    <div class="modal-content">
      <div class="modal-header">
        <h3>确认删除</h3>
      </div>
      <div class="modal-body">
        <p>确定删除用户 <strong>{{ userInfo.username }}</strong> 吗？</p>
        <p class="warning">此操作不可撤销！</p>
      </div>
      <div class="modal-footer">
        <button class="btn-cancel" @click="handleClose">取消</button>
        <button class="btn-delete" @click="handleDelete">删除</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  userId: {
    type: Number,
    default: 0
  },
  username: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['close', 'success'])

const userInfo = ref({
  userId: 0,
  username: ''
})

// 同步props到本地状态
import { watch } from 'vue'
watch(() => props.visible, (newVal) => {
  if (newVal) {
    userInfo.value.userId = props.userId
    userInfo.value.username = props.username
  }
})

const handleClose = () => {
  emit('close')
}

const handleDelete = async () => {
  if (!userInfo.value.userId) {
    alert('用户ID无效')
    return
  }
  
  try {
    const response = await fetch(`/api/admin/users/${userInfo.value.userId}`, {
      method: 'DELETE'
    })
    
    if (response.ok) {
      alert('删除成功')
      emit('success', userInfo.value.userId)
      emit('close')
    } else {
      const result = await response.json()
      alert(result.error || '删除失败')
    }
  } catch (error) {
    console.error('删除用户失败:', error)
    alert('删除失败')
  }
}

// 阻止键盘事件关闭弹窗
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
  width: 400px;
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
  color: #e74c3c;
}

.modal-body {
  padding: 20px;
}

.modal-body p {
  margin: 0 0 10px 0;
  color: #333;
}

.modal-body .warning {
  color: #e74c3c;
  font-size: 14px;
  margin-top: 15px;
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

.btn-delete {
  padding: 8px 20px;
  background-color: #e74c3c;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.btn-cancel:hover {
  background-color: #f8f9fa;
}

.btn-delete:hover {
  background-color: #c0392b;
}
</style>