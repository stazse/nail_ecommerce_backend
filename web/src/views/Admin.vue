<template>
  <div class="admin-layout">
    <aside class="sidebar">
      <h2 class="logo">优优我思</h2>
      <nav>
        <ul>
          <li :class="{ active: currentPage === 'dashboard' }">
            <a href="#" @click.prevent="currentPage = 'dashboard'">首页</a>
          </li>
          <li :class="{ active: currentPage === 'users' }">
            <a href="#" @click.prevent="currentPage = 'users'; loadUsers()">用户管理</a>
          </li>
          <li :class="{ active: currentPage === 'products' }">
            <a href="#" @click.prevent="currentPage = 'products'; loadProducts()">商品管理</a>
          </li>
          <li>
            <a href="#" @click.prevent="logout">退出登录</a>
          </li>
        </ul>
      </nav>
    </aside>

    <main class="content">
      <header class="header"><h1>{{ pageTitle }}</h1></header>

      <div v-if="currentPage === 'dashboard'" class="dashboard">
        <div class="stats-grid">
          <div class="stat-card"><div class="stat-icon">📦</div><div class="stat-info"><div class="stat-value">{{ stats.productCount }}</div><div class="stat-label">上架商品数量</div></div></div>
          <div class="stat-card"><div class="stat-icon">👥</div><div class="stat-info"><div class="stat-value">{{ stats.userCount }}</div><div class="stat-label">用户总数</div></div></div>
          <div class="stat-card"><div class="stat-icon">📊</div><div class="stat-info"><div class="stat-value">{{ stats.orderCount }}</div><div class="stat-label">订单总数</div></div></div>
          <div class="stat-card"><div class="stat-icon">💰</div><div class="stat-info"><div class="stat-value">{{ stats.todayOrderCount }}</div><div class="stat-label">今日订单</div></div></div>
        </div>
      </div>

      <!-- 用户管理 -->
      <div v-if="currentPage === 'users'" class="section">
        <div class="toolbar">
          <el-input v-model="searchForm.username" placeholder="用户名" clearable style="width:140px" />
          <el-input v-model="searchForm.nickname" placeholder="昵称" clearable style="width:140px" />
          <el-input v-model="searchForm.phone" placeholder="手机号" clearable style="width:140px" />
          <el-input v-model="searchForm.email" placeholder="邮箱" clearable style="width:140px" />
          <el-button type="primary" @click="searchUsers">查询</el-button>
          <el-button @click="resetSearch">重置</el-button>
          <el-button type="primary" @click="showAddModal = true" style="margin-left:auto">+ 新增用户</el-button>
        </div>

        <AddUserModal :visible="showAddModal" @close="showAddModal = false" @success="loadUsers" />
        <DeleteConfirmModal :visible="showDeleteModal" :user-id="deleteUserId" :username="deleteUsername" @close="showDeleteModal = false" @success="(id) => { users = users.filter(u => u.ID !== id) }" />
        <EditUserModal :visible="showEditModal" :user="editUserInfo" @close="showEditModal = false" @success="loadUsers" />

        <div class="card-list">
          <div v-for="user in users" :key="user.ID" class="user-card">
            <div class="user-avatar"><img :src="user.avatar || 'https://via.placeholder.com/50'" /></div>
            <div class="user-info">
              <div class="user-name-row">
                <span class="username">@{{ user.username }}</span>
                <el-tag :type="user.role === 'admin' ? 'warning' : 'info'" size="small">{{ user.role === 'admin' ? '管理员' : '普通用户' }}</el-tag>
              </div>
              <div class="user-details">
                <span>昵称: {{ user.nickname || '-' }}</span>
                <span>手机号: {{ user.phone || '-' }}</span>
                <span>邮箱: {{ user.email || '-' }}</span>
              </div>
            </div>
            <div class="user-status">
              <div><span>状态:</span><el-switch v-model="user.enabled" @change="(val) => switchEnable(user, val)" /></div>
              <div><span>角色:</span><el-select v-model="user.role" @change="(val) => updateUserRole(user, val)" size="small" style="width:100px"><el-option label="普通用户" value="user" /><el-option label="管理员" value="admin" /></el-select></div>
            </div>
            <div class="user-actions">
              <el-button size="small" @click="showEditModalInfo(user)">编辑</el-button>
              <el-button size="small" type="warning" @click="resetPassword(user)">重置密码</el-button>
              <el-button size="small" type="danger" @click="showDeleteConfirm(user.ID, user.username)">删除</el-button>
            </div>
          </div>
        </div>
        <el-pagination v-model:current-page="userPage" :page-size="userPageSize" :total="userTotal" layout="total, prev, pager, next" @current-change="loadUsers" style="margin-top:20px;justify-content:flex-end" />
      </div>

      <!-- 商品管理 -->
      <div v-if="currentPage === 'products'" class="section">
        <div class="toolbar">
          <el-checkbox @change="handleSelectAll">全选</el-checkbox>
          <el-button type="primary" @click="showAddProductModal = true; editProductInfo = {}">+ 新增商品</el-button>
          <el-select v-model="productStatusFilter" @change="loadProducts" placeholder="筛选状态" style="width:120px"><el-option label="全部" value="all" /><el-option label="上架" value="active" /><el-option label="下架" value="inactive" /></el-select>
          <span style="color:#999;margin-left:auto">已选择 {{ selectedProducts.length }} 件商品</span>
        </div>

        <AddProductModal :visible="showAddProductModal" :product="editProductInfo" @close="showAddProductModal = false; editProductInfo = {}" @success="loadProducts" />

        <div class="card-list">
          <div v-for="product in products" :key="product.ID" class="product-card" :class="{ selected: selectedProducts.includes(product.ID) }">
            <el-checkbox v-model="product.selected" @change="toggleSelect(product.ID)" />
            <div class="product-image"><img :src="product.ImageURL || 'https://via.placeholder.com/80'" /></div>
            <div class="product-info"><div class="product-name">{{ product.Name }}</div><div class="product-desc">{{ product.Description }}</div></div>
            <div class="product-price">¥{{ (product.Price || 0).toFixed(2) }}</div>
            <div class="product-stock">{{ product.Stock }}件</div>
            <div class="product-status"><el-tag :type="product.Stock <= 10 ? 'danger' : 'success'">{{ product.Stock <= 10 ? '预警' : '正常' }}</el-tag></div>
            <div class="product-actions">
              <el-button size="small" @click="editProduct(product)">编辑</el-button>
              <el-button size="small" type="warning" @click="toggleProductStatus(product.ID)">{{ product.Status === 'active' ? '下架' : '上架' }}</el-button>
              <el-button size="small" type="danger" @click="deleteProduct(product.ID)">删除</el-button>
            </div>
          </div>
        </div>
        <el-pagination v-model:current-page="productPage" :page-size="productPageSize" :total="productTotal" layout="total, prev, pager, next" @current-change="loadProducts" style="margin-top:20px;justify-content:flex-end" />
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '@/store/models/user'
import { getAllUsers, updateUser, deleteUser, resetPassword as resetPasswordApi, setUserEnable, setUserRole } from '@/api/user'
import { getProducts, deleteProduct as deleteProductApi, toggleProductStatus as toggleProductStatusApi } from '@/api/product'
import { getDashboardStats } from '@/api/user'
import AddUserModal from '@/components/AddUserModal.vue'
import DeleteConfirmModal from '@/components/DeleteConfirmModal.vue'
import EditUserModal from '@/components/EditUserModal.vue'
import AddProductModal from '@/components/AddProductModal.vue'

