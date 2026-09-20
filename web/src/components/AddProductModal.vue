<template>
  <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑商品' : '新增商品'" width="520px" :close-on-click-modal="false" @closed="resetForm">
    <el-form :model="form" label-position="top">
      <el-form-item label="商品名称" required>
        <el-input v-model="form.name" placeholder="请输入商品名称" />
      </el-form-item>
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item label="价格" required>
            <el-input-number v-model="form.price" :min="0" :precision="2" :step="1" style="width:100%" placeholder="0.00" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="库存" required>
            <el-input-number v-model="form.stock" :min="0" :step="1" style="width:100%" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-form-item label="描述">
        <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入商品描述" />
      </el-form-item>
      <el-form-item label="商品图片">
        <div class="upload-box">
          <div v-if="!imagePreview" class="upload-trigger" @click="$refs.fileInput.click()">
            <el-icon :size="36"><Plus /></el-icon>
            <span>点击上传图片</span>
          </div>
          <div v-else class="preview-box">
            <img :src="imagePreview" />
            <el-button type="danger" size="small" @click="removeImage" class="remove-btn">删除</el-button>
          </div>
          <input ref="fileInput" type="file" accept="image/*" class="file-input" @change="handleFileChange" />
        </div>
      </el-form-item>
      <el-form-item label="商品状态">
        <el-switch v-model="form.status" active-value="active" inactive-value="inactive">
          <template #active>上架</template>
          <template #inactive>下架</template>
        </el-switch>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="loading" @click="handleSubmit">{{ isEdit ? '保存' : '添加' }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { addProduct, updateProduct } from '@/api/product'

const props = defineProps({ visible: { type: Boolean, default: false }, product: { type: Object, default: () => ({}) } })
const emit = defineEmits(['close', 'success'])

const dialogVisible = ref(false)
const isEdit = ref(false)
const loading = ref(false)
const imagePreview = ref('')
const uploadedFile = ref(null)
const fileInput = ref(null)

const form = reactive({ id: 0, name: '', price: 0, stock: 0, description: '', imageURL: '', status: 'active' })

function resetForm() {
  form.id = 0; form.name = ''; form.price = 0; form.stock = 0; form.description = ''; form.imageURL = ''; form.status = 'active'
  imagePreview.value = ''; uploadedFile.value = null
}

watch(() => props.visible, (val) => {
  dialogVisible.value = val
  if (val) {
    if (props.product && props.product.ID) {
      isEdit.value = true
      form.id = props.product.ID; form.name = props.product.Name || ''; form.price = props.product.Price || 0
      form.stock = props.product.Stock || 0; form.description = props.product.Description || ''
      form.status = props.product.Status || 'active'
      imagePreview.value = props.product.ImageURL || ''
    } else {
      isEdit.value = false; resetForm()
    }
  }
})
watch(dialogVisible, (val) => { if (!val) emit('close') })

function handleFileChange(e) {
  const file = e.target.files?.[0]
  if (!file) return
  if (!file.type.startsWith('image/')) { ElMessage.warning('请选择图片文件'); return }
  if (file.size > 5 * 1024 * 1024) { ElMessage.warning('图片大小不能超过5MB'); return }
  uploadedFile.value = file
  const reader = new FileReader()
  reader.onload = (ev) => { imagePreview.value = ev.target?.result }
  reader.readAsDataURL(file)
}

function removeImage() {
  imagePreview.value = ''; uploadedFile.value = null
  if (fileInput.value) fileInput.value.value = ''
}

async function handleSubmit() {
  if (!form.name) { ElMessage.warning('请输入商品名称'); return }
  if (form.price <= 0) { ElMessage.warning('请输入有效的价格'); return }

  loading.value = true
  try {
    let res
    if (uploadedFile.value) {
      const fd = new FormData()
      fd.append('Name', form.name); fd.append('Price', form.price); fd.append('Stock', form.stock); fd.append('Description', form.description); fd.append('Status', form.status)
      if (isEdit.value) fd.append('ID', form.id)
      fd.append('image', uploadedFile.value)
      res = isEdit.value ? await updateProduct(fd) : await addProduct(fd)
    } else {
      const fd = new FormData()
      fd.append('Name', form.name); fd.append('Price', form.price); fd.append('Stock', form.stock); fd.append('Description', form.description); fd.append('Status', form.status)
      if (isEdit.value) fd.append('ID', form.id)
      res = isEdit.value ? await updateProduct(fd) : await addProduct(fd)
    }
    if (res.code === 0) { ElMessage.success(isEdit.value ? '商品已更新' : '商品已添加'); emit('success'); dialogVisible.value = false }
  } finally { loading.value = false }
}
</script>

<style scoped>
.upload-box { width: 100%; }
.upload-trigger { border: 2px dashed #d9d9d9; border-radius: 6px; padding: 40px; text-align: center; cursor: pointer; color: #999; transition: all 0.2s; min-height: 150px; display: flex; flex-direction: column; align-items: center; justify-content: center; }
.upload-trigger:hover { border-color: var(--brand-primary); color: var(--brand-primary); }
.preview-box { position: relative; width: 100%; max-width: 300px; }
.preview-box img { width: 100%; border-radius: 6px; }
.remove-btn { position: absolute; bottom: 8px; left: 8px; }
.file-input { display: none; }
</style>
