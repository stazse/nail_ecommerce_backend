<template>
  <div class="product-list-page">
    <section class="hero">
      <div class="hero-copy">
        <div class="eyebrow"><span></span> 2026 SPRING COLLECTION</div>
        <h1>让指尖成为<br><em>你的风格签名</em></h1>
        <p>从温柔裸色到灵动闪耀，发现为每一种心情而生的精致美甲。</p>
        <div class="hero-search">
          <el-input
            v-model="searchKeyword"
            placeholder="搜索颜色、风格或灵感"
            size="large"
            clearable
            @keyup.enter="doSearch"
          >
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-button type="primary" size="large" @click="doSearch">寻找灵感</el-button>
        </div>
        <div class="hero-notes">
          <span>手工质感</span><i></i><span>当季设计</span><i></i><span>安心选购</span>
        </div>
      </div>
      <div class="hero-art" aria-hidden="true">
        <div class="art-orbit orbit-one"></div>
        <div class="art-orbit orbit-two"></div>
        <div class="art-caption">NEW<br><strong>MOOD</strong></div>
        <div class="nail nail-one"><span></span></div>
        <div class="nail nail-two"><span></span></div>
        <div class="nail nail-three"><span></span></div>
        <div class="nail nail-four"><span></span></div>
        <div class="art-badge">限定<br>灵感</div>
      </div>
    </section>

    <section class="service-strip">
      <div><span class="service-icon">✦</span><p><strong>精选设计</strong><small>每一款都值得被看见</small></p></div>
      <div><span class="service-icon">◇</span><p><strong>安心品质</strong><small>细节经得起近距离欣赏</small></p></div>
      <div><span class="service-icon">↗</span><p><strong>快速发货</strong><small>让心动不必久等</small></p></div>
    </section>

    <section class="products-section">
      <div class="section-header">
        <div>
          <span class="section-eyebrow">{{ searchKeyword.trim() ? 'SEARCH RESULT' : 'CURATED FOR YOU' }}</span>
          <h2>{{ searchKeyword.trim() ? `“${searchKeyword.trim()}” 的搜索结果` : '当季精选' }}</h2>
          <p>{{ searchKeyword.trim() ? `找到 ${total} 件相关商品` : '用颜色和光泽，表达此刻的你' }}</p>
        </div>
        <span class="product-count">{{ total }} 件作品</span>
      </div>

      <div v-loading="loading" class="products-content">
        <div v-if="!loading && products.length === 0" class="empty-state">
          <el-empty description="暂时没有找到心仪的款式">
            <el-button type="primary" round @click="clearSearch">看看全部精选</el-button>
          </el-empty>
        </div>

        <div v-else class="product-grid">
          <article v-for="product in products" :key="product.ID" class="product-card">
            <router-link :to="`/product/${product.ID}`" class="product-link">
              <div class="product-visual">
                <el-image v-if="product.ImageURL" :src="product.ImageURL" fit="cover" class="product-image" lazy>
                  <template #error><div class="image-placeholder"><el-icon :size="44"><PictureFilled /></el-icon><span>优优我思</span></div></template>
                </el-image>
                <div v-else class="image-placeholder"><el-icon :size="44"><PictureFilled /></el-icon><span>优优我思</span></div>
                <span v-if="product.Stock <= 5 && product.Stock > 0" class="stock-badge">仅余 {{ product.Stock }} 件</span>
                <span v-if="product.Stock <= 0" class="stock-badge sold-out">暂时售罄</span>
                <span class="view-detail">查看详情 <b>→</b></span>
              </div>
              <div class="product-info">
                <div class="product-title-row">
                  <h3>{{ product.Name }}</h3>
                  <span>¥{{ Number(product.Price || 0).toFixed(2) }}</span>
                </div>
                <p>{{ product.Description || '为日常增添一抹恰到好处的精致。' }}</p>
              </div>
            </router-link>
            <div class="product-actions">
              <el-button
                type="primary"
                plain
                round
                :disabled="product.Stock <= 0"
                @click="goCustomize(product)"
              >
                <el-icon><ShoppingCart /></el-icon>
                {{ product.Stock > 0 ? '开始定制' : '已售罄' }}
              </el-button>
            </div>
          </article>
        </div>
      </div>

      <div v-if="total > pageSize" class="pagination-box">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="prev, pager, next"
          @current-change="loadCurrentPage"
        />
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Search, ShoppingCart, PictureFilled } from '@element-plus/icons-vue'
import { getProducts, searchProducts } from '@/api/product'

