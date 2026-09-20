<template>
  <div class="checkout-page">
    <h2>确认订单</h2>
    <div v-if="cartStore.items.length === 0" class="empty-state">
      <el-empty description="购物车为空，无法下单">
        <el-button type="primary" @click="$router.push('/')">去逛逛</el-button>
      </el-empty>
    </div>
    <div v-else class="checkout-content">
      <el-card class="order-summary" shadow="never">
        <template #header><h3>订单商品</h3></template>
        <el-table :data="cartStore.items" size="small">
          <el-table-column label="商品" prop="name" />
          <el-table-column label="单价" width="100">
            <template #default="{ row }">¥{{ row.price.toFixed(2) }}</template>
          </el-table-column>
          <el-table-column label="数量" prop="quantity" width="80" />
          <el-table-column label="小计" width="100">
            <template #default="{ row }">¥{{ (row.price * row.quantity).toFixed(2) }}</template>
          </el-table-column>
        </el-table>
        <div class="order-total-line">
          合计：<span class="total-amount">¥{{ cartStore.totalPrice.toFixed(2) }}</span>
        </div>
      </el-card>
      <el-card class="address-card" shadow="never">
        <template #header><h3>收货信息</h3></template>
        <el-form :model="form" label-position="top">
          <el-form-item label="收货地址">
            <el-input v-model="form.address" type="textarea" placeholder="请输入收货地址" />
          </el-form-item>
          <el-form-item label="联系电话">
            <el-input v-model="form.phone" placeholder="请输入联系电话" />
          </el-form-item>
          <el-form-item label="备注">
            <el-input v-model="form.note" type="textarea" placeholder="订单备注（可选）" />
          </el-form-item>
        </el-form>
      </el-card>
      <el-button type="primary" size="large" :loading="submitting" @click="handleSubmit" style="width: 100%; margin-top: 20px;">
        提交订单
      </el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useCartStore } from '@/store/models/cart'
import { createOrder } from '@/api/order'

const router = useRouter()
const cartStore = useCartStore()
const submitting = ref(false)
const form = reactive({ address: '', phone: '', note: '' })

onMounted(() => {
  cartStore.fetchCart()
})

async function handleSubmit() {
  if (!form.address) {
    ElMessage.warning('请输入收货地址')
    return
  }
  if (!form.phone) {
    ElMessage.warning('请输入联系电话')
    return
  }
  submitting.value = true
  try {
    const items = cartStore.items.map(item => ({
      product_id: item.product_id,
      quantity: item.quantity
    }))
    const res = await createOrder({
      items,
      address: form.address,
      phone: form.phone,
      note: form.note
    })
    if (res.code === 0) {
      ElMessage.success('订单提交成功！')
      cartStore.clearCart()
      router.push('/orders')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.checkout-page {
  max-width: 700px;
  margin: 0 auto;
  padding: 20px;
}

.checkout-page h2 {
  margin-bottom: 24px;
  color: #333;
}

.order-summary,
.address-card {
  margin-bottom: 16px;
}

.order-total-line {
  text-align: right;
  margin-top: 16px;
  font-size: 16px;
}

.total-amount {
  font-size: 24px;
  font-weight: bold;
  color: #e74c3c;
}

.empty-state {
  padding: 80px 0;
}
</style>
