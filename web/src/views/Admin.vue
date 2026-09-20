<template>
  <div class="admin-layout">
    <!-- 左侧导航栏 -->
    <aside class="sidebar">
      <h2 class="logo">优优我思</h2>
      <nav>
        <ul>
          <li :class="{ active: currentPage === 'dashboard' }">
            <a href="#/admin" @click.prevent="currentPage = 'dashboard'">首页</a>
          </li>
          <li :class="{ active: currentPage === 'users' }">
            <a href="#/admin/users" @click.prevent="currentPage = 'users'">用户管理</a>
          </li>
          <li :class="{ active: currentPage === 'products' }">
            <a href="#/admin/products" @click.prevent="currentPage = 'products'">商品管理</a>
          </li>
          <li>
            <a href="#" @click.prevent="logout">退出登录</a>
          </li>
        </ul>
      </nav>
    </aside>

    <!-- 右侧内容区 -->
    <main class="content">
      <header class="header">
        <h1>{{ pageTitle }}</h1>
      </header>
      
      <!-- 首页仪表盘 -->
      <div v-if="currentPage === 'dashboard'" class="dashboard">
        <div class="stats-grid">
          <div class="stat-card">
            <div class="stat-icon">📦</div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.productCount }}</div>
              <div class="stat-label">上架商品数量</div>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">👥</div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.userCount }}</div>
              <div class="stat-label">用户总数</div>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">📊</div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.orderCount }}</div>
              <div class="stat-label">订单总数</div>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">💰</div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.todayOrderCount }}</div>
              <div class="stat-label">今日订单</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 用户管理 -->
      <div v-if="currentPage === 'users'" class="users-management">
        <!-- 搜索栏 -->
        <div class="search-bar">
          <el-form :inline="true" :model="searchForm" class="search-form" style="display: flex; align-items: center; gap: 15px; flex-wrap: wrap;">
            <el-form-item label="用户名" style="margin-bottom: 0;">
              <el-input 
                v-model="searchForm.username" 
                placeholder="请输入用户名" 
                clearable
                @keyup.enter="searchUsers"
                style="width: 160px;"
              />
            </el-form-item>
            <el-form-item label="昵称" style="margin-bottom: 0;">
              <el-input 
                v-model="searchForm.nickname" 
                placeholder="请输入昵称" 
                clearable
                @keyup.enter="searchUsers"
                style="width: 160px;"
              />
            </el-form-item>
            <el-form-item label="手机号" style="margin-bottom: 0;">
              <el-input 
                v-model="searchForm.phone" 
                placeholder="请输入手机号" 
                clearable
                @keyup.enter="searchUsers"
                style="width: 160px;"
              />
            </el-form-item>
            <el-form-item label="邮箱" style="margin-bottom: 0;">
              <el-input 
                v-model="searchForm.email" 
                placeholder="请输入邮箱" 
                clearable
                @keyup.enter="searchUsers"
                style="width: 160px;"
              />
            </el-form-item>
            <el-form-item style="margin-bottom: 0;">
              <el-button type="primary" @click="searchUsers">查询</el-button>
            </el-form-item>
            <el-form-item style="margin-bottom: 0;">
              <el-button @click="resetSearch">重置</el-button>
            </el-form-item>
          </el-form>
        </div>

        <!-- 新增按钮 -->
        <div class="action-bar">
          <button class="btn-add" @click="showAddModal = true">+ 新增用户</button>
        </div>

        <!-- 新增用户模态框 -->
        <AddUserModal 
          :visible="showAddModal" 
          @close="showAddModal = false"
          @success="handleAddUserSuccess"
        />

        <!-- 删除确认模态框 -->
        <DeleteConfirmModal
          :visible="showDeleteModal"
          :user-id="deleteUserId"
          :username="deleteUsername"
          @close="showDeleteModal = false"
          @success="handleDeleteSuccess"
        />

        <!-- 编辑用户模态框 -->
        <EditUserModal
          :visible="showEditModal"
          :user="editUserInfo"
          @close="showEditModal = false"
          @success="handleEditSuccess"
        />

        <!-- 用户列表卡片 -->
        <div class="user-list">
          <div 
            v-for="user in users" 
            :key="user.ID" 
            class="user-card"
          >
            <div class="user-avatar">
              <img :src="user.avatar || 'https://via.placeholder.com/50'" :alt="user.username" />
            </div>
            <div class="user-info">
              <div class="user-name-row">
                <span class="username">@{{ user.username }}</span>
                <el-tag :type="user.role === 'admin' ? 'warning' : 'info'" size="small">
                  {{ user.role === 'admin' ? '管理员' : '普通用户' }}
                </el-tag>
              </div>
              <div class="user-details">
                <span class="detail-item">昵称: {{ user.nickname || '-' }}</span>
                <span class="detail-item">手机号: {{ user.phone || '-' }}</span>
                <span class="detail-item">邮箱: {{ user.email || '-' }}</span>
              </div>
              <div class="user-login-info">
                <span class="detail-item">登录IP: {{ formatIP(user.last_login_ip) || '-' }}</span>
                <span class="detail-item">登录时间: {{ formatDateTime(user.last_login_at) || '-' }}</span>
              </div>
            </div>
            <div class="user-status">
              <div class="status-row">
                <span>状态:</span>
                <el-switch 
                  v-model="user.enabled" 
                  :active-value="true" 
                  :inactive-value="false" 
                  @change="(val) => switchEnable(user, val)" 
                />
              </div>
              <div class="role-row">
                <span>角色:</span>
                <el-select v-model="user.role" @change="updateUserRole(user)" style="width: 100px;">
                  <el-option label="普通用户" value="user"></el-option>
                  <el-option label="管理员" value="admin"></el-option>
                </el-select>
              </div>
            </div>
            <div class="user-actions">
              <el-button size="small" type="primary" @click="showEditModalInfo(user)">编辑</el-button>
              <el-button size="small" type="warning" @click="resetPassword(user)">重置密码</el-button>
              <el-button size="small" type="danger" @click="showDeleteConfirm(user.ID, user.username)">删除</el-button>
            </div>
          </div>
        </div>

        <!-- 分页 -->
        <el-pagination
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
          :current-page="currentPageNum"
          :page-sizes="[10, 20, 50]"
          :page-size="pageSize"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          style="float: right; margin-top: 20px;"
        />
      </div>

      <!-- 商品管理 -->
      <div v-if="currentPage === 'products'" class="products-management">
        <!-- 顶部工具栏 -->
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
          <div style="display: flex; align-items: center; gap: 15px;">
            <el-checkbox @change="handleSelectAll">全选</el-checkbox>
            <el-button type="primary" @click="showAddProductModal = true">+ 新增商品</el-button>
            <el-select v-model="statusFilter" @change="handleStatusChange" placeholder="筛选状态" style="width: 120px;">
              <el-option label="全部" value="all"></el-option>
              <el-option label="上架" value="active"></el-option>
              <el-option label="下架" value="inactive"></el-option>
            </el-select>
          </div>
          <div style="color: #666; font-size: 14px;">已选择 {{ selectedProducts.length }} 件商品</div>
        </div>

        <!-- 新增/编辑商品模态框 -->
        <AddProductModal 
          :visible="showAddProductModal" 
          :product="editProductInfo"
          @close="handleCloseProductModal"
          @success="handleProductSuccess"
        />

        <!-- 商品列表卡片 -->
        <div class="product-list">
          <div 
            v-for="product in products" 
            :key="product.ID" 
            class="product-card"
            :class="{ selected: selectedProducts.includes(product.ID) }"
          >
            <div class="product-checkbox">
              <el-checkbox 
                v-model="product.selected" 
                @change="toggleProductSelect(product.ID)"
              ></el-checkbox>
            </div>
            <div class="product-image">
              <img 
                :src="product.ImageURL || 'https://via.placeholder.com/120'" 
                :alt="product.Name"
              />
            </div>
            <div class="product-info">
              <div class="product-name">{{ product.Name }}</div>
              <div class="product-desc">{{ product.Description }}</div>
            </div>
            <div class="product-price">¥{{ product.Price.toFixed(2) }}</div>
            <div class="product-stock">{{ product.Stock }}件</div>
            <div class="product-status">
              <el-tag :type="getStockStatus(product.Stock).type">
                {{ getStockStatus(product.Stock).text }}
              </el-tag>
            </div>
            <div class="product-actions">
              <el-button size="small" type="primary" @click="editProduct(product)">编辑</el-button>
              <el-button size="small" type="warning" @click="toggleProductStatus(product.ID)">
                {{ product.Status === 'active' ? '下架' : '上架' }}
              </el-button>
              <el-button size="small" type="danger" @click="deleteProduct(product.ID)">删除</el-button>
            </div>
          </div>
        </div>

        <!-- 分页 -->
        <el-pagination
          @size-change="handleProductSizeChange"
          @current-change="handleProductCurrentChange"
          :current-page="productPageNum"
          :page-sizes="[10, 20, 50]"
          :page-size="productPageSize"
          layout="total, sizes, prev, pager, next, jumper"
          :total="productTotal"
          style="float: right; margin-top: 20px;"
        />
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import AddUserModal from '@/components/AddUserModal.vue'
import DeleteConfirmModal from '@/components/DeleteConfirmModal.vue'
import EditUserModal from '@/components/EditUserModal.vue'
import AddProductModal from '@/components/AddProductModal.vue'

