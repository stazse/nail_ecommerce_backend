<template>
  <div class="checkout-page">
    <header class="page-heading">
      <span>CHECKOUT</span><h1>确认订单</h1><p>最后一步，确认你的收货信息</p>
    </header>

    <div v-if="cartStore.items.length === 0" class="empty-state">
      <el-empty description="购物车为空，暂时无法结算">
        <el-button type="primary" round @click="$router.push('/')">返回选购</el-button>
      </el-empty>
    </div>

    <div v-else class="checkout-layout">
      <section class="checkout-main">
        <div class="step-card">
          <div class="step-heading"><span>01</span><div><h2>收货信息</h2><p>请填写真实、完整的信息</p></div></div>
          <el-form :model="form" label-position="top" class="shipping-form">
            <div class="form-grid">
              <el-form-item label="联系电话">
                <el-input v-model="form.phone" placeholder="请输入联系电话" />
              </el-form-item>
              <el-form-item label="订单备注">
                <el-input v-model="form.note" placeholder="选填，例如配送时间" />
              </el-form-item>
            </div>
            <el-form-item label="收货地址">
              <el-input v-model="form.address" type="textarea" :rows="4" placeholder="请输入省市区、街道及详细门牌号" />
            </el-form-item>
          </el-form>
        </div>

        <div class="step-card">
          <div class="step-heading"><span>02</span><div><h2>商品确认</h2><p>共 {{ cartStore.totalCount }} 件商品</p></div></div>
          <div class="checkout-items">
            <div v-for="item in cartStore.items" :key="item.id" class="checkout-item">
              <el-image v-if="item.image_url" :src="item.image_url" fit="cover" />
              <div v-else class="checkout-placeholder">Y</div>
              <div>
                <strong>{{ item.name }}</strong>
                <small v-if="item.is_customized">{{ item.profile_name || `标准码 ${item.standard_size}` }} · {{ item.shape_name }} · {{ item.length_name }}</small>
                <small>¥{{ item.price.toFixed(2) }} × {{ item.quantity }}</small>
              </div>
              <span>¥{{ (item.price * item.quantity).toFixed(2) }}</span>
            </div>
          </div>
        </div>
      </section>

      <aside class="payment-summary">
        <span class="summary-kicker">PAYMENT SUMMARY</span>
        <h2>订单汇总</h2>
        <div class="summary-line"><span>商品金额</span><strong>¥{{ cartStore.totalPrice.toFixed(2) }}</strong></div>
        <div class="summary-line"><span>配送费用</span><strong>¥0.00</strong></div>
        <div class="summary-line muted"><span>优惠</span><strong>- ¥0.00</strong></div>
        <div class="summary-total"><span>应付金额</span><strong>¥{{ cartStore.totalPrice.toFixed(2) }}</strong></div>
        <el-button type="primary" size="large" round :loading="submitting" @click="handleSubmit">提交订单</el-button>
        <div class="secure-note">◇ 信息安全保护 · 安心提交订单</div>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useCartStore } from '@/store/models/cart'
import { useUserStore } from '@/store/models/user'
import { createOrder } from '@/api/order'

const router = useRouter()
const cartStore = useCartStore()
const userStore = useUserStore()
const submitting = ref(false)
const form = reactive({ address: '', phone: '', note: '' })

onMounted(() => {
  cartStore.fetchCart()
  form.phone = userStore.userInfo?.phone || ''
})

