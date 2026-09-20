<template>
  <div class="cart-page">
    <header class="page-heading">
      <div><span>YOUR SELECTION</span><h1>购物车</h1><p>把心动的款式带回家</p></div>
      <router-link to="/">继续选购 →</router-link>
    </header>

    <div v-if="cartStore.items.length === 0" class="empty-state">
      <div class="empty-mark">Y</div>
      <el-empty description="购物车还是空的">
        <el-button type="primary" round @click="$router.push('/')">发现心动款式</el-button>
      </el-empty>
    </div>

    <div v-else class="cart-layout">
      <section class="cart-items">
        <div class="items-heading"><span>已选商品</span><small>{{ cartStore.totalCount }} 件</small></div>
        <article v-for="row in cartStore.items" :key="row.id" class="cart-item">
          <el-image v-if="row.image_url" :src="row.image_url" fit="cover" class="cart-image">
            <template #error><div class="cart-placeholder"><el-icon><PictureFilled /></el-icon></div></template>
          </el-image>
          <div v-else class="cart-placeholder"><el-icon><PictureFilled /></el-icon></div>
          <div class="cart-product-info">
            <span class="item-kicker">YOUYOU SELECTION</span>
            <router-link :to="`/product/${row.product_id}`" class="cart-product-name">{{ row.name }}</router-link>
            <div v-if="row.is_customized" class="customization-summary">
              <span>{{ row.profile_name || `标准码 ${row.standard_size}` }}</span>
              <span>{{ row.shape_name }}</span>
              <span>{{ row.length_name }}</span>
              <span>{{ row.finish_name }}</span>
            </div>
            <small v-if="row.customization_note" class="custom-note">{{ row.customization_note }}</small>
            <span class="stock-note">{{ row.stock > 0 ? `库存 ${row.stock} 件` : '暂时缺货' }}</span>
          </div>
          <div class="unit-price"><small>单价</small><strong>¥{{ Number(row.price).toFixed(2) }}</strong></div>
          <el-input-number
            v-model="row.quantity"
            :min="1"
            :max="row.stock"
            size="small"
            @change="(val) => handleQuantityChange(row, val)"
          />
          <div class="item-subtotal"><small>小计</small><strong>¥{{ (row.price * row.quantity).toFixed(2) }}</strong></div>
          <button class="remove-button" type="button" aria-label="移除商品" @click="handleRemove(row.id)">
            <el-icon><Delete /></el-icon>
          </button>
        </article>
      </section>

      <aside class="cart-summary">
        <span class="summary-kicker">ORDER SUMMARY</span>
        <h2>订单小计</h2>
        <div class="summary-line"><span>商品数量</span><strong>{{ cartStore.totalCount }} 件</strong></div>
        <div class="summary-line"><span>商品金额</span><strong>¥{{ cartStore.totalPrice.toFixed(2) }}</strong></div>
        <div class="summary-line"><span>配送费用</span><strong class="free">结算时计算</strong></div>
        <div class="summary-total"><span>合计</span><strong>¥{{ cartStore.totalPrice.toFixed(2) }}</strong></div>
        <el-button type="primary" size="large" round @click="$router.push('/checkout')">前往结算</el-button>
        <p>提交订单前仍可确认收货信息</p>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, PictureFilled } from '@element-plus/icons-vue'
import { useCartStore } from '@/store/models/cart'

const cartStore = useCartStore()
onMounted(() => cartStore.fetchCart())

function handleQuantityChange(row, val) {
  cartStore.updateQuantity(row.id, val)
}

async function handleRemove(id) {
  try {
    await ElMessageBox.confirm('确定从购物车移除这件商品吗？', '移除商品', { type: 'warning' })
    await cartStore.removeItem(id)
    ElMessage.success('已从购物车移除')
  } catch {}
}
</script>