const currentPage = ref('dashboard')
const stats = ref({
  productCount: 0,
  userCount: 0,
  orderCount: 0,
  todayOrderCount: 0
})
const users = ref([])
const products = ref([])

// 商品管理分页
const productPageNum = ref(1)
const productPageSize = ref(10)
const productTotal = ref(0)

// 商品选择
const selectedProducts = ref([])

// 商品状态筛选
const statusFilter = ref('all')

// 新增用户模态框
const showAddModal = ref(false)

// 删除确认模态框
const showDeleteModal = ref(false)
const deleteUserId = ref(0)
const deleteUsername = ref('')

// 编辑用户模态框
const showEditModal = ref(false)
const editUserInfo = ref({})

// 商品管理模态框
const showAddProductModal = ref(false)
const editProductInfo = ref({})

// 搜索表单
const searchForm = ref({
  username: '',
  nickname: '',
  phone: '',
  email: ''
})

// 分页
const currentPageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

const pageTitle = ref('首页')

onMounted(() => {
  // 检查登录状态
  if (!localStorage.getItem('token')) {
    window.location.href = '/admin/login'
  }
  loadDashboardStats()
  loadUsers()
  loadProducts()
})

const loadDashboardStats = async () => {
  try {
    const response = await fetch('/api/admin/dashboard')
    stats.value = await response.json()
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

const loadUsers = async () => {
  try {
    const params = new URLSearchParams()
    params.append('page', currentPageNum.value.toString())
    params.append('size', pageSize.value.toString())
    if (searchForm.value.username) params.append('username', searchForm.value.username)
    if (searchForm.value.nickname) params.append('nickname', searchForm.value.nickname)
    if (searchForm.value.phone) params.append('phone', searchForm.value.phone)
    if (searchForm.value.email) params.append('email', searchForm.value.email)
    
    const response = await fetch(`/api/admin/users?${params}`)
    const result = await response.json()
    users.value = result.data || result
    total.value = result.total || users.value.length
  } catch (error) {
    console.error('加载用户列表失败:', error)
  }
}

const searchUsers = () => {
  currentPageNum.value = 1
  loadUsers()
}

const resetSearch = () => {
  searchForm.value = {
    username: '',
    nickname: '',
    phone: '',
    email: ''
  }
  currentPageNum.value = 1
  loadUsers()
}

const prevPage = () => {
  if (currentPageNum.value > 1) {
    currentPageNum.value--
    loadUsers()
  }
}

const goPage = ref(1)

const nextPage = () => {
  if (currentPageNum.value < totalPages.value) {
    currentPageNum.value++
    loadUsers()
  }
}

const goToPage = () => {
  if (goPage.value >= 1 && goPage.value <= totalPages.value) {
    currentPageNum.value = goPage.value
    loadUsers()
  }
}

// 用户管理分页方法
const handleSizeChange = (val) => {
  pageSize.value = val
  currentPageNum.value = 1
  loadUsers()
}

const handleCurrentChange = (val) => {
  currentPageNum.value = val
  loadUsers()
}

// 商品管理分页方法
const handleProductSizeChange = (val) => {
  productPageSize.value = val
  productPageNum.value = 1
  loadProducts()
}

const handleProductCurrentChange = (val) => {
  productPageNum.value = val
  loadProducts()
}

// 状态筛选方法
const handleStatusChange = () => {
  productPageNum.value = 1
  loadProducts()
}

// 商品选择方法
const handleSelectAll = (val) => {
  if (val) {
    selectedProducts.value = products.value.map(p => p.ID)
    products.value.forEach(p => p.selected = true)
  } else {
    selectedProducts.value = []
    products.value.forEach(p => p.selected = false)
  }
}

const toggleProductSelect = (id) => {
  const index = selectedProducts.value.indexOf(id)
  if (index > -1) {
    selectedProducts.value.splice(index, 1)
  } else {
    selectedProducts.value.push(id)
  }
}

const getStockStatus = (stock) => {
  if (stock <= 10) {
    return { type: 'danger', text: '预警' }
  } else {
    return { type: 'success', text: '正常' }
  }
}

const switchEnable = async (user, newVal) => {
  const enableValue = newVal ? 1 : 2
  
  const res = await updateUserEnable({
    ID: user.ID,
    enable: enableValue
  })
  if (res.code !== 0) {
    alert(res.msg || '操作失败')
    // 恢复原值
    user.enabled = !newVal
  }
}

const updateUserEnable = async (data) => {
  try {
    const response = await fetch('/api/admin/users/enable', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    return await response.json()
  } catch (error) {
    console.error('更新用户状态失败:', error)
    return { code: -1, msg: '网络错误' }
  }
}

const resetPassword = async (user) => {
  if (!confirm(`确定重置 ${user.username} 的密码吗？\n\n密码将被重置为：123456`)) {
    return
  }
  
  try {
    const response = await fetch(`/api/admin/users/${user.ID}/reset-password`, {
      method: 'POST'
    })
    
    if (response.ok) {
      alert(`密码已重置成功！\n\n${user.username} 的新密码为：123456`)
    } else {
      const result = await response.json()
      alert(result.error || '重置密码失败')
    }
  } catch (error) {
    console.error('重置密码失败:', error)
    alert('重置密码失败')
  }
}

const loadProducts = async () => {
  try {
    const response = await fetch(`/api/product?page=${productPageNum.value}&size=${productPageSize.value}&status=${statusFilter.value}`)
    const result = await response.json()
    products.value = result.data || []
    productTotal.value = result.total || 0
  } catch (error) {
    console.error('加载商品失败:', error)
  }
}

// 确保handleStatusChange方法存在
if (typeof handleStatusChange !== 'function') {
  const handleStatusChange = () => {
    productPageNum.value = 1
    loadProducts()
  }
}

const updateUserRole = async (user) => {
  const roleText = user.role === 'admin' ? '管理员' : '普通用户'
  
  if (!confirm(`确定要将用户 "${user.username}" 的角色设置为 "${roleText}" 吗？`)) {
    // 重置选择
    user.role = user.role === 'admin' ? 'user' : 'admin'
    return
  }
  
  try {
    const response = await fetch('/api/admin/users/role', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ID: user.ID,
        role: user.role
      })
    })
    
    if (response.ok) {
      alert('用户角色已更新')
    } else {
      const result = await response.json()
      alert(result.error || '更新用户角色失败')
      // 重置选择
      user.role = user.role === 'admin' ? 'user' : 'admin'
    }
  } catch (error) {
    console.error('更新用户角色失败:', error)
    alert('更新用户角色失败')
    // 重置选择
    user.role = user.role === 'admin' ? 'user' : 'admin'
  }
}

