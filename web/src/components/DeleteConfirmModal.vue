<template>
  <el-dialog v-model="dialogVisible" title="确认删除" width="380px" :close-on-click-modal="false">
    <p>确定删除用户 <strong>{{ localUsername }}</strong> 吗？</p>
    <p style="color:#e74c3c;font-size:13px;">此操作不可撤销！</p>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="danger" :loading="loading" @click="handleDelete">删除</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { deleteUser } from '@/api/user'

const props = defineProps({ visible: { type: Boolean, default: false }, userId: { type: Number, default: 0 }, username: { type: String, default: '' } })
const emit = defineEmits(['close', 'success'])

const dialogVisible = ref(false)
const loading = ref(false)
const localUserId = ref(0)
const localUsername = ref('')

watch(() => props.visible, (val) => {
  dialogVisible.value = val
  if (val) { localUserId.value = props.userId; localUsername.value = props.username }
})
watch(dialogVisible, (val) => { if (!val) emit('close') })

async function handleDelete() {
  loading.value = true
  try {
    const res = await deleteUser(localUserId.value)
    if (res.code === 0) { ElMessage.success('删除成功'); emit('success', localUserId.value); dialogVisible.value = false }
  } finally { loading.value = false }
}
</script>
