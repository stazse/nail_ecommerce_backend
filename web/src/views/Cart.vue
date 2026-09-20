<template>
  <div class="cart-page">
    <h2>购物车</h2>
    <div v-if="cartStore.items.length === 0" class="empty-state">
      <el-empty description="购物车是空的">
        <el-button type="primary" @click="$router.push('/')">去逛逛</el-button>
      </el-empty>
    </div>
    <div v-else class="cart-content">
      <el-table :data="cartStore.items" style="width: 100%" row-key="id">
        <el-table-column label="商品" min-width="300">
          <template #default="{ row }">
            <div class="cart-product">
              <el-image :src="row.image_url || 'https://via.placeholder.com/80'" fit="cover" class="cart-image" />
              <div class="cart-product-info">
                <div class="cart-product-name">{{ row.name }}</div>
                <div class="cart-product-price">¥{{ row.price.toFixed(2) }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="单价" width="120" align="center">
          <template #default="{ row }">¥{{ row.price.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="数量" width="160" align="center">
          <template #default="{ row }">
            <el-input-number
              v-model="row.quantity"
              :min="1"
              :max="row.stock"
              size="small"
              @change="(val) => handleQuantityChange(row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="小计" width="120" align="center">
          <template #default="{ row }">
            <span class="subtotal">¥{{ (row.price * row.quantity).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80" align="center">
          <template #default="{ row }">
            <el-button type="danger" size="small" @click="handleRemove(row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="cart-bottom">
        <div class="cart-total">
          合计：<span class="total-price">¥{{ cartStore.totalPrice.toFixed(2) }}</span>
        </div>
        <el-button type="primary" size="large" @click="$router.push('/checkout')">
          去结算
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useCartStore } from '@/store/models/cart'

const cartStore = useCartStore()

onMounted(() => {
  cartStore.fetchCart()
})

function handleQuantityChange(row, val) {
  cartStore.updateQuantity(row.id, val)
}

function handleRemove(id) {
  ElMessageBox.confirm('确定要移除该商品吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    cartStore.removeItem(id)
    ElMessage.success('已移除')
  }).catch(() => {})
}
</script>

<style scoped>
.cart-page {
  max-width: 1000px;
  margin: 0 auto;
  padding: 20px;
}

.cart-page h2 {
  margin-bottom: 24px;
  color: #333;
}

.cart-product {
  display: flex;
  align-items: center;
  gap: 12px;
}

.cart-image {
  width: 80px;
  height: 80px;
  border-radius: 8px;
  flex-shrink: 0;
}

.cart-product-name {
  font-weight: 500;
  margin-bottom: 4px;
}

.cart-product-price {
  color: #999;
  font-size: 13px;
}

.subtotal {
  color: #e74c3c;
  font-weight: 600;
}

.cart-bottom {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 24px;
  margin-top: 24px;
  padding: 20px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.05);
}

.cart-total {
  font-size: 16px;
}

.total-price {
  font-size: 24px;
  font-weight: bold;
  color: #e74c3c;
}

.empty-state {
  padding: 80px 0;
}
</style>