const showDeleteConfirm = (userId, username) => {
  deleteUserId.value = userId
  deleteUsername.value = username
  showDeleteModal.value = true
}

const handleDeleteSuccess = (userId) => {
  users.value = users.value.filter(u => u.ID !== userId)
}

const showEditModalInfo = (user) => {
  editUserInfo.value = { ...user }
  showEditModal.value = true
}

const handleEditSuccess = (updatedUser) => {
  const index = users.value.findIndex(u => u.ID === updatedUser.id)
  if (index !== -1) {
    users.value[index] = { ...users.value[index], ...updatedUser }
  }
}

const handleAddUserSuccess = () => {
  loadUsers()
}

const editUser = (user) => {
  alert(`编辑用户: ${user.Username}`)
}

const toggleProductStatus = async (productId) => {
  // 找到对应的商品
  const product = products.value.find(p => p.ID === productId)
  if (!product) return
  
  const newStatus = product.Status === 'active' ? 'inactive' : 'active'
  const statusText = newStatus === 'active' ? '上架' : '下架'
  
  // 显示确认对话框
  if (!confirm(`确定要将该商品${statusText}吗？`)) {
    return
  }
  
  try {
    const response = await fetch(`/api/admin/products/${productId}/status`, { method: 'POST' })
    
    if (response.ok) {
      // 直接更新前端状态，不需要重新加载整个列表
      product.Status = newStatus
      alert(`商品已${statusText}`)
    } else {
      const result = await response.json().catch(() => ({ error: 'Unknown error' }))
      alert(result.error || `${statusText}失败`)
    }
  } catch (error) {
    console.error('切换商品状态失败:', error)
    alert(`${statusText}失败`)
  }
}

