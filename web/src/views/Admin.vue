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
          <div class="search-item">
            <label>用户名</label>
            <input type="text" v-model="searchForm.username" placeholder="用户名">
          </div>
          <div class="search-item">
            <label>昵称</label>
            <input type="text" v-model="searchForm.nickname" placeholder="昵称">
          </div>
          <div class="search-item">
            <label>手机号</label>
            <input type="text" v-model="searchForm.phone" placeholder="手机号">
          </div>
          <div class="search-item">
            <label>邮箱</label>
            <input type="text" v-model="searchForm.email" placeholder="邮箱">
          </div>
          <button class="btn-search" @click="searchUsers">查询</button>
          <button class="btn-reset" @click="resetSearch">重置</button>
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

        <!-- 用户列表表格 -->
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>头像</th>
                <th>ID</th>
                <th>用户名</th>
                <th>昵称</th>
                <th>手机号</th>
                <th>邮箱</th>
                <th>登录IP</th>
                <th>登录时间</th>
                <th>用户角色</th>
                <th>启用</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="user in users" :key="user.ID">
                <td>
                  <img :src="user.avatar || 'https://via.placeholder.com/40'" class="avatar" alt="头像">
                </td>
                <td>{{ user.ID }}</td>
                <td>{{ user.username }}</td>
                <td>{{ user.nickname || '-' }}</td>
                <td>{{ user.phone || '-' }}</td>
                <td>{{ user.email || '-' }}</td>
                <td>{{ formatIP(user.last_login_ip) || '-' }}</td>
                <td>{{ formatDateTime(user.last_login_at) || '-' }}</td>
                <td>
                  <select v-model="user.role" @change="updateUserRole(user)" class="role-select">
                    <option value="user">普通用户</option>
                    <option value="admin">管理员</option>
                  </select>
                </td>
                <td>
                  <el-switch 
                    v-model="user.enabled" 
                    :active-value="true" 
                    :inactive-value="false" 
                    @change="(val) => switchEnable(user, val)" 
                  />
                </td>
                <td>
                  <button class="btn-edit" @click="showEditModalInfo(user)">编辑</button>
                  <button class="btn-reset-pwd" @click="resetPassword(user)">重置密码</button>
                  <button class="btn-delete" @click="showDeleteConfirm(user.ID, user.username)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 分页 -->
        <div class="pagination">
          <span>共 {{ total }} 条</span>
          <select v-model="pageSize" @change="loadUsers">
            <option :value="10">10条/页</option>
            <option :value="20">20条/页</option>
            <option :value="50">50条/页</option>
          </select>
          <button @click="prevPage" :disabled="currentPage <= 1">上一页</button>
          <span>{{ currentPage }}</span>
          <button @click="nextPage" :disabled="currentPageNum >= totalPages">下一页</button>
          <span>前往</span>
          <input type="number" v-model="goPage" @keyup.enter="goToPage" min="1" :max="totalPages">
          <span>页</span>
        </div>
      </div>

      <!-- 商品管理 -->
      <div v-if="currentPage === 'products'" class="products-management">
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>名称</th>
                <th>价格</th>
                <th>库存</th>
                <th>状态</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="product in products" :key="product.ID">
                <td>{{ product.ID }}</td>
                <td>{{ product.Name }}</td>
                <td>¥{{ product.Price }}</td>
                <td>{{ product.Stock }}</td>
                <td>
                  <span :class="product.Status === 'active' ? 'status-active' : 'status-inactive'">
                    {{ product.Status === 'active' ? '上架' : '下架' }}
                  </span>
                </td>
                <td>
                  <button class="btn-edit" @click="editProduct(product)">编辑</button>
                  <button class="btn-toggle" @click="toggleProductStatus(product.ID)">
                    {{ product.Status === 'active' ? '下架' : '上架' }}
                  </button>
                  <button class="btn-delete" @click="deleteProduct(product.ID)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import AddUserModal from '@/components/AddUserModal.vue'
import DeleteConfirmModal from '@/components/DeleteConfirmModal.vue'
import EditUserModal from '@/components/EditUserModal.vue'

const currentPage = ref('dashboard')
const stats = ref({
  productCount: 0,
  userCount: 0,
  orderCount: 0,
  todayOrderCount: 0
})
const users = ref([])
const products = ref([])

// 新增用户模态框
const showAddModal = ref(false)

// 删除确认模态框
const showDeleteModal = ref(false)
const deleteUserId = ref(0)
const deleteUsername = ref('')

// 编辑用户模态框
const showEditModal = ref(false)
const editUserInfo = ref({})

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
    const response = await fetch('/api/product')
    products.value = await response.json()
  } catch (error) {
    console.error('加载商品列表失败:', error)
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
  try {
    await fetch(`/api/admin/products/${productId}/status`, { method: 'POST' })
    loadProducts()
  } catch (error) {
    console.error('切换商品状态失败:', error)
  }
}

const deleteProduct = async (productId) => {
  if (!confirm('确定删除该商品吗？')) return
  try {
    await fetch(`/api/admin/products/${productId}`, { method: 'DELETE' })
    products.value = products.value.filter(p => p.ID !== productId)
  } catch (error) {
    console.error('删除商品失败:', error)
  }
}

const editProduct = (product) => {
  alert(`编辑商品: ${product.Name}`)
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