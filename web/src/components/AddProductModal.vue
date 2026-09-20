<template>
  <div v-if="visible" class="modal-overlay">
    <div class="modal-content">
      <div class="modal-header">
        <h3>{{ isEdit ? '编辑商品' : '新增商品' }}</h3>
      </div>
      <div class="modal-body">
        <el-form :model="form" label-width="80px">
          <el-form-item label="商品名称" prop="name">
            <el-input v-model="form.name" placeholder="请输入商品名称"></el-input>
          </el-form-item>
          <el-form-item label="商品价格" prop="price">
            <el-input type="number" v-model="form.price" placeholder="请输入商品价格" min="0" step="0.01"></el-input>
          </el-form-item>
          <el-form-item label="商品库存" prop="stock">
            <el-input type="number" v-model="form.stock" placeholder="请输入商品库存" min="0"></el-input>
          </el-form-item>
          <el-form-item label="商品描述" prop="description">
            <el-input type="textarea" v-model="form.description" placeholder="请输入商品描述" :rows="3"></el-input>
          </el-form-item>
          <el-form-item label="商品图片">
            <div v-if="!imagePreview" class="upload-area" @click="triggerFileInput">
              <div class="upload-icon">+</div>
              <div class="upload-text">点击上传图片</div>
            </div>
            <div v-else class="preview-area">
              <img :src="imagePreview" class="preview-image" />
              <button class="remove-btn" @click="removeImage">删除图片</button>
            </div>
            <input type="file" ref="fileInput" class="file-input" accept="image/*" @change="handleFileChange" />
          </el-form-item>
          <el-form-item label="商品状态">
            <el-switch v-model="form.status" :active-value="'active'" :inactive-value="'inactive'">
              <template #active>上架</template>
              <template #inactive>下架</template>
            </el-switch>
          </el-form-item>
        </el-form>
      </div>
      <div class="modal-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSubmit">{{ isEdit ? '保存' : '添加' }}</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, watch, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  product: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['close', 'success'])

const isEdit = ref(false)
const originalProduct = ref({})

const form = reactive({
  id: 0,
  name: '',
  price: 0,
  stock: 0,
  description: '',
  imageURL: '',
  status: 'active'
})

const imagePreview = ref('')
const fileInput = ref(null)
const uploadedFile = ref(null)

const resetForm = () => {
  form.id = 0
  form.name = ''
  form.price = 0
  form.stock = 0
  form.description = ''
  form.imageURL = ''
  form.status = 'active'
  imagePreview.value = ''
  uploadedFile.value = null
}

watch(() => props.visible, (newVal) => {
  if (newVal) {
    if (props.product && props.product.ID) {
      // 编辑模式
      isEdit.value = true
      originalProduct.value = { ...props.product }
      form.id = props.product.ID
      form.name = props.product.Name || ''
      form.price = props.product.Price || 0
      form.stock = props.product.Stock || 0
      form.description = props.product.Description || ''
      form.imageURL = props.product.ImageURL || ''
      form.status = props.product.Status || 'active'
      imagePreview.value = props.product.ImageURL || ''
    } else {
      // 新增模式
      isEdit.value = false
      resetForm()
    }
  }
})

const handleClose = () => {
  emit('close')
}

const handleSubmit = async () => {
  // 验证必填字段
  if (!form.name) {
    alert('请输入商品名称')
    return
  }
  if (form.price <= 0 || isNaN(form.price)) {
    alert('请输入有效的商品价格')
    return
  }
  if (form.stock < 0 || isNaN(form.stock)) {
    alert('库存不能为负数')
    return
  }

  try {
    const url = isEdit.value ? '/api/admin/products' : '/api/product'
    const method = isEdit.value ? 'PUT' : 'POST'
    let response
    
    // 如果有上传的文件，使用 FormData
    if (uploadedFile.value) {
      const formData = new FormData()
      formData.append('Name', form.name)
      formData.append('Price', parseFloat(form.price))
      formData.append('Stock', parseInt(form.stock))
      formData.append('Description', form.description)
      formData.append('Status', form.status)
      formData.append('image', uploadedFile.value)
      
      if (isEdit.value) {
        formData.append('ID', form.id)
      }
      
      response = await fetch(url, {
        method: method,
        body: formData
      })
    } else {
      // 没有文件上传，使用 JSON
      const postData = {
        Name: form.name,
        Price: parseFloat(form.price),
        Stock: parseInt(form.stock),
        Description: form.description,
        ImageURL: form.imageURL,
        Status: form.status
      }
      
      response = await fetch(url, {
        method: method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(postData)
      })
    }

    if (response.ok) {
      alert(isEdit.value ? '商品更新成功' : '商品添加成功')
      emit('success')
      emit('close')
    } else {
      const result = await response.json().catch(() => ({ error: 'Unknown error' }))
      alert(result.error || (isEdit.value ? '更新商品失败' : '添加商品失败'))
    }
  } catch (error) {
    console.error('操作失败:', error)
    alert(isEdit.value ? '更新商品失败' : '添加商品失败')
  }
}

const triggerFileInput = () => {
  fileInput.value?.click()
}

const handleFileChange = (e) => {
  const file = e.target.files?.[0]
  if (file) {
    // 验证文件类型
    if (!file.type.startsWith('image/')) {
      alert('请选择图片文件')
      return
    }
    
    // 验证文件大小（限制为 5MB）
    if (file.size > 5 * 1024 * 1024) {
      alert('图片大小不能超过 5MB')
      return
    }
    
    uploadedFile.value = file
    
    // 预览图片
    const reader = new FileReader()
    reader.onload = (e) => {
      imagePreview.value = e.target?.result
    }
    reader.readAsDataURL(file)
  }
}

const removeImage = () => {
  imagePreview.value = ''
  uploadedFile.value = null
  fileInput.value.value = ''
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
.upload-area {
  width: 100%;
  max-width: 300px;
  min-height: 150px;
  border: 2px dashed #d9d9d9;
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s ease;
  aspect-ratio: 4/3;
}

.upload-area:hover {
  border-color: #409eff;
  background-color: #f5f7fa;
}

.upload-icon {
  font-size: 36px;
  color: #909399;
  margin-bottom: 8px;
}

.upload-text {
  font-size: 14px;
  color: #909399;
}

.preview-area {
  position: relative;
  width: 100%;
  max-width: 300px;
  min-height: 150px;
  border-radius: 6px;
  overflow: hidden;
  aspect-ratio: 4/3;
}

.preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.remove-btn {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  border: none;
  padding: 8px;
  cursor: pointer;
  font-size: 14px;
  text-align: center;
}

.file-input {
  display: none;
}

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
  width: 500px;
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

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 15px 20px;
  border-top: 1px solid #eee;
}
</style>