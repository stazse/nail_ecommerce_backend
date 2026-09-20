<template>
  <div class="admin-layout">
    <aside class="sidebar">
      <div class="admin-brand">
        <span class="brand-mark">Y</span>
        <div>
          <strong>优优我思</strong>
          <small>NAIL STUDIO ADMIN</small>
        </div>
      </div>
      <div class="menu-label">管理菜单</div>
      <nav>
        <ul>
          <li :class="{ active: currentPage === 'dashboard' }">
            <a href="#" @click.prevent="currentPage = 'dashboard'"><span>01</span>经营概览</a>
          </li>
          <li :class="{ active: currentPage === 'users' }">
            <a href="#" @click.prevent="currentPage = 'users'; loadUsers()"><span>02</span>用户管理</a>
          </li>
          <li :class="{ active: currentPage === 'products' }">
            <a href="#" @click.prevent="currentPage = 'products'; loadProducts()"><span>03</span>商品管理</a>
          </li>
          <li :class="{ active: currentPage === 'orders' }">
            <a href="#" @click.prevent="currentPage = 'orders'; loadOrders()"><span>04</span>订单管理</a>
          </li>
          <li class="logout-item">
            <a href="#" @click.prevent="logout"><span>↗</span>退出登录</a>
          </li>
        </ul>
      </nav>
    </aside>

    <main class="content">
      <header class="header">
        <div>
          <span class="header-kicker">YOYO INSIGHT</span>
          <h1>{{ pageTitle }}</h1>
        </div>
        <div class="admin-profile">
          <div class="admin-avatar">{{ adminInitial }}</div>
          <div>
            <strong>{{ userStore.userInfo?.nickname || userStore.userInfo?.username || '管理员' }}</strong>
            <span>品牌运营中心</span>
          </div>
        </div>
      </header>

      <AdminDashboard v-if="currentPage === 'dashboard'" />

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
            <div class="user-avatar">
              <img v-if="user.avatar" :src="user.avatar" :alt="user.nickname || user.username" />
              <span v-else>{{ (user.nickname || user.username || 'U').slice(0, 1).toUpperCase() }}</span>
            </div>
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
            <div class="product-image">
              <img v-if="product.ImageURL" :src="product.ImageURL" :alt="product.Name" />
              <span v-else>NAIL</span>
            </div>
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

      <!-- 订单管理 -->
      <div v-if="currentPage === 'orders'" class="section">
        <div class="toolbar">
          <el-input
            v-model="orderKeyword"
            placeholder="订单号 / 用户名 / 手机号"
            clearable
            style="width:240px"
            @keyup.enter="searchOrders"
          />
          <el-select v-model="orderStatusFilter" placeholder="订单状态" style="width:140px" @change="searchOrders">
            <el-option label="全部状态" value="all" />
            <el-option label="待处理" value="pending" />
            <el-option label="已发货" value="shipped" />
            <el-option label="已完成" value="completed" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
          <el-button type="primary" @click="searchOrders">查询</el-button>
          <el-button @click="resetOrderSearch">重置</el-button>
        </div>

        <div v-loading="orderLoading" class="order-list">
          <el-empty v-if="!orderLoading && orders.length === 0" description="暂无符合条件的订单" />
          <el-card v-for="order in orders" :key="order.ID" class="admin-order-card" shadow="never">
            <template #header>
              <div class="order-header-row">
                <div>
                  <strong>订单号：{{ order.OrderNo || order.ID }}</strong>
                  <span class="order-user">用户：{{ order.username || `#${order.UserID}` }}</span>
                </div>
                <div class="order-header-meta">
                  <span>{{ formatOrderDate(order.CreatedAt) }}</span>
                  <el-tag :type="orderStatusType(order.Status)">{{ orderStatusText(order.Status) }}</el-tag>
                </div>
              </div>
            </template>

            <div class="admin-order-items">
              <div v-for="item in order.items || []" :key="item.ID" class="admin-order-item">
                <img v-if="item.ImageURL" :src="item.ImageURL" :alt="item.ProductName" />
                <div v-else class="order-image-placeholder">无图</div>
                <div class="order-item-name">
                  <strong>{{ item.ProductName || `商品 #${item.ProductID}` }}</strong>
                  <small v-if="item.CustomizationStatus && item.CustomizationStatus !== 'not_required'">
                    {{ item.ProfileName || `标准码 ${item.StandardSize}` }} · {{ item.ShapeName }} · {{ item.LengthName }} · {{ item.Finish }}
                  </small>
                  <small v-if="item.CustomizationNote">要求：{{ item.CustomizationNote }}</small>
                  <div v-if="orderReferenceImages(item).length" class="admin-reference-images">
                    <el-image
                      v-for="image in orderReferenceImages(item)"
                      :key="image"
                      :src="image"
                      :preview-src-list="orderReferenceImages(item)"
                      fit="cover"
                    />
                  </div>
                </div>
                <div class="order-item-quantity">× {{ item.Quantity }}</div>
                <div class="order-item-price">¥{{ Number(item.Price || 0).toFixed(2) }}</div>
                <div class="order-item-subtotal">¥{{ (Number(item.Price || 0) * item.Quantity).toFixed(2) }}</div>
              </div>
            </div>

            <div class="order-shipping">
              <div><strong>收货地址：</strong>{{ order.Address || '-' }}</div>
              <div><strong>联系电话：</strong>{{ order.Phone || '-' }}</div>
              <div v-if="order.Note"><strong>备注：</strong>{{ order.Note }}</div>
            </div>

            <div class="order-admin-footer">
              <span class="admin-order-total">合计：¥{{ Number(order.Total || 0).toFixed(2) }}</span>
              <div class="order-actions">
                <el-button
                  v-if="order.Status === 'pending'"
                  type="primary"
                  size="small"
                  @click="changeOrderStatus(order, 'shipped')"
                >标记发货</el-button>
                <el-button
                  v-if="order.Status === 'pending'"
                  type="danger"
                  size="small"
                  @click="changeOrderStatus(order, 'cancelled')"
                >取消订单</el-button>
                <el-button
                  v-if="order.Status === 'shipped'"
                  type="success"
                  size="small"
                  @click="changeOrderStatus(order, 'completed')"
                >完成订单</el-button>
              </div>
            </div>
          </el-card>
        </div>

        <el-pagination
          v-model:current-page="orderPage"
          :page-size="orderPageSize"
          :total="orderTotal"
          layout="total, prev, pager, next"
          @current-change="loadOrders"
          style="margin-top:20px;justify-content:flex-end"
        />
      </div>

    </main>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '@/store/models/user'
