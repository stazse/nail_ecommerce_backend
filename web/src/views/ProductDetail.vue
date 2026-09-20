<template>
  <div class="product-detail-page">
    <div class="breadcrumb">
      <router-link to="/">当季精选</router-link><span>／</span><span>{{ product?.Name || '商品详情' }}</span>
    </div>

    <div v-if="loading" class="detail-skeleton"><el-skeleton :rows="9" animated /></div>
    <el-result v-else-if="!product" icon="warning" title="这款设计暂时不可用" sub-title="它可能已经下架，去看看其他灵感吧">
      <template #extra><el-button type="primary" round @click="router.push('/')">返回当季精选</el-button></template>
    </el-result>

    <template v-else>
      <section class="product-shell">
        <div class="visual-panel">
          <div class="visual-label">YOUYOU NAIL ATELIER</div>
          <el-image v-if="product.ImageURL" :src="product.ImageURL" fit="cover" class="product-image">
            <template #error><div class="image-placeholder"><el-icon :size="70"><PictureFilled /></el-icon><span>优优我思</span></div></template>
          </el-image>
          <div v-else class="image-placeholder"><el-icon :size="70"><PictureFilled /></el-icon><span>优优我思</span></div>
          <span class="visual-number">NO. {{ String(product.ID).padStart(3, '0') }}</span>
        </div>

        <div class="product-info">
          <div class="product-kicker">SIGNATURE COLLECTION</div>
          <h1>{{ product.Name }}</h1>
          <div class="rating-line">
            <span class="stars">★★★★★</span>
            <span>精心设计 · 品质之选</span>
          </div>
          <p class="description">{{ product.Description || '为日常增添一抹恰到好处的精致，让每一次举手投足都成为风格表达。' }}</p>

          <div class="price-row">
            <div><small>{{ customizationPrice > 0 ? '含定制选项预计价' : '精选号价' }}</small><strong>¥{{ finalUnitPrice.toFixed(2) }}</strong></div>
            <el-tag :type="product.Stock > 10 ? 'success' : product.Stock > 0 ? 'warning' : 'info'" effect="light" round>
              {{ product.Stock > 0 ? `现货 ${product.Stock} 件` : '暂时售罄' }}
            </el-tag>
          </div>

          <div class="selection-panel">
            <div class="customize-heading">
              <div><span>01</span><p><strong>为这一款单独配置</strong><small>尺寸档案可复用，甲型和长度仅作用于当前款式</small></p></div>
              <router-link v-if="userStore.isLoggedIn" to="/nail-profiles">管理尺寸档案</router-link>
            </div>

            <div class="option-block">
              <label>尺寸方式</label>
              <el-radio-group v-model="sizeMode" size="small">
                <el-radio-button value="standard">标准尺码</el-radio-button>
                <el-radio-button value="profile">十指尺寸档案</el-radio-button>
              </el-radio-group>
              <div v-if="sizeMode === 'standard'" class="size-options">
                <button v-for="size in ['XS', 'S', 'M', 'L']" :key="size" type="button" :class="{ active: config.standard_size === size }" @click="config.standard_size = size">{{ size }}</button>
              </div>
              <div v-else class="profile-select">
                <el-select v-if="profiles.length" v-model="config.nail_profile_id" placeholder="选择使用人的尺寸档案">
                  <el-option v-for="profile in profiles" :key="profile.id" :label="`${profile.name} · ${reviewText(profile.review_status)}`" :value="profile.id" />
                </el-select>
                <div v-else class="no-profile">
                  <span>还没有十指尺寸档案</span>
                  <el-button type="primary" link @click="router.push('/nail-profiles?create=1')">去测量并创建</el-button>
                </div>
              </div>
            </div>

            <div class="option-block">
              <label>甲型</label>
              <div class="shape-options">
                <button v-for="shape in options.shapes" :key="shape.code" type="button" :class="{ active: config.shape_code === shape.code }" @click="config.shape_code = shape.code">
                  <i :class="`shape-icon ${shape.code}`"></i><span>{{ shape.name }}</span><small v-if="shape.additional_price">+¥{{ shape.additional_price }}</small>
                </button>
              </div>
            </div>

            <div class="option-block two-column-options">
              <div>
                <label>成品长度</label>
                <el-select v-model="config.length_code">
                  <el-option v-for="item in options.lengths" :key="item.code" :label="`${item.name}${item.additional_price ? `  +¥${item.additional_price}` : ''}`" :value="item.code" />
                </el-select>
              </div>
              <div>
                <label>表面效果</label>
                <el-select v-model="config.finish">
                  <el-option v-for="item in options.finishes" :key="item.code" :label="`${item.name}${item.additional_price ? `  +¥${item.additional_price}` : ''}`" :value="item.code" />
                </el-select>
              </div>
            </div>

            <div class="option-block">
              <label>设计偏好与参考图 <small>选填，最多 5 张</small></label>
              <el-input v-model="config.customization_note" type="textarea" :rows="2" maxlength="1000" show-word-limit placeholder="例如：保留金色线条，不要大颗水钻" />
              <div class="reference-row">
                <el-upload
                  v-if="config.reference_images.length < 5"
                  :show-file-list="false"
                  accept="image/jpeg,image/png,image/webp"
                  :http-request="uploadReference"
                >
                  <button class="reference-upload" type="button">+ 上传参考图</button>
                </el-upload>
                <div v-for="(image, index) in config.reference_images" :key="image" class="reference-image">
                  <img :src="image" alt="参考图" />
                  <button type="button" @click="config.reference_images.splice(index, 1)">×</button>
                </div>
              </div>
            </div>

            <div class="quantity-row">
              <div><strong>选择数量</strong><small>每次最多选择当前库存数量</small></div>
              <el-input-number v-model="quantity" :min="1" :max="Math.max(product.Stock, 1)" />
            </div>
            <el-button
              type="primary"
              size="large"
              round
              :disabled="product.Stock <= 0"
              :loading="adding"
              @click="addToCart"
            >
              <el-icon><ShoppingCart /></el-icon>
              {{ product.Stock > 0 ? `加入购物车 · ¥${(finalUnitPrice * quantity).toFixed(2)}` : '已售罄' }}
            </el-button>
          </div>

          <div class="detail-benefits">
            <div><span>✦</span><p><strong>精选设计</strong><small>当季灵感款式</small></p></div>
            <div><span>◇</span><p><strong>安心品质</strong><small>细节质感在线</small></p></div>
            <div><span>↗</span><p><strong>快速发货</strong><small>心动无需久等</small></p></div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { PictureFilled, ShoppingCart } from '@element-plus/icons-vue'