const route = useRoute()
const router = useRouter()
const products = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(12)
const loading = ref(false)
const searchKeyword = ref(route.query.keyword || '')

watch(() => route.query.keyword, (val) => {
  searchKeyword.value = val || ''
  page.value = 1
  loadCurrentPage()
})

onMounted(loadCurrentPage)

async function loadProducts() {
  loading.value = true
  try {
    const res = await getProducts({ page: page.value, size: pageSize.value })
    if (res.code === 0) {
      products.value = res.data?.list || []
      total.value = res.data?.total || 0
    }
  } finally {
    loading.value = false
  }
}

async function doKeywordSearch(keyword) {
  loading.value = true
  try {
    const res = await searchProducts(keyword, { page: page.value, size: pageSize.value })
    if (res.code === 0) {
      products.value = res.data?.list || []
      total.value = res.data?.total || 0
    }
  } finally {
    loading.value = false
  }
}

function doSearch() {
  page.value = 1
  loadCurrentPage()
}

function clearSearch() {
  searchKeyword.value = ''
  page.value = 1
  loadProducts()
}

function loadCurrentPage() {
  const keyword = searchKeyword.value.trim()
  return keyword ? doKeywordSearch(keyword) : loadProducts()
}

function goCustomize(product) {
  router.push(`/product/${product.ID}`)
}
</script>