const deleteProduct = async (productId) => {
  if (!confirm('确定删除该商品吗？')) {
    return
  }
  
  try {
    const response = await fetch(`/api/admin/products/${productId}`, { method: 'DELETE' })
    
    if (response.ok) {
      // 从前端列表中移除
      products.value = products.value.filter(p => p.ID !== productId)
      productTotal.value--
      alert('商品已删除')
    } else {
      const result = await response.json().catch(() => ({ error: 'Unknown error' }))
      alert(result.error || '删除失败')
    }
  } catch (error) {
    console.error('删除商品失败:', error)
    alert('删除失败')
  }
}

const editProduct = (product) => {
  editProductInfo.value = { ...product }
  showAddProductModal.value = true
}

const handleCloseProductModal = () => {
  showAddProductModal.value = false
  editProductInfo.value = {}
}

const handleProductSuccess = () => {
  loadProducts()
}

const formatDateTime = (dateStr) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  return `${year}-${month}-${day} ${hours}:${minutes}`
}

const formatIP = (ip) => {
  if (!ip) return ''
  // 将 ::1 转换为完整的 IPv6 本地回环地址
  if (ip === '::1') {
    return '::1'
  }
  // 处理 IPv6 地址格式
  return ip
}

const logout = () => {
  localStorage.removeItem('token')
  localStorage.removeItem('role')
  window.location.href = '/'
}
</script>