<style scoped>
.cart-page { max-width: 1200px; min-height: 620px; margin: 0 auto; padding: 54px 24px 60px; }
.page-heading { margin-bottom: 30px; display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; }
.page-heading span, .summary-kicker { color: var(--brand-primary); font-size: 10px; font-weight: 800; letter-spacing: .2em; }
.page-heading h1 { margin-top: 7px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 40px; font-weight: 500; }
.page-heading p { margin-top: 6px; color: #9b8991; font-size: 13px; }
.page-heading > a { color: #7a5c69; font-size: 12px; font-weight: 700; }
.cart-layout { display: grid; grid-template-columns: minmax(0, 1fr) 330px; align-items: start; gap: 22px; }
.cart-items { overflow: hidden; border: 1px solid var(--line); border-radius: 22px; background: #fff; box-shadow: var(--shadow-sm); }
.items-heading { padding: 18px 22px; display: flex; justify-content: space-between; border-bottom: 1px solid var(--line); color: var(--brand-deep); font-size: 13px; font-weight: 700; }
.items-heading small { color: #a48f98; font-weight: 500; }
.cart-item { position: relative; padding: 20px 22px; display: grid; grid-template-columns: 92px minmax(150px, 1fr) 90px 120px 100px 34px; align-items: center; gap: 16px; }
.cart-item + .cart-item { border-top: 1px solid var(--line); }
.cart-image, .cart-placeholder { width: 92px; height: 92px; border-radius: 14px; }
.cart-placeholder { display: flex; align-items: center; justify-content: center; color: #c18ba0; background: linear-gradient(145deg, #faedf2, #ead4dc); }
.cart-product-info { min-width: 0; display: flex; flex-direction: column; gap: 6px; }
.item-kicker { color: #bb8a9c; font-size: 8px; font-weight: 700; letter-spacing: .14em; }
.cart-product-name { overflow: hidden; color: var(--brand-deep); font-size: 15px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.stock-note { color: #a08e96; font-size: 10px; }
.customization-summary { display: flex; flex-wrap: wrap; gap: 5px; }
.customization-summary span { padding: 3px 6px; border-radius: 999px; color: #8b5b6d; background: #f9e9ef; font-size: 8px; }
.custom-note { max-width: 260px; overflow: hidden; color: #9d8992; font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.unit-price, .item-subtotal { display: flex; flex-direction: column; gap: 4px; }
.unit-price small, .item-subtotal small { color: #aa979f; font-size: 9px; }
.unit-price strong { color: #6d5a63; font-size: 13px; }
.item-subtotal strong { color: var(--brand-primary); font-family: Georgia, serif; font-size: 16px; }
.remove-button { width: 32px; height: 32px; border: 0; border-radius: 10px; color: #b59fa8; background: transparent; cursor: pointer; }
.remove-button:hover { color: #d14f64; background: #fff0f2; }
.cart-summary { position: sticky; top: 126px; padding: 28px; border: 1px solid #eadce1; border-radius: 22px; background: linear-gradient(160deg, #fff, #fff6f8); box-shadow: var(--shadow-sm); }
.cart-summary h2 { margin: 8px 0 25px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 25px; font-weight: 500; }
.summary-line { padding: 9px 0; display: flex; justify-content: space-between; color: #85727b; font-size: 12px; }
.summary-line strong { color: #5f4d55; }
.summary-line .free { color: #8b735d; font-size: 10px; }
.summary-total { margin: 18px 0 22px; padding-top: 19px; display: flex; align-items: flex-end; justify-content: space-between; border-top: 1px solid var(--line); color: var(--brand-deep); font-size: 14px; font-weight: 700; }
.summary-total strong { color: var(--brand-primary); font-family: Georgia, serif; font-size: 28px; }
.cart-summary .el-button { width: 100%; min-height: 46px; }
.cart-summary > p { margin-top: 13px; color: #b09da5; text-align: center; font-size: 9px; }
.empty-state { position: relative; padding: 74px 0; overflow: hidden; border: 1px solid var(--line); border-radius: 24px; background: rgba(255,255,255,.72); }
.empty-mark { position: absolute; right: 9%; bottom: -60px; color: rgba(201,79,124,.07); font-family: Georgia, serif; font-size: 230px; font-style: italic; }

@media (max-width: 980px) {
  .cart-layout { grid-template-columns: 1fr; }
  .cart-summary { position: static; }
  .cart-item { grid-template-columns: 82px minmax(130px, 1fr) 115px 90px 34px; }
  .unit-price { display: none; }
  .cart-image, .cart-placeholder { width: 82px; height: 82px; }
}

@media (max-width: 680px) {
  .cart-page { padding: 36px 14px; }
  .cart-item { padding: 16px; grid-template-columns: 72px 1fr 32px; align-items: start; }
  .cart-image, .cart-placeholder { width: 72px; height: 72px; grid-row: 1 / 3; }
  .cart-item > .el-input-number { grid-column: 2; width: 112px; }
  .item-subtotal { position: absolute; right: 16px; bottom: 20px; }
  .remove-button { grid-column: 3; grid-row: 1; }
}
</style>