<style scoped>
.product-list-page { overflow: hidden; }
.hero { position: relative; min-height: 560px; max-width: 1340px; margin: 0 auto; padding: 70px 72px; display: grid; grid-template-columns: 1.05fr .95fr; align-items: center; overflow: hidden; border-radius: 0 0 42px 42px; background: linear-gradient(120deg, #fff8fa 0%, #f8dfe8 56%, #e9b8ca 100%); }
.hero::before { content: ""; position: absolute; inset: auto auto -170px -120px; width: 400px; height: 400px; border: 1px solid rgba(160, 71, 104, .12); border-radius: 50%; }
.hero-copy { position: relative; z-index: 2; max-width: 640px; }
.eyebrow { display: flex; align-items: center; gap: 10px; margin-bottom: 22px; color: #9b5a72; font-size: 11px; font-weight: 700; letter-spacing: .19em; }
.eyebrow span { width: 34px; height: 1px; background: #b76b87; }
.hero h1 { color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: clamp(46px, 5.3vw, 76px); font-weight: 500; line-height: 1.13; letter-spacing: -.04em; }
.hero h1 em { color: var(--brand-primary); font-style: italic; font-weight: 500; }
.hero-copy > p { max-width: 520px; margin-top: 24px; color: #75636c; font-size: 16px; line-height: 1.9; }
.hero-search { max-width: 540px; margin-top: 34px; display: flex; gap: 10px; }
.hero-search :deep(.el-input__wrapper) { min-height: 50px; padding: 0 17px; border: 1px solid rgba(137, 73, 96, .16); border-radius: 15px; background: rgba(255,255,255,.82); box-shadow: 0 12px 28px rgba(82,43,60,.08); }
.hero-search .el-button { min-width: 116px; border-radius: 15px; }
.hero-notes { margin-top: 24px; display: flex; align-items: center; gap: 10px; color: #9b7f89; font-size: 11px; letter-spacing: .07em; }
.hero-notes i { width: 3px; height: 3px; border-radius: 50%; background: #c98aa1; }
.hero-art { position: relative; z-index: 1; width: min(430px, 38vw); height: min(430px, 38vw); min-width: 340px; min-height: 340px; justify-self: end; border-radius: 50%; background: radial-gradient(circle at 38% 34%, #fff 0 7%, #f6e2e8 8% 28%, #d88ba7 65%, #bd5f82 100%); box-shadow: inset -30px -30px 70px rgba(100, 34, 60, .17), 0 35px 80px rgba(115, 52, 76, .19); }
.art-orbit { position: absolute; border: 1px solid rgba(255,255,255,.7); border-radius: 50%; }
.orbit-one { inset: 30px; }
.orbit-two { inset: 82px; border-style: dashed; }
.art-caption { position: absolute; top: 72px; left: 54px; color: rgba(89,39,57,.64); font-family: Georgia, serif; font-size: 13px; letter-spacing: .24em; line-height: 1.5; }
.art-caption strong { color: #6d3248; font-size: 24px; letter-spacing: .1em; }
.nail { position: absolute; width: 62px; height: 144px; padding: 7px; border-radius: 40px 40px 28px 28px; background: rgba(255,255,255,.55); box-shadow: 0 18px 32px rgba(72,27,44,.18); transform-origin: center bottom; }
.nail span { display: block; width: 100%; height: 100%; border-radius: inherit; }
.nail-one { top: 72px; right: 96px; transform: rotate(17deg); }
.nail-one span { background: linear-gradient(160deg, #fff5f6, #dd718f); }
.nail-two { top: 158px; right: 52px; transform: rotate(48deg) scale(.9); }
.nail-two span { background: linear-gradient(160deg, #722d48, #d87b9c); }
.nail-three { right: 154px; bottom: 54px; transform: rotate(-18deg) scale(.86); }
.nail-three span { background: linear-gradient(150deg, #f6d4df 15%, #fff 16% 23%, #dba1b4 24%); }
.nail-four { top: 128px; left: 84px; transform: rotate(-38deg) scale(.78); }
.nail-four span { background: linear-gradient(155deg, #a64b6d, #f0b1c5); }
.art-badge { position: absolute; right: 3px; bottom: 52px; width: 72px; height: 72px; display: flex; align-items: center; justify-content: center; border-radius: 50%; color: #fff; background: #6b2d45; text-align: center; font-size: 11px; font-weight: 700; line-height: 1.5; letter-spacing: .1em; box-shadow: 0 12px 25px rgba(76,29,47,.23); }
.service-strip { max-width: 1120px; margin: -28px auto 0; position: relative; z-index: 3; display: grid; grid-template-columns: repeat(3, 1fr); border: 1px solid var(--line); border-radius: 20px; background: rgba(255,255,255,.94); box-shadow: var(--shadow-md); }
.service-strip > div { min-height: 92px; display: flex; align-items: center; justify-content: center; gap: 14px; }
.service-strip > div + div { border-left: 1px solid var(--line); }
.service-icon { width: 36px; height: 36px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; color: var(--brand-primary); background: var(--brand-blush); font-size: 16px; }
.service-strip p { display: flex; flex-direction: column; }
.service-strip strong { color: var(--brand-deep); font-size: 13px; }
.service-strip small { margin-top: 4px; color: #a08d95; font-size: 11px; }
.products-section { max-width: 1240px; margin: 0 auto; padding: 92px 24px 40px; }
.section-header { margin-bottom: 34px; display: flex; align-items: flex-end; justify-content: space-between; gap: 24px; }
.section-eyebrow { color: var(--brand-primary); font-size: 10px; font-weight: 800; letter-spacing: .2em; }
.section-header h2 { margin-top: 8px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 36px; font-weight: 500; }
.section-header p { margin-top: 8px; color: #97858e; font-size: 13px; }
.product-count { padding: 8px 13px; border-radius: 999px; color: #8b6876; background: var(--brand-blush); font-size: 12px; }
.products-content { min-height: 300px; }
.product-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 28px 20px; }
.product-card { overflow: hidden; border: 1px solid var(--line); border-radius: 20px; background: var(--surface); box-shadow: 0 5px 18px rgba(82,43,60,.045); transition: transform .3s ease, box-shadow .3s ease; }
.product-card:hover { transform: translateY(-7px); box-shadow: var(--shadow-md); }
.product-link { display: block; color: inherit; }
.product-visual { position: relative; height: 270px; overflow: hidden; background: #f5ebee; }
.product-image, .image-placeholder { width: 100%; height: 100%; }
.product-image { transition: transform .5s ease; }
.product-card:hover .product-image { transform: scale(1.045); }
.image-placeholder { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; color: #c69aae; background: linear-gradient(145deg, #fcf4f7, #eed7df); }
.image-placeholder span { font-family: Georgia, serif; font-size: 11px; letter-spacing: .16em; }
.stock-badge { position: absolute; top: 14px; left: 14px; padding: 6px 10px; border-radius: 999px; color: #8a5367; background: rgba(255,255,255,.88); backdrop-filter: blur(8px); font-size: 10px; font-weight: 700; }
.stock-badge.sold-out { color: #fff; background: rgba(68,52,60,.75); }
.view-detail { position: absolute; right: 14px; bottom: 14px; padding: 9px 13px; border-radius: 999px; color: var(--brand-deep); background: rgba(255,255,255,.9); opacity: 0; transform: translateY(8px); font-size: 11px; font-weight: 700; transition: .25s; }
.product-card:hover .view-detail { opacity: 1; transform: translateY(0); }
.view-detail b { margin-left: 5px; }
.product-info { padding: 18px 18px 13px; }
.product-title-row { display: flex; align-items: flex-start; justify-content: space-between; gap: 10px; }
.product-title-row h3 { overflow: hidden; color: var(--brand-deep); font-size: 15px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.product-title-row span { flex-shrink: 0; color: var(--brand-primary); font-family: Georgia, serif; font-size: 18px; font-weight: 700; }
.product-info p { height: 38px; margin-top: 8px; overflow: hidden; color: #99868e; font-size: 12px; line-height: 1.6; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
.product-actions { padding: 0 18px 18px; }
.product-actions .el-button { width: 100%; }
.empty-state { padding: 80px 0; border: 1px dashed #ead7de; border-radius: 20px; background: rgba(255,255,255,.65); }
.pagination-box { margin-top: 46px; display: flex; justify-content: center; }

@media (max-width: 1050px) {
  .hero { padding: 64px 46px; }
  .hero-art { transform: scale(.88); }
  .product-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .service-strip { margin-right: 24px; margin-left: 24px; }
}

@media (max-width: 780px) {
  .hero { min-height: auto; padding: 58px 24px 110px; grid-template-columns: 1fr; border-radius: 0 0 30px 30px; }
  .hero-art { position: absolute; right: -155px; bottom: -160px; opacity: .5; transform: scale(.7); }
  .hero-copy { z-index: 2; }
  .hero h1 { font-size: 46px; }
  .hero-search { flex-direction: column; }
  .hero-search .el-button { width: 100%; }
  .service-strip { grid-template-columns: 1fr; margin-top: -42px; }
  .service-strip > div { min-height: 72px; justify-content: flex-start; padding-left: 28px; }
  .service-strip > div + div { border-top: 1px solid var(--line); border-left: 0; }
  .products-section { padding-top: 70px; }
  .product-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
  .product-visual { height: 220px; }
}

@media (max-width: 520px) {
  .section-header { align-items: flex-start; flex-direction: column; }
  .product-grid { grid-template-columns: 1fr; }
  .product-visual { height: 330px; }
}
</style>
