<template>
  <el-dialog v-model="dialogVisible" title="编辑用户" width="420px" :close-on-click-modal="false">
    <el-form :model="form" label-position="top">
      <el-form-item label="用户名">
        <el-input :value="form.username" disabled />
      </el-form-item>
      <el-form-item label="昵称">
        <el-input v-model="form.nickname" placeholder="请输入昵称" />
      </el-form-item>
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item label="手机号">
            <el-input v-model="form.phone" placeholder="请输入手机号" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="邮箱">
            <el-input v-model="form.email" placeholder="请输入邮箱" />
          </el-form-item>
        </el-col>
      </el-row>
    </el-form>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="loading" @click="handleSubmit">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, reactive, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { updateUser } from '@/api/user'

const props = defineProps({ visible: { type: Boolean, default: false }, user: { type: Object, default: () => ({}) } })
const emit = defineEmits(['close', 'success'])

const dialogVisible = ref(false)
const loading = ref(false)
const form = reactive({ id: 0, username: '', nickname: '', phone: '', email: '' })

watch(() => props.visible, (val) => {
  dialogVisible.value = val
  if (val && props.user) {
    form.id = props.user.ID || 0
    form.username = props.user.username || ''
    form.nickname = props.user.nickname || ''
    form.phone = props.user.phone || ''
    form.email = props.user.email || ''
  }
})
watch(dialogVisible, (val) => { if (!val) emit('close') })

async function handleSubmit() {
  loading.value = true
  try {
    const res = await updateUser({ ID: form.id, username: form.username, nickname: form.nickname, phone: form.phone, email: form.email })
    if (res.code === 0) { ElMessage.success('更新成功'); emit('success'); dialogVisible.value = false }
  } finally { loading.value = false }
}
</script>