import { getProduct } from '@/api/product'
import { getCustomizationOptions, getNailProfiles, uploadReferenceImage } from '@/api/customization'
import { useCartStore } from '@/store/models/cart'
import { useUserStore } from '@/store/models/user'

const route = useRoute()
const router = useRouter()
const cartStore = useCartStore()
const userStore = useUserStore()
const product = ref(null)
const quantity = ref(1)
const loading = ref(true)
const adding = ref(false)
const profiles = ref([])
const sizeMode = ref('standard')
const options = reactive({ shapes: [], lengths: [], finishes: [] })
const config = reactive({
  nail_profile_id: null,
  standard_size: 'M',
  shape_code: 'squoval',
  length_code: 'short',
  finish: 'glossy',
  customization_note: '',
  reference_images: []
})
const customizationPrice = computed(() => {
  const shape = options.shapes.find(item => item.code === config.shape_code)
  const length = options.lengths.find(item => item.code === config.length_code)
  const finish = options.finishes.find(item => item.code === config.finish)
  return Number(shape?.additional_price || 0) + Number(length?.additional_price || 0) + Number(finish?.additional_price || 0)
})
const finalUnitPrice = computed(() => Number(product.value?.Price || 0) + customizationPrice.value)

onMounted(async () => {
  try {
    const [res, optionRes] = await Promise.all([getProduct(route.params.id), getCustomizationOptions()])
    if (res.code === 0) product.value = res.data
    if (optionRes.code === 0) {
      options.shapes = optionRes.data?.shapes || []
      options.lengths = optionRes.data?.lengths || []
      options.finishes = optionRes.data?.finishes || []
    }
    if (userStore.isLoggedIn) {
      const profileRes = await getNailProfiles()
      if (profileRes.code === 0) {
        profiles.value = profileRes.data?.list || []
        config.nail_profile_id = profiles.value.find(item => item.is_default)?.id || profiles.value[0]?.id || null
      }
    }
  } catch {
    product.value = null
  } finally {
    loading.value = false
  }
})

async function addToCart() {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('登录后才能收藏这份心动')
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  if (sizeMode.value === 'profile' && !config.nail_profile_id) {
    ElMessage.warning('请先创建并选择一份十指尺寸档案')
    return
  }
  adding.value = true
  try {
    const customization = {
      nail_profile_id: sizeMode.value === 'profile' ? config.nail_profile_id : null,
      standard_size: sizeMode.value === 'standard' ? config.standard_size : '',
      shape_code: config.shape_code,
      length_code: config.length_code,
      finish: config.finish,
      customization_note: config.customization_note,
      reference_images: config.reference_images
    }
    const res = await cartStore.addToCart(product.value.ID, quantity.value, customization)
    if (res?.code === 0) ElMessage.success('已加入购物车')
  } finally {
    adding.value = false
  }
}

