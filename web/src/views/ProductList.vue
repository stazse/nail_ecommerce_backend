<template>
  <div class="product-list-page">
    <section class="hero">
      <div class="hero-content">
        <h1>优优我思</h1>
        <p>发现你的专属美甲，定义指尖的优雅</p>
        <el-input
          v-model="searchKeyword"
          placeholder="搜索心仪的美甲款式..."
          size="large"
          clearable
          class="hero-search"
          @keyup.enter="doSearch"
        >
          <template #suffix>
            <el-button type="primary" :icon="Search" circle @click="doSearch" />
          </template>
        </el-input>
      </div>
    </section>

    <section class="products-section">
      <div class="section-header">
        <h2>全部商品</h2>
        <el-radio-group v-model="statusFilter" @change="loadProducts" size="small">
          <el-radio-button value="all">全部</el-radio-button>
          <el-radio-button value="active">上架中</el-radio-button>
        </el-radio-group>
      </div>

      <div v-if="products.length === 0" class="empty-state">
        <el-empty description="暂无商品" />
      </div>

      <div v-else class="product-grid">
        <el-card
          v-for="product in products"
          :key="product.ID"
          class="product-card"
          shadow="hover"
          :body-style="{ padding: '0' }"
        >
          <router-link :to="`/product/${product.ID}`" class="product-link">
            <el-image
              :src="product.ImageURL || 'https://via.placeholder.com/300x300?text=NO+IMAGE'"
              fit="cover"
              class="product-image"
              lazy
            >
              <template #error>
                <div class="image-placeholder">
                  <el-icon :size="48"><PictureFilled /></el-icon>
                </div>
              </template>
            </el-image>
            <div class="product-info">
              <h3 class="product-name">{{ product.Name }}</h3>
              <p class="product-desc">{{ product.Description || '暂无描述' }}</p>
              <div class="product-meta">
                <span class="product-price">¥{{ product.Price.toFixed(2) }}</span>
                <el-tag :type="product.Stock > 10 ? 'success' : 'danger'" size="small">
                  库存 {{ product.Stock }}
                </el-tag>
              </div>
            </div>
          </router-link>
          <div class="product-actions">
            <el-button
              type="primary"
              :disabled="product.Stock <= 0"
              @click="handleAddToCart(product)"
              style="width: 100%"
            >
              <el-icon><ShoppingCart /></el-icon>
              {{ product.Stock > 0 ? '加入购物车' : '已售罄' }}
            </el-button>
          </div>
        </el-card>
      </div>

      <div class="pagination-box" v-if="total > pageSize">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="prev, pager, next"
          @current-change="loadProducts"
        />
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, ShoppingCart, PictureFilled } from '@element-plus/icons-vue'
import { getProducts, searchProducts } from '@/api/product'
import { useCartStore } from '@/store/models/cart'
import { useUserStore } from '@/store/models/user'

const route = useRoute()
const cartStore = useCartStore()
const userStore = useUserStore()

const products = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(12)
const statusFilter = ref('active')
const searchKeyword = ref(route.query.keyword || '')

watch(() => route.query.keyword, (val) => {
  searchKeyword.value = val || ''
  if (val) {
    doKeywordSearch(val)
  } else {
    loadProducts()
  }
})

onMounted(async () => {
  if (searchKeyword.value) {
    doKeywordSearch(searchKeyword.value)
  } else {
    loadProducts()
  }
})

async function loadProducts() {
  const res = await getProducts({ page: page.value, size: pageSize.value, status: statusFilter.value })
  if (res.code === 0) {
    products.value = res.data?.list || []
    total.value = res.data?.total || 0
  }
}

async function doKeywordSearch(keyword) {
  const res = await searchProducts(keyword)
  if (res.code === 0) {
    products.value = res.data?.list || []
    total.value = res.data?.total || 0
  }
}

function doSearch() {
  if (searchKeyword.value.trim()) {
    doKeywordSearch(searchKeyword.value.trim())
  } else {
    loadProducts()
  }
}

async function handleAddToCart(product) {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('请先登录')
    return
  }
  const res = await cartStore.addToCart(product.ID, 1)
  if (res?.code === 0) {
    ElMessage.success(`"${product.Name}" 已加入购物车`)
  }
}
</script>

<style scoped>
.product-list-page {
  max-width: 1200px;
  margin: 0 auto;
}

.hero {
  background: linear-gradient(135deg, #ffb6d9 0%, #ff69b4 50%, #e85d9a 100%);
  padding: 60px 20px;
  text-align: center;
  border-radius: 0 0 24px 24px;
  margin-bottom: 32px;
}

.hero-content h1 {
  font-size: 42px;
  color: #fff;
  margin-bottom: 12px;
  text-shadow: 0 2px 4px rgba(0,0,0,0.15);
}

.hero-content p {
  font-size: 18px;
  color: rgba(255,255,255,0.9);
  margin-bottom: 32px;
}

.hero-search {
  max-width: 480px;
  margin: 0 auto;
}

.hero-search :deep(.el-input__wrapper) {
  border-radius: 24px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.15);
}

.products-section {
  padding: 0 20px 40px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.section-header h2 {
  font-size: 22px;
  color: #333;
}

.product-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 20px;
}

.product-card {
  border-radius: 12px;
  overflow: hidden;
  transition: transform 0.2s, box-shadow 0.2s;
}

.product-card:hover {
  transform: translateY(-4px);
}

.product-link {
  color: inherit;
  text-decoration: none;
  display: block;
}

.product-image {
  width: 100%;
  height: 260px;
}

.image-placeholder {
  width: 100%;
  height: 260px;
  background: #f5f7fa;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #ccc;
}

.product-info {
  padding: 16px;
}

.product-name {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #303133;
}

.product-desc {
  font-size: 13px;
  color: #909399;
  margin-bottom: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.product-price {
  font-size: 20px;
  font-weight: bold;
  color: #e74c3c;
}

.product-actions {
  padding: 0 16px 16px;
}

.pagination-box {
  display: flex;
  justify-content: center;
  margin-top: 32px;
}

.empty-state {
  padding: 80px 0;
}
</style>
