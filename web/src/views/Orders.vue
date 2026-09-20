<template>
  <div class="orders-page">
    <header class="page-heading">
      <div><span>ORDER HISTORY</span><h1>我的订单</h1><p>在这里查看每一份心动的旅程</p></div>
      <router-link to="/">继续发现 →</router-link>
    </header>

    <div class="status-tabs">
      <button
        v-for="tab in statusTabs"
        :key="tab.value"
        type="button"
        :class="{ active: activeStatus === tab.value }"
        @click="activeStatus = tab.value"
      >
        {{ tab.label }} <span>{{ statusCount(tab.value) }}</span>
      </button>
    </div>

    <div v-loading="loading" class="orders-content">
      <div v-if="!loading && filteredOrders.length === 0" class="empty-state">
        <el-empty description="这里暂时没有订单">
          <el-button type="primary" round @click="$router.push('/')">去发现心动款式</el-button>
        </el-empty>
      </div>

      <div v-else class="order-list">
        <article v-for="order in filteredOrders" :key="order.ID" class="order-card">
          <header class="order-header">
            <div>
              <span class="order-kicker">ORDER NO.</span>
              <strong>{{ order.OrderNo || order.ID }}</strong>
              <small>{{ formatDate(order.CreatedAt) }}</small>
            </div>
            <el-tag :type="statusType(order.Status)" effect="light" round>{{ statusText(order.Status) }}</el-tag>
          </header>

          <div v-if="order.Status !== 'cancelled'" class="status-track">
            <div v-for="(step, index) in orderSteps" :key="step.status" :class="{ active: statusProgress(order.Status) >= index }">
              <span></span><small>{{ step.label }}</small>
            </div>
          </div>
          <div v-else class="cancelled-note">该订单已取消，相关库存已经恢复</div>

          <div class="order-items">
            <div v-for="item in order.Items || order.OrderItems || []" :key="item.ID" class="order-item">
              <el-image v-if="item.ImageURL" :src="item.ImageURL" fit="cover" />
              <div v-else class="item-placeholder">Y</div>
              <div class="item-info">
                <strong>{{ item.ProductName || `商品 #${item.ProductID}` }}</strong>
                <div v-if="item.CustomizationStatus && item.CustomizationStatus !== 'not_required'" class="order-customization">
                  <span>{{ item.ProfileName || `标准码 ${item.StandardSize}` }}</span>
                  <span>{{ item.ShapeName }}</span>
                  <span>{{ item.LengthName }}</span>
                  <span>{{ item.Finish }}</span>
                </div>
                <small v-if="item.CustomizationNote" class="order-custom-note">{{ item.CustomizationNote }}</small>
                <div v-if="referenceImages(item).length" class="order-reference-images">
                  <el-image
                    v-for="image in referenceImages(item)"
                    :key="image"
                    :src="image"
                    :preview-src-list="referenceImages(item)"
                    fit="cover"
                  />
                </div>
                <small>¥{{ Number(item.Price || 0).toFixed(2) }} × {{ item.Quantity }}</small>
              </div>
              <span>¥{{ (Number(item.Price || 0) * item.Quantity).toFixed(2) }}</span>
            </div>
          </div>

          <div v-if="order.Address" class="shipping-info">
            <div><small>配送至</small><span>{{ order.Address }}</span></div>
            <div><small>联系电话</small><span>{{ order.Phone }}</span></div>
            <div v-if="order.Note"><small>订单备注</small><span>{{ order.Note }}</span></div>
          </div>

          <footer class="order-footer">
            <div><small>订单合计</small><strong>¥{{ Number(order.Total || 0).toFixed(2) }}</strong></div>
            <el-button v-if="order.Status === 'pending'" type="danger" plain round @click="handleCancel(order.ID)">取消订单</el-button>
          </footer>
        </article>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getOrders, cancelOrder } from '@/api/order'

const orders = ref([])
const loading = ref(false)
const activeStatus = ref('all')
const statusTabs = [
  { value: 'all', label: '全部' },
  { value: 'pending', label: '待处理' },
  { value: 'shipped', label: '已发货' },
  { value: 'completed', label: '已完成' },
  { value: 'cancelled', label: '已取消' }
]
const orderSteps = [
  { status: 'pending', label: '订单已提交' },
  { status: 'shipped', label: '商品已发货' },
  { status: 'completed', label: '订单已完成' }
]
const filteredOrders = computed(() => activeStatus.value === 'all'
  ? orders.value
  : orders.value.filter(order => order.Status === activeStatus.value))

onMounted(async () => {
  loading.value = true
  try {
    const res = await getOrders()
    if (res.code === 0) orders.value = res.data?.list || []
  } finally {
    loading.value = false
  }
})

function statusCount(status) {
  return status === 'all' ? orders.value.length : orders.value.filter(order => order.Status === status).length
}

function formatDate(value) {
  if (!value) return ''
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}

function statusType(status) {
  return { pending: 'warning', cancelled: 'info', completed: 'success', shipped: 'primary' }[status] || 'info'
}

function statusText(status) {
  return { pending: '待处理', cancelled: '已取消', completed: '已完成', shipped: '已发货' }[status] || status
}

function statusProgress(status) {
  return { pending: 0, shipped: 1, completed: 2 }[status] ?? 0
}

function referenceImages(item) {
  if (!item.ReferenceImages) return []
  try {
    const images = JSON.parse(item.ReferenceImages)
    return Array.isArray(images) ? images : []
  } catch {
    return []
  }
}

async function handleCancel(id) {
  try {
    await ElMessageBox.confirm('确定取消该订单吗？取消后库存会自动恢复。', '取消订单', { type: 'warning' })
    const res = await cancelOrder(id)
    if (res.code === 0) {
      ElMessage.success('订单已取消')
      const order = orders.value.find(item => item.ID === id)
      if (order) order.Status = 'cancelled'
    }
  } catch {}
}
</script>