const router = useRouter()
const userStore = useUserStore()
const currentPage = ref('dashboard')
const stats = ref({ productCount: 0, userCount: 0, orderCount: 0, todayOrderCount: 0 })
const users = ref([])
const products = ref([])

const userPage = ref(1)
const userPageSize = ref(10)
const userTotal = ref(0)
const productPage = ref(1)
const productPageSize = ref(10)
const productTotal = ref(0)
const productStatusFilter = ref('all')
const selectedProducts = ref([])

const showAddModal = ref(false)
const showDeleteModal = ref(false)
const deleteUserId = ref(0)
const deleteUsername = ref('')
const showEditModal = ref(false)
const editUserInfo = ref({})
const showAddProductModal = ref(false)
const editProductInfo = ref({})

const searchForm = ref({ username: '', nickname: '', phone: '', email: '' })

onMounted(async () => {
  const res = await getDashboardStats()
  if (res.code === 0) stats.value = res.data
})

const pageTitle = computed(() => {
  return { dashboard: '首页', users: '用户管理', products: '商品管理' }[currentPage.value] || ''
})

async function loadUsers() {
  const res = await getAllUsers({ page: userPage.value, size: userPageSize.value, ...searchForm.value })
  if (res.code === 0) {
    users.value = res.data?.list || []
    userTotal.value = res.data?.total || 0
  }
}

async function loadProducts() {
  const res = await getProducts({ page: productPage.value, size: productPageSize.value, status: productStatusFilter.value })
  if (res.code === 0) {
    products.value = (res.data?.list || []).map(p => ({ ...p, selected: false }))
    productTotal.value = res.data?.total || 0
  }
}

function searchUsers() { userPage.value = 1; loadUsers() }
function resetSearch() { searchForm.value = { username: '', nickname: '', phone: '', email: '' }; searchUsers() }

async function switchEnable(user, val) {
  const res = await setUserEnable({ ID: user.ID, enable: val ? 1 : 2 })
  if (res.code !== 0) { user.enabled = !val; ElMessage.error(res.msg || '操作失败') }
  else ElMessage.success('设置成功')
}

async function updateUserRole(user, newRole) {
  try {
    await ElMessageBox.confirm(`确定要将用户 "${user.username}" 的角色设置为 "${newRole === 'admin' ? '管理员' : '普通用户'}" 吗？`, '确认', { type: 'warning' })
    const res = await setUserRole({ ID: user.ID, role: newRole })
    if (res.code === 0) ElMessage.success('角色已更新')
    else { user.role = user.role === 'admin' ? 'user' : 'admin'; ElMessage.error(res.msg || '更新失败') }
  } catch { user.role = user.role === 'admin' ? 'user' : 'admin' }
}