import { getAllUsers, updateUser, deleteUser, resetPassword as resetPasswordApi, setUserEnable, setUserRole } from '@/api/user'
import { getAdminProducts, deleteProduct as deleteProductApi, toggleProductStatus as toggleProductStatusApi } from '@/api/product'
import { getAllOrders, updateOrderStatus } from '@/api/order'
import AddUserModal from '@/components/AddUserModal.vue'
import DeleteConfirmModal from '@/components/DeleteConfirmModal.vue'
import EditUserModal from '@/components/EditUserModal.vue'
import AddProductModal from '@/components/AddProductModal.vue'
import AdminDashboard from '@/components/AdminDashboard.vue'

const router = useRouter()
const userStore = useUserStore()
const currentPage = ref('dashboard')
const users = ref([])
const products = ref([])
const orders = ref([])

const userPage = ref(1)
const userPageSize = ref(10)
const userTotal = ref(0)
const productPage = ref(1)
const productPageSize = ref(10)
const productTotal = ref(0)
const productStatusFilter = ref('all')
const selectedProducts = ref([])
const orderPage = ref(1)
const orderPageSize = ref(10)
const orderTotal = ref(0)
const orderStatusFilter = ref('all')
const orderKeyword = ref('')
const orderLoading = ref(false)

const showAddModal = ref(false)
const showDeleteModal = ref(false)
const deleteUserId = ref(0)
const deleteUsername = ref('')
const showEditModal = ref(false)
const editUserInfo = ref({})
const showAddProductModal = ref(false)
const editProductInfo = ref({})

const searchForm = ref({ username: '', nickname: '', phone: '', email: '' })

const pageTitle = computed(() => {
  return { dashboard: '经营概览', users: '用户管理', products: '商品管理', orders: '订单管理' }[currentPage.value] || ''
})
const adminInitial = computed(() => {
  const name = userStore.userInfo?.nickname || userStore.userInfo?.username || 'A'
  return name.slice(0, 1).toUpperCase()
})