<style scoped>
.admin-layout {
  display: flex;
  min-height: 100vh;
}

.sidebar {
  width: 200px;
  background-color: #2c3e50;
  color: white;
  padding: 20px;
  position: fixed;
  height: 100vh;
}

.sidebar .logo {
  font-size: 1.5em;
  margin-bottom: 30px;
  color: #ff69b4;
}

.sidebar nav ul {
  list-style: none;
  padding: 0;
}

.sidebar nav ul li {
  margin-bottom: 10px;
}

.sidebar nav ul li a {
  color: white;
  text-decoration: none;
  display: block;
  padding: 10px;
  border-radius: 4px;
}

.sidebar nav ul li a:hover,
.sidebar nav ul li.active a {
  background-color: #34495e;
}

.content {
  margin-left: 200px;
  flex: 1;
  padding: 20px;
}

.header {
  margin-bottom: 20px;
}

/* 仪表盘样式 */
.dashboard {
  padding: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.stat-card {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  gap: 15px;
}

.stat-icon {
  font-size: 2em;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 1.5em;
  font-weight: bold;
  color: #3498db;
}

.stat-label {
  color: #666;
  font-size: 0.9em;
}

/* 用户管理样式 */
.users-management,
.products-management {
  padding: 20px;
}

/* 商品卡片样式 */
.product-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.product-card {
  display: flex;
  align-items: center;
  padding: 15px 20px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
}

.product-card:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.product-card.selected {
  background: #f5f7fa;
  border: 1px solid #409eff;
}

.product-checkbox {
  margin-right: 15px;
}

.product-image {
  width: 80px;
  height: 80px;
  margin-right: 20px;
  border-radius: 6px;
  overflow: hidden;
  flex-shrink: 0;
}

.product-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.product-info {
  flex: 1;
  min-width: 200px;
}

.product-name {
  font-weight: 600;
  margin-bottom: 5px;
  color: #303133;
}

.product-desc {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.product-price {
  width: 120px;
  font-size: 16px;
  font-weight: 600;
  color: #e74c3c;
  text-align: center;
}

.product-stock {
  width: 100px;
  text-align: center;
  color: #606266;
}

.product-status {
  width: 80px;
  text-align: center;
}

.product-actions {
  display: flex;
  gap: 10px;
  margin-left: 20px;
}

/* 用户卡片样式 */
.user-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.user-card {
  display: flex;
  align-items: center;
  padding: 15px 20px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
  flex-wrap: wrap;
  gap: 20px;
}

.user-card:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.user-avatar {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  overflow: hidden;
  flex-shrink: 0;
}

.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-info {
  flex: 1;
  min-width: 300px;
}

.user-name-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.username {
  font-weight: 600;
  font-size: 16px;
  color: #303133;
}

.user-details,
.user-login-info {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  font-size: 13px;
  color: #606266;
}

.detail-item {
  display: flex;
  align-items: center;
}

.user-status {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 10px 15px;
  background: #f5f7fa;
  border-radius: 6px;
  flex-shrink: 0;
}

.status-row,
.role-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: #606266;
}

.user-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.table-container {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

table th,
table td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #ddd;
}

table th {
  background-color: #f8f9fa;
}

.btn-edit,
.btn-delete,
.btn-toggle,
.btn-add,
.btn-search,
.btn-reset,
.btn-reset-pwd {
  padding: 5px 10px;
  margin-right: 5px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.btn-edit {
  background-color: #3498db;
  color: white;
}

.btn-delete {
  background-color: #e74c3c;
  color: white;
}

.btn-toggle {
  background-color: #f39c12;
  color: white;
}

.btn-add {
  background-color: #3498db;
  color: white;
  padding: 8px 16px;
  font-size: 14px;
}

.btn-search {
  background-color: #3498db;
  color: white;
  padding: 8px 20px;
  border-radius: 20px;
}

.btn-reset {
  background-color: #95a5a6;
  color: white;
  padding: 8px 20px;
  border-radius: 20px;
}

.btn-reset-pwd {
  background-color: #f39c12;
  color: white;
}

/* 搜索栏样式 */
.search-bar {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 20px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.search-item {
  display: flex;
  align-items: center;
  gap: 5px;
}

.search-item label {
  font-size: 14px;
  color: #666;
}

.search-item input {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  width: 150px;
}

/* 操作栏 */
.action-bar {
  margin-bottom: 15px;
}

/* 头像 */
.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}

/* 角色选择 */
.role-select {
  padding: 4px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

/* 开关按钮 */
.toggle-switch {
  position: relative;
  display: inline-block;
  width: 48px;
  height: 26px;
}

.toggle-switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.toggle-switch .slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #ccc;
  transition: .4s;
  border-radius: 26px;
}

.toggle-switch .slider:before {
  position: absolute;
  content: "";
  height: 20px;
  width: 20px;
  left: 3px;
  bottom: 3px;
  background-color: white;
  transition: .4s;
  border-radius: 50%;
}

.toggle-switch input:checked + .slider {
  background-color: #3498db;
}

.toggle-switch input:checked + .slider:before {
  transform: translateX(22px);
}

/* 分页样式 */
.pagination {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.pagination button {
  padding: 5px 12px;
  border: 1px solid #ddd;
  background-color: white;
  border-radius: 4px;
  cursor: pointer;
}

.pagination button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pagination input[type="number"] {
  width: 50px;
  padding: 5px;
  border: 1px solid #ddd;
  border-radius: 4px;
  text-align: center;
}

.status-active {
  color: green;
  font-weight: bold;
}

.status-inactive {
  color: red;
  font-weight: bold;
}
</style>