async function handleSubmit() {
  if (!form.address.trim()) {
    ElMessage.warning('请输入收货地址')
    return
  }
  if (!form.phone.trim()) {
    ElMessage.warning('请输入联系电话')
    return
  }
  submitting.value = true
  try {
    const items = cartStore.items.map(item => ({ cart_id: item.id, product_id: item.product_id, quantity: item.quantity }))
    const res = await createOrder({ items, address: form.address, phone: form.phone, note: form.note })
    if (res.code === 0) {
      ElMessage.success('订单提交成功')
      cartStore.clearCart()
      router.push('/orders')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.checkout-page { max-width: 1160px; min-height: 650px; margin: 0 auto; padding: 54px 24px 60px; }
.page-heading { margin-bottom: 30px; }
.page-heading > span, .summary-kicker { color: var(--brand-primary); font-size: 10px; font-weight: 800; letter-spacing: .2em; }
.page-heading h1 { margin-top: 7px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 40px; font-weight: 500; }
.page-heading p { margin-top: 6px; color: #9b8991; font-size: 13px; }
.checkout-layout { display: grid; grid-template-columns: minmax(0, 1fr) 330px; align-items: start; gap: 22px; }
.checkout-main { display: flex; flex-direction: column; gap: 18px; }
.step-card { padding: 26px; border: 1px solid var(--line); border-radius: 22px; background: #fff; box-shadow: var(--shadow-sm); }
.step-heading { margin-bottom: 24px; display: flex; align-items: center; gap: 14px; }
.step-heading > span { width: 38px; height: 38px; display: inline-flex; align-items: center; justify-content: center; border-radius: 13px; color: #fff; background: var(--brand-primary); font-family: Georgia, serif; font-size: 13px; }
.step-heading h2 { color: var(--brand-deep); font-size: 17px; }
.step-heading p { margin-top: 4px; color: #a18e96; font-size: 11px; }
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.shipping-form :deep(.el-input__wrapper), .shipping-form :deep(.el-textarea__inner) { border: 1px solid var(--line); background: #fcfafb; box-shadow: none; }
.shipping-form :deep(.el-input__wrapper) { min-height: 44px; }
.checkout-items { display: flex; flex-direction: column; }
.checkout-item { padding: 12px 0; display: grid; grid-template-columns: 58px 1fr auto; align-items: center; gap: 14px; }
.checkout-item + .checkout-item { border-top: 1px solid var(--line); }
.checkout-item .el-image, .checkout-placeholder { width: 58px; height: 58px; border-radius: 10px; }
.checkout-placeholder { display: flex; align-items: center; justify-content: center; color: #fff; background: linear-gradient(145deg, #dfa0b7, #aa476d); font-family: Georgia, serif; }
.checkout-item > div { min-width: 0; display: flex; flex-direction: column; }
.checkout-item strong { overflow: hidden; color: var(--brand-deep); font-size: 13px; text-overflow: ellipsis; white-space: nowrap; }
.checkout-item small { margin-top: 5px; color: #a28f97; font-size: 10px; }
.checkout-item > span { color: var(--brand-primary); font-family: Georgia, serif; font-size: 15px; font-weight: 700; }
.payment-summary { position: sticky; top: 126px; padding: 28px; border-radius: 22px; color: #efe3e8; background: linear-gradient(155deg, #5b3042, #37232d); box-shadow: 0 22px 45px rgba(60,34,45,.2); }
.payment-summary h2 { margin: 8px 0 25px; color: #fff; font-family: Georgia, "Songti SC", serif; font-size: 25px; font-weight: 500; }
.payment-summary .summary-kicker { color: #e6a4ba; }
.summary-line { padding: 9px 0; display: flex; justify-content: space-between; color: #cdbac2; font-size: 12px; }
.summary-line strong { color: #fff; }
.summary-line.muted strong { color: #d7a4b5; }
.summary-total { margin: 18px 0 24px; padding-top: 20px; display: flex; align-items: flex-end; justify-content: space-between; border-top: 1px solid rgba(255,255,255,.15); font-size: 13px; }
.summary-total strong { color: #ffc3d7; font-family: Georgia, serif; font-size: 29px; }
.payment-summary .el-button { width: 100%; min-height: 48px; }
.secure-note { margin-top: 14px; color: #aa919c; text-align: center; font-size: 9px; }
.empty-state { padding: 80px 0; border: 1px solid var(--line); border-radius: 22px; background: #fff; }

@media (max-width: 900px) {
  .checkout-layout { grid-template-columns: 1fr; }
  .payment-summary { position: static; }
}

@media (max-width: 560px) {
  .checkout-page { padding: 36px 14px; }
  .form-grid { grid-template-columns: 1fr; gap: 0; }
  .step-card { padding: 20px; }
}
</style>