async function loadUsers() {
  const res = await getAllUsers({ page: userPage.value, size: userPageSize.value, ...searchForm.value })
  if (res.code === 0) {
    users.value = res.data?.list || []
    userTotal.value = res.data?.total || 0
  }
}

async function loadProducts() {
  const res = await getAdminProducts({ page: productPage.value, size: productPageSize.value, status: productStatusFilter.value })
  if (res.code === 0) {
    products.value = (res.data?.list || []).map(p => ({ ...p, selected: false }))
    productTotal.value = res.data?.total || 0
  }
}

async function loadOrders() {
  orderLoading.value = true
  try {
    const res = await getAllOrders({
      page: orderPage.value,
      size: orderPageSize.value,
      status: orderStatusFilter.value,
      keyword: orderKeyword.value.trim()
    })
    if (res.code === 0) {
      orders.value = res.data?.list || []
      orderTotal.value = res.data?.total || 0
    }
  } finally {
    orderLoading.value = false
  }
}

function searchOrders() {
  orderPage.value = 1
  loadOrders()
}

function resetOrderSearch() {
  orderStatusFilter.value = 'all'
  orderKeyword.value = ''
  searchOrders()
}

function orderStatusText(status) {
  return { pending: '待处理', shipped: '已发货', completed: '已完成', cancelled: '已取消' }[status] || status
}

function orderStatusType(status) {
  return { pending: 'warning', shipped: 'primary', completed: 'success', cancelled: 'info' }[status] || 'info'
}

function formatOrderDate(value) {
  if (!value) return ''
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}

function orderReferenceImages(item) {
  if (!item.ReferenceImages) return []
  try {
    const images = JSON.parse(item.ReferenceImages)
    return Array.isArray(images) ? images : []
  } catch {
    return []
  }
}

async function changeOrderStatus(order, status) {
  const action = { shipped: '标记为已发货', completed: '标记为已完成', cancelled: '取消' }[status]
  const detail = status === 'cancelled' ? '取消后库存会自动恢复。' : ''
  try {
    await ElMessageBox.confirm(`确定要将订单 ${order.OrderNo || order.ID} ${action}吗？${detail}`, '确认操作', {
      type: status === 'cancelled' ? 'warning' : 'info'
    })
    const res = await updateOrderStatus(order.ID, status)
    if (res.code === 0) {
      ElMessage.success('订单状态已更新')
      await loadOrders()
    }
  } catch {}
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
    const { value } = await ElMessageBox.prompt(
      `请输入 ${user.username} 的新密码`,
      '重置密码',
      { inputType: 'password', inputPattern: /^.{6,}$/, inputErrorMessage: '密码至少6个字符', confirmButtonText: '确认重置' }
    )
    const res = await resetPasswordApi(user.ID, { password: value })
    if (res.code === 0) ElMessage.success('密码已重置')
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
.sidebar { width: 200px; background: #35252e; color: #fff; padding: 20px; position: fixed; height: 100vh; z-index: 10; }
.sidebar .logo { font-size: 1.4em; margin-bottom: 30px; color: #c94f7c; }
.sidebar nav ul { list-style: none; padding: 0; }
.sidebar nav ul li { margin-bottom: 6px; }
.sidebar nav ul li a { color: #fff; text-decoration: none; display: block; padding: 10px; border-radius: 4px; font-size: 14px; }
.sidebar nav ul li a:hover, .sidebar nav ul li.active a { background: #34495e; }
.content { margin-left: 200px; flex: 1; padding: 20px; background: #f5f7fa; }
.header { margin-bottom: 20px; }
.header h1 { font-size: 20px; color: #333; }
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

.order-list { min-height: 180px; display: flex; flex-direction: column; gap: 14px; }
.admin-order-card { border-radius: 8px; }
.order-header-row { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.order-user { margin-left: 20px; color: #606266; font-size: 13px; }
.order-header-meta { display: flex; align-items: center; gap: 12px; color: #909399; font-size: 13px; }
.admin-order-items { display: flex; flex-direction: column; gap: 8px; }
.admin-order-item { display: grid; grid-template-columns: 48px minmax(180px, 1fr) 70px 100px 110px; align-items: center; gap: 12px; padding: 8px; background: #f8f9fb; border-radius: 6px; }
.admin-order-item img, .order-image-placeholder { width: 48px; height: 48px; border-radius: 4px; object-fit: cover; }
.order-image-placeholder { display: flex; align-items: center; justify-content: center; background: #ebeef5; color: #909399; font-size: 11px; }
.order-item-name { font-weight: 500; }
.order-item-quantity, .order-item-price { color: #606266; text-align: right; }
.order-item-subtotal { color: #e74c3c; font-weight: 600; text-align: right; }
.order-shipping { display: grid; grid-template-columns: 2fr 1fr; gap: 8px 20px; margin-top: 14px; padding: 12px; background: #fafafa; border-radius: 6px; color: #606266; font-size: 13px; }
.order-shipping div:last-child:nth-child(3) { grid-column: 1 / -1; }
.order-admin-footer { display: flex; align-items: center; justify-content: flex-end; gap: 20px; margin-top: 14px; padding-top: 14px; border-top: 1px solid #ebeef5; }
.admin-order-total { color: #e74c3c; font-size: 17px; font-weight: 600; }
.order-actions { display: flex; gap: 8px; }

@media (max-width: 900px) {
  .admin-order-item { grid-template-columns: 48px 1fr 55px 85px; }
  .order-item-price { display: none; }
  .order-header-row { align-items: flex-start; flex-direction: column; }
  .order-header-meta { width: 100%; justify-content: space-between; }
  .order-shipping { grid-template-columns: 1fr; }
}

/* 轻奢美甲品牌后台 */
.admin-layout {
  min-width: 0;
  background: radial-gradient(circle at 90% 0%, rgba(201, 79, 124, .08), transparent 27rem), #f8f5f6;
}
.sidebar {
  box-sizing: border-box;
  width: 236px;
  padding: 28px 18px;
  background: radial-gradient(circle at 10% 8%, rgba(255,255,255,.09), transparent 12rem), linear-gradient(165deg, #4e2d3b, #2e2028 64%, #241b20);
  box-shadow: 16px 0 40px rgba(52, 32, 42, .1);
}
.admin-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 2px 10px 28px;
  border-bottom: 1px solid rgba(255,255,255,.1);
}
.brand-mark {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border: 1px solid rgba(255,255,255,.55);
  border-radius: 50% 50% 44% 44%;
  background: linear-gradient(145deg, #f7bfd0, #c94f7c);
  color: #fff;
  font: 21px Georgia, serif;
  box-shadow: 0 8px 22px rgba(201,79,124,.28);
}
.admin-brand strong, .admin-brand small { display: block; }
.admin-brand strong { color: #fff; font-size: 17px; letter-spacing: .12em; }
.admin-brand small { margin-top: 4px; color: rgba(255,255,255,.46); font-size: 8px; letter-spacing: .16em; }
.menu-label { margin: 28px 11px 10px; color: rgba(255,255,255,.36); font-size: 10px; letter-spacing: .24em; }
.sidebar nav { height: calc(100vh - 155px); }
.sidebar nav ul { display: flex; flex-direction: column; height: 100%; }
.sidebar nav ul li { margin-bottom: 5px; }
.sidebar nav ul li a {
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 12px 14px;
  border: 1px solid transparent;
  border-radius: 10px;
  color: rgba(255,255,255,.7);
  transition: .2s ease;
}
.sidebar nav ul li a span { width: 22px; color: rgba(255,255,255,.38); font: 11px Georgia, serif; }
.sidebar nav ul li a:hover, .sidebar nav ul li.active a {
  border-color: rgba(255,255,255,.11);
  background: rgba(255,255,255,.1);
  color: #fff;
  transform: translateX(2px);
}
.sidebar nav ul li.active a span { color: #f6acc5; }
.sidebar nav ul .logout-item { margin-top: auto; padding-top: 14px; border-top: 1px solid rgba(255,255,255,.09); }
.content { min-width: 0; margin-left: 236px; padding: 30px 34px 52px; background: transparent; }
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
  padding-bottom: 22px;
  border-bottom: 1px solid rgba(86,43,60,.09);
}
.header-kicker { display: block; margin-bottom: 5px; color: #c94f7c; font-size: 9px; font-weight: 700; letter-spacing: .22em; }
.header h1 { margin: 0; color: #35252e; font: 500 27px Georgia, 'Times New Roman', serif; }
.admin-profile {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 13px 8px 8px;
  border: 1px solid rgba(86,43,60,.09);
  border-radius: 14px;
  background: rgba(255,255,255,.72);
}
.admin-avatar { display: grid; place-items: center; width: 36px; height: 36px; border-radius: 50%; background: #562b3c; color: #fff; font-family: Georgia, serif; }
.admin-profile strong, .admin-profile span { display: block; }
.admin-profile strong { color: #4a3440; font-size: 12px; }
.admin-profile span { margin-top: 2px; color: #9c8992; font-size: 10px; }
.section { padding: 0; }
.toolbar {
  margin-bottom: 18px;
  padding: 15px;
  border: 1px solid rgba(86,43,60,.08);
  border-radius: 16px;
  background: rgba(255,255,255,.86);
  box-shadow: 0 12px 36px rgba(70,39,53,.055);
}
.user-card, .product-card {
  border: 1px solid rgba(86,43,60,.075);
  border-radius: 15px;
  box-shadow: 0 10px 30px rgba(70,39,53,.045);
  transition: transform .2s ease, box-shadow .2s ease;
}
.user-card:hover, .product-card:hover { transform: translateY(-2px); box-shadow: 0 16px 36px rgba(70,39,53,.08); }
.product-card.selected { border-color: rgba(201,79,124,.42); background: #fff7fa; }
.user-avatar {
  display: grid;
  place-items: center;
  background: linear-gradient(145deg, #f8d9e3, #c94f7c);
  color: #fff;
  font: 20px Georgia, serif;
  box-shadow: 0 7px 18px rgba(201,79,124,.18);
}
.user-status { border: 1px solid #eee5e9; border-radius: 10px; background: #fbf8f9; }
.product-image {
  display: grid;
  place-items: center;
  border-radius: 12px;
  background: radial-gradient(circle at 30% 20%, rgba(255,255,255,.8), transparent 25%), linear-gradient(145deg, #fae0e8, #d987a4);
  color: rgba(86,43,60,.58);
  font: 11px Georgia, serif;
  letter-spacing: .18em;
}
.product-price, .order-item-subtotal, .admin-order-total { color: #b83f6d; }
.admin-order-card { overflow: hidden; border: 1px solid rgba(86,43,60,.08); border-radius: 16px; background: rgba(255,255,255,.9); box-shadow: 0 12px 34px rgba(70,39,53,.05); }
.admin-order-item { border: 1px solid rgba(86,43,60,.055); border-radius: 10px; background: #fbf8f9; }
.order-shipping { border: 1px solid rgba(86,43,60,.055); border-radius: 10px; background: #fffafb; }
.order-item-name { display: flex; flex-direction: column; gap: 4px; }
.order-item-name small { color: #9d7e8b; font-size: 9px; font-weight: 400; line-height: 1.4; }
.admin-reference-images { margin-top: 3px; display: flex; gap: 5px; }
.admin-reference-images .el-image { width: 34px; height: 34px; border-radius: 6px; }

@media (max-width: 900px) {
  .admin-layout { display: block; }
  .sidebar { position: static; width: 100%; height: auto; padding: 18px; }
  .admin-brand { padding-bottom: 16px; }
  .menu-label { display: none; }
  .sidebar nav { height: auto; }
  .sidebar nav ul { flex-flow: row wrap; gap: 5px; margin: 14px 0 0; }
  .sidebar nav ul li, .sidebar nav ul .logout-item { margin: 0; padding: 0; border: 0; }
  .content { margin-left: 0; padding: 24px 18px 40px; }
  .admin-profile { display: none; }
}
@media (max-width: 620px) {
  .sidebar nav ul li a { padding: 9px 10px; }
  .sidebar nav ul li a span { display: none; }
  .content { padding-inline: 12px; }
  .header h1 { font-size: 23px; }
  .toolbar { align-items: stretch; }
  .toolbar :deep(.el-input), .toolbar :deep(.el-select) { width: 100% !important; }
  .user-actions, .product-actions { width: 100%; flex-wrap: wrap; }
  .product-price, .product-stock, .product-status { width: auto; }
}
</style>