async function uploadReference(uploadOptions) {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('登录后才能上传参考图')
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  const formData = new FormData()
  formData.append('image', uploadOptions.file)
  try {
    const res = await uploadReferenceImage(formData)
    if (res.code === 0) {
      config.reference_images.push(res.data.image_url)
      ElMessage.success('参考图已上传')
      uploadOptions.onSuccess?.()
    }
  } catch (error) {
    uploadOptions.onError?.(error)
  }
}

function reviewText(status) {
  return '已保存'
}
</script>

<style scoped>
.product-detail-page { max-width: 1240px; min-height: 650px; margin: 0 auto; padding: 30px 24px 60px; }
.breadcrumb { margin-bottom: 24px; display: flex; gap: 8px; color: #a08e96; font-size: 12px; }
.breadcrumb a { color: #7e6872; }
.detail-skeleton { padding: 40px; border: 1px solid var(--line); border-radius: var(--radius-lg); background: #fff; }
.product-shell { display: grid; grid-template-columns: minmax(420px, 1.08fr) minmax(380px, .92fr); overflow: hidden; border: 1px solid var(--line); border-radius: 30px; background: #fff; box-shadow: var(--shadow-md); }
.visual-panel { position: relative; min-height: 610px; padding: 34px; overflow: hidden; background: linear-gradient(145deg, #f9e8ed, #e5bccb); }
.visual-panel::before, .visual-panel::after { content: ""; position: absolute; border: 1px solid rgba(255,255,255,.55); border-radius: 50%; }
.visual-panel::before { width: 460px; height: 460px; top: -190px; left: -160px; }
.visual-panel::after { width: 360px; height: 360px; right: -160px; bottom: -160px; }
.visual-label { position: relative; z-index: 2; color: #8d5a6d; font-size: 10px; font-weight: 800; letter-spacing: .22em; }
.product-image, .image-placeholder { position: absolute; z-index: 1; inset: 72px 44px 52px; width: calc(100% - 88px); height: calc(100% - 124px); border-radius: 24px; }
.product-image { box-shadow: 0 25px 60px rgba(80,36,53,.18); }
.image-placeholder { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; color: #b77890; background: rgba(255,255,255,.42); }
.image-placeholder span { font-family: Georgia, serif; font-size: 13px; letter-spacing: .18em; }
.visual-number { position: absolute; z-index: 2; right: 32px; bottom: 25px; color: rgba(92,46,63,.6); font-family: Georgia, serif; font-size: 12px; letter-spacing: .16em; }
.product-info { padding: 62px 54px 48px; display: flex; flex-direction: column; }
.product-kicker { color: var(--brand-primary); font-size: 10px; font-weight: 800; letter-spacing: .22em; }
.product-info h1 { margin: 14px 0 12px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 42px; font-weight: 500; line-height: 1.2; }
.rating-line { display: flex; gap: 12px; color: #a8959d; font-size: 11px; }
.stars { color: #d79653; letter-spacing: .12em; }
.description { min-height: 88px; margin-top: 28px; color: #796a71; font-size: 14px; line-height: 1.9; white-space: pre-wrap; }
.price-row { margin-top: 26px; padding: 23px 0; display: flex; align-items: center; justify-content: space-between; border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); }
.price-row > div { display: flex; flex-direction: column; }
.price-row small { color: #a39199; font-size: 10px; letter-spacing: .08em; }
.price-row strong { margin-top: 3px; color: var(--brand-primary); font-family: Georgia, serif; font-size: 34px; }
.selection-panel { margin-top: 24px; padding: 20px; border-radius: 17px; background: var(--brand-blush); }
.customize-heading { padding-bottom: 16px; display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid #ead6de; }
.customize-heading > div { display: flex; align-items: center; gap: 10px; }
.customize-heading > div > span { width: 30px; height: 30px; display: grid; place-items: center; border-radius: 10px; color: #fff; background: var(--brand-primary); font: 11px Georgia, serif; }
.customize-heading p { display: flex; flex-direction: column; }
.customize-heading strong { color: var(--brand-deep); font-size: 12px; }
.customize-heading small { margin-top: 3px; color: #9e8791; font-size: 9px; }
.customize-heading > a { color: var(--brand-primary); font-size: 10px; font-weight: 700; }
.option-block { margin-top: 17px; }
.option-block > label, .two-column-options label { margin-bottom: 8px; display: block; color: #6e5661; font-size: 11px; font-weight: 700; }
.option-block > label small { color: #aa949e; font-size: 9px; font-weight: 400; }
.size-options { margin-top: 9px; display: grid; grid-template-columns: repeat(4, 1fr); gap: 7px; }
.size-options button { height: 36px; border: 1px solid #e3cbd4; border-radius: 10px; color: #745d67; background: #fff; cursor: pointer; }
.size-options button.active { border-color: var(--brand-primary); color: #fff; background: var(--brand-primary); }
.profile-select { margin-top: 9px; }
.profile-select .el-select { width: 100%; }
.no-profile { padding: 10px 12px; display: flex; align-items: center; justify-content: space-between; border-radius: 10px; background: #fff; color: #927c85; font-size: 10px; }
.shape-options { display: grid; grid-template-columns: repeat(6, 1fr); gap: 7px; }
.shape-options button { min-width: 0; padding: 8px 3px; display: flex; flex-direction: column; align-items: center; border: 1px solid #e4ced6; border-radius: 10px; color: #806974; background: #fff; cursor: pointer; }
.shape-options button.active { border-color: var(--brand-primary); color: var(--brand-primary); box-shadow: inset 0 0 0 1px var(--brand-primary); }
.shape-options span { margin-top: 5px; font-size: 9px; }
.shape-options small { color: #ba778f; font-size: 8px; }
.shape-icon { width: 18px; height: 29px; display: block; border-radius: 9px 9px 5px 5px; background: linear-gradient(#f7c7d5, #cf7595); }
.shape-icon.square { border-radius: 4px; }
.shape-icon.squoval { border-radius: 7px 7px 5px 5px; }
.shape-icon.almond, .shape-icon.oval { border-radius: 50% 50% 8px 8px; }
.shape-icon.coffin { clip-path: polygon(24% 0, 76% 0, 100% 100%, 0 100%); border-radius: 2px; }
.shape-icon.stiletto { clip-path: polygon(50% 0, 100% 100%, 0 100%); border-radius: 0; }
.two-column-options { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.two-column-options .el-select { width: 100%; }
.reference-row { margin-top: 9px; display: flex; flex-wrap: wrap; gap: 8px; }
.reference-upload { width: 64px; height: 64px; border: 1px dashed #d9b9c5; border-radius: 10px; color: #a77386; background: #fff; font-size: 9px; cursor: pointer; }
.reference-image { position: relative; width: 64px; height: 64px; }
.reference-image img { width: 100%; height: 100%; border-radius: 10px; object-fit: cover; }
.reference-image button { position: absolute; top: -5px; right: -5px; width: 18px; height: 18px; border: 0; border-radius: 50%; color: #fff; background: #7d5363; cursor: pointer; }
.quantity-row { margin-bottom: 18px; display: flex; align-items: center; justify-content: space-between; gap: 20px; }
.quantity-row { margin-top: 18px; padding-top: 16px; border-top: 1px solid #ead6de; }
.quantity-row > div { display: flex; flex-direction: column; }
.quantity-row strong { color: var(--brand-deep); font-size: 13px; }
.quantity-row small { margin-top: 4px; color: #a38d96; font-size: 10px; }
.selection-panel > .el-button { width: 100%; min-height: 48px; }
.detail-benefits { margin-top: auto; padding-top: 30px; display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; }
.detail-benefits > div { display: flex; gap: 8px; }
.detail-benefits > div > span { color: var(--brand-primary); }
.detail-benefits p { display: flex; flex-direction: column; }
.detail-benefits strong { color: #66545d; font-size: 11px; }
.detail-benefits small { margin-top: 3px; color: #ad9ca3; font-size: 9px; }

@media (max-width: 900px) {
  .product-shell { grid-template-columns: 1fr; }
  .visual-panel { min-height: 520px; }
  .product-info { padding: 42px 34px; }
}

@media (max-width: 560px) {
  .product-detail-page { padding: 20px 14px 40px; }
  .visual-panel { min-height: 410px; padding: 24px; }
  .product-image, .image-placeholder { inset: 58px 24px 42px; width: calc(100% - 48px); height: calc(100% - 100px); }
  .product-info { padding: 34px 24px; }
  .product-info h1 { font-size: 34px; }
  .detail-benefits { grid-template-columns: 1fr; gap: 14px; }
  .shape-options { grid-template-columns: repeat(3, 1fr); }
  .two-column-options { grid-template-columns: 1fr; }
}
</style>