async function resetPassword(user) {
  try {
    await ElMessageBox.confirm(`确定重置 ${user.username} 的密码为 123456 吗？`, '确认重置密码', { type: 'warning' })
    const res = await resetPasswordApi(user.ID)
    if (res.code === 0) ElMessage.success('密码已重置为 123456')
    else ElMessage.error(res.msg || '重置失败')
  } catch {}
}

function showDeleteConfirm(id, username) { deleteUserId.value = id; deleteUsername.value = username; showDeleteModal.value = true }
function showEditModalInfo(user) { editUserInfo.value = { ...user }; showEditModal.value = true }

async function toggleProductStatus(productId) {
  const product = products.value.find(p => p.ID === productId)
  if (!product) return
  try {
    await ElMessageBox.confirm(`确定要${product.Status === 'active' ? '下架' : '上架'}该商品吗？`, '确认', { type: 'warning' })
    const res = await toggleProductStatusApi(productId)
    if (res.code === 0) { product.Status = product.Status === 'active' ? 'inactive' : 'active'; ElMessage.success('状态已更新') }
  } catch {}
}

async function deleteProduct(productId) {
  try {
    await ElMessageBox.confirm('确定要删除该商品吗？', '确认删除', { type: 'warning' })
    const res = await deleteProductApi(productId)
    if (res.code === 0) { products.value = products.value.filter(p => p.ID !== productId); productTotal.value--; ElMessage.success('已删除') }
  } catch {}
}

function editProduct(product) { editProductInfo.value = { ...product }; showAddProductModal.value = true }
function handleSelectAll(val) {
  products.value.forEach(p => p.selected = val)
  selectedProducts.value = val ? products.value.map(p => p.ID) : []
}
function toggleSelect(id) {
  const idx = selectedProducts.value.indexOf(id)
  if (idx > -1) selectedProducts.value.splice(idx, 1)
  else selectedProducts.value.push(id)
}

function logout() { userStore.logout(); router.push('/') }
</script>

<style scoped>
.admin-layout { display: flex; min-height: 100vh; }
.sidebar { width: 200px; background: #2c3e50; color: #fff; padding: 20px; position: fixed; height: 100vh; z-index: 10; }
.sidebar .logo { font-size: 1.4em; margin-bottom: 30px; color: #ff69b4; }
.sidebar nav ul { list-style: none; padding: 0; }
.sidebar nav ul li { margin-bottom: 6px; }
.sidebar nav ul li a { color: #fff; text-decoration: none; display: block; padding: 10px; border-radius: 4px; font-size: 14px; }
.sidebar nav ul li a:hover, .sidebar nav ul li.active a { background: #34495e; }
.content { margin-left: 200px; flex: 1; padding: 20px; background: #f5f7fa; }
.header { margin-bottom: 20px; }
.header h1 { font-size: 20px; color: #333; }
.dashboard { padding: 10px 0; }
.stats-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; }
.stat-card { background: #fff; padding: 20px; border-radius: 8px; display: flex; align-items: center; gap: 16px; box-shadow: 0 1px 3px rgba(0,0,0,0.05); }
.stat-icon { font-size: 2em; }
.stat-value { font-size: 1.5em; font-weight: bold; color: #3498db; }
.stat-label { color: #666; font-size: 13px; }

.section { padding: 10px 0; }
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; padding: 12px; background: #fff; border-radius: 8px; }

.card-list { display: flex; flex-direction: column; gap: 12px; }
.user-card, .product-card { display: flex; align-items: center; padding: 16px 20px; background: #fff; border-radius: 8px; box-shadow: 0 1px 3px rgba(0,0,0,0.05); gap: 16px; flex-wrap: wrap; }
.product-card.selected { border: 1px solid #409eff; background: #f0f5ff; }
.user-avatar { width: 50px; height: 50px; border-radius: 50%; overflow: hidden; flex-shrink: 0; }
.user-avatar img { width: 100%; height: 100%; object-fit: cover; }
.user-info { flex: 1; min-width: 250px; }
.user-name-row { display: flex; align-items: center; gap: 10px; margin-bottom: 6px; }
.username { font-weight: 600; }
.user-details { display: flex; flex-wrap: wrap; gap: 12px; font-size: 13px; color: #666; }
.user-status { display: flex; flex-direction: column; gap: 8px; padding: 10px; background: #f5f7fa; border-radius: 6px; font-size: 13px; }
.user-actions { display: flex; gap: 6px; }

.product-image { width: 80px; height: 80px; border-radius: 6px; overflow: hidden; flex-shrink: 0; }
.product-image img { width: 100%; height: 100%; object-fit: cover; }
.product-info { flex: 1; min-width: 150px; }
.product-name { font-weight: 600; margin-bottom: 4px; }
.product-desc { font-size: 12px; color: #999; overflow: hidden; text-overflow: ellipsis; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
.product-price { width: 100px; text-align: center; font-weight: 600; color: #e74c3c; }
.product-stock { width: 80px; text-align: center; color: #666; }
.product-status { width: 80px; text-align: center; }
.product-actions { display: flex; gap: 6px; }
</style>
