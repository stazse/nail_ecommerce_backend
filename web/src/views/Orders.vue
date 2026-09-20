<template>
  <div class="orders-page">
    <h2>我的订单</h2>
    <div v-if="orders.length === 0" class="empty-state">
      <el-empty description="暂无订单">
        <el-button type="primary" @click="$router.push('/')">去逛逛</el-button>
      </el-empty>
    </div>
    <div v-else class="order-list">
      <el-card v-for="order in orders" :key="order.ID" class="order-card" shadow="never">
        <div class="order-header">
          <span class="order-id">订单号：{{ order.ID }}</span>
          <span class="order-date">{{ formatDate(order.CreatedAt) }}</span>
          <el-tag :type="statusType(order.Status)">{{ statusText(order.Status) }}</el-tag>
        </div>
        <el-table :data="order.Items || order.OrderItems || []" size="small">
          <el-table-column label="商品" prop="ProductID" />
          <el-table-column label="数量" prop="Quantity" />
          <el-table-column label="单价">
            <template #default="{ row }">¥{{ (row.Price || 0).toFixed(2) }}</template>
          </el-table-column>
        </el-table>
        <div class="order-footer">
          <span class="order-total">合计：¥{{ (order.Total || 0).toFixed(2) }}</span>
          <el-button
            v-if="order.Status === 'pending'"
            type="danger"
            size="small"
            @click="handleCancel(order.ID)"
          >
            取消订单
          </el-button>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getOrders, cancelOrder } from '@/api/order'

const orders = ref([])

onMounted(async () => {
  const res = await getOrders()
  if (res.code === 0) {
    orders.value = res.data?.list || []
  }
})

function formatDate(dateStr) {
  if (!dateStr) return ''
  try {
    return new Date(dateStr).toLocaleString('zh-CN')
  } catch {
    return dateStr
  }
}

function statusType(status) {
  const map = { pending: 'warning', cancelled: 'info', completed: 'success', shipped: '' }
  return map[status] || 'info'
}

function statusText(status) {
  const map = { pending: '待处理', cancelled: '已取消', completed: '已完成', shipped: '已发货' }
  return map[status] || status
}

async function handleCancel(id) {
  try {
    await ElMessageBox.confirm('确定要取消该订单吗？', '提示', { type: 'warning' })
    const res = await cancelOrder(id)
    if (res.code === 0) {
      ElMessage.success('订单已取消')
      const order = orders.value.find(o => o.ID === id)
      if (order) order.Status = 'cancelled'
    }
  } catch {}
}
</script>

<style scoped>
.orders-page {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}

.orders-page h2 {
  margin-bottom: 24px;
  color: #333;
}

.order-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.order-card {
  border-radius: 8px;
}

.order-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 12px;
}

.order-id {
  font-weight: 500;
}

.order-date {
  color: #999;
  font-size: 13px;
  flex: 1;
}

.order-footer {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 16px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.order-total {
  font-size: 16px;
  font-weight: 600;
  color: #e74c3c;
}

.empty-state {
  padding: 80px 0;
}
</style>