<style scoped>
.orders-page { max-width: 1040px; min-height: 650px; margin: 0 auto; padding: 54px 24px 60px; }
.page-heading { margin-bottom: 28px; display: flex; align-items: flex-end; justify-content: space-between; }
.page-heading span, .order-kicker { color: var(--brand-primary); font-size: 10px; font-weight: 800; letter-spacing: .2em; }
.page-heading h1 { margin-top: 7px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 40px; font-weight: 500; }
.page-heading p { margin-top: 6px; color: #9b8991; font-size: 13px; }
.page-heading > a { color: #7a5c69; font-size: 12px; font-weight: 700; }
.status-tabs { margin-bottom: 20px; display: flex; gap: 8px; overflow-x: auto; }
.status-tabs button { padding: 9px 14px; display: flex; align-items: center; gap: 7px; border: 1px solid var(--line); border-radius: 999px; color: #806d76; background: #fff; cursor: pointer; white-space: nowrap; }
.status-tabs button span { min-width: 20px; padding: 2px 5px; border-radius: 999px; background: #f4ecef; font-size: 9px; }
.status-tabs button.active { color: #fff; border-color: var(--brand-primary); background: var(--brand-primary); }
.status-tabs button.active span { background: rgba(255,255,255,.2); }
.orders-content { min-height: 300px; }
.order-list { display: flex; flex-direction: column; gap: 18px; }
.order-card { overflow: hidden; border: 1px solid var(--line); border-radius: 22px; background: #fff; box-shadow: var(--shadow-sm); }
.order-header { padding: 20px 24px; display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid var(--line); background: linear-gradient(100deg, #fff, #fff8fa); }
.order-header > div { display: flex; align-items: baseline; gap: 13px; }
.order-header strong { color: var(--brand-deep); font-family: Georgia, serif; font-size: 15px; letter-spacing: .04em; }
.order-header small { color: #aa979f; font-size: 10px; }
.status-track { max-width: 580px; margin: 22px auto 14px; display: grid; grid-template-columns: repeat(3, 1fr); }
.status-track > div { position: relative; display: flex; flex-direction: column; align-items: center; gap: 7px; color: #b5a6ac; }
.status-track > div::before { content: ""; position: absolute; top: 6px; right: 50%; left: -50%; height: 2px; background: #eee6e9; }
.status-track > div:first-child::before { display: none; }
.status-track span { position: relative; z-index: 1; width: 14px; height: 14px; border: 3px solid #eee6e9; border-radius: 50%; background: #fff; }
.status-track small { font-size: 10px; }
.status-track > div.active { color: var(--brand-primary); }
.status-track > div.active::before { background: #e5a5bc; }
.status-track > div.active span { border-color: var(--brand-primary); background: var(--brand-primary); }
.cancelled-note { margin: 18px 24px 6px; padding: 10px 13px; border-radius: 10px; color: #8b7a82; background: #f6f3f4; font-size: 11px; }
.order-items { padding: 12px 24px; }
.order-item { padding: 10px 0; display: grid; grid-template-columns: 58px 1fr auto; align-items: center; gap: 14px; }
.order-item + .order-item { border-top: 1px solid var(--line); }
.order-item .el-image, .item-placeholder { width: 58px; height: 58px; border-radius: 11px; }
.item-placeholder { display: flex; align-items: center; justify-content: center; color: #fff; background: linear-gradient(145deg, #d98aa6, #a74669); font-family: Georgia, serif; }
.item-info { display: flex; flex-direction: column; }
.item-info strong { color: var(--brand-deep); font-size: 13px; }
.item-info small { margin-top: 5px; color: #a28f97; font-size: 10px; }
.order-item > span { color: var(--brand-primary); font-family: Georgia, serif; font-weight: 700; }
.order-customization { margin: 5px 0 2px; display: flex; flex-wrap: wrap; gap: 5px; }
.order-customization > span { padding: 3px 6px; border-radius: 999px; color: #8c6070; background: #f9eaf0; font-size: 8px; }
.order-custom-note { max-width: 500px; overflow: hidden; color: #9b8790 !important; text-overflow: ellipsis; white-space: nowrap; }
.order-reference-images { margin: 4px 0; display: flex; gap: 5px; }
.order-reference-images .el-image { width: 34px; height: 34px; border-radius: 6px; }
.shipping-info { margin: 2px 24px 18px; padding: 14px 16px; display: grid; grid-template-columns: 2fr 1fr; gap: 10px 18px; border-radius: 12px; background: #fbf8f9; }
.shipping-info > div { display: flex; flex-direction: column; }
.shipping-info small { color: #ae9ca3; font-size: 9px; }
.shipping-info span { margin-top: 4px; color: #75636c; font-size: 11px; line-height: 1.5; }
.order-footer { padding: 17px 24px; display: flex; align-items: center; justify-content: flex-end; gap: 22px; border-top: 1px solid var(--line); }
.order-footer > div { display: flex; align-items: baseline; gap: 10px; }
.order-footer small { color: #9e8c94; font-size: 10px; }
.order-footer strong { color: var(--brand-primary); font-family: Georgia, serif; font-size: 22px; }
.empty-state { padding: 75px 0; border: 1px solid var(--line); border-radius: 22px; background: #fff; }

@media (max-width: 620px) {
  .orders-page { padding: 36px 14px; }
  .page-heading > a { display: none; }
  .order-header > div { align-items: flex-start; flex-direction: column; gap: 5px; }
  .shipping-info { grid-template-columns: 1fr; }
  .status-track { margin-right: 10px; margin-left: 10px; }
}
</style>
