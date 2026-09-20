<template>
  <div class="product-list">
    <!-- 导航栏 -->
    <nav class="navbar">
      <div class="nav-container">
        <!-- 左侧 Logo -->
        <h1 class="logo">优优我思</h1>
        
        <!-- 中间搜索框 -->
        <div class="search-box">
          <select class="search-category">
            <option>宝贝</option>
          </select>
          <input type="text" class="search-input" placeholder="搜索商品" />
          <button class="search-btn">搜索</button>
        </div>
        
        <!-- 右侧登录注册 -->
        <div class="nav-links">
          <router-link to="/login">登录</router-link>
          <router-link to="/register">注册</router-link>
          <router-link to="/admin/login">管理员</router-link>
        </div>
      </div>
    </nav>

    <!-- 商品列表 -->
    <h2>商品列表</h2>
    <div class="products">
      <div v-for="product in products" :key="product.id" class="product-card">
        <h3>{{ product.name }}</h3>
        <p>{{ product.description }}</p>
        <p class="price">¥{{ product.price }}</p>
        <p>库存: {{ product.stock }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getProducts } from '../api/product'

const products = ref([])

onMounted(async () => {
  try {
    products.value = await getProducts()
  } catch (error) {
    console.error('获取商品列表失败:', error)
  }
})
</script>

<style scoped>
.navbar {
  background-color: transparent;
  padding: 15px 0;
  margin-bottom: 20px;
  border-bottom: 1px solid #eee;
}

.nav-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.logo {
  margin: 0;
  font-size: 2em;
  font-weight: bold;
  color: #ff69b4;
}

.search-box {
  display: flex;
  flex: 1;
  max-width: 600px;
  margin: 0 30px;
}

.search-category {
  padding: 8px 12px;
  border: 1px solid #000;
  border-radius: 4px 0 0 4px;
  background-color: #f3f3f3;
  color: #666;
  border-right: none;
}

.search-input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #000;
  border-left: none;
  border-right: none;
}

.search-btn {
  padding: 8px 24px;
  background-color: #ff4400;
  color: white;
  border: 1px solid #000;
  border-radius: 0 4px 4px 0;
  cursor: pointer;
  border-left: none;
}

.search-btn:hover {
  background-color: #ff6600;
}

.nav-links {
  display: flex;
  gap: 20px;
}

.nav-links a {
  color: #333;
  text-decoration: none;
  font-size: 14px;
}

.nav-links a:hover {
  text-decoration: underline;
}

.product-list {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.products {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.product-card {
  border: 1px solid #ddd;
  padding: 20px;
  border-radius: 8px;
}

.price {
  color: #e74c3c;
  font-size: 1.2em;
  font-weight: bold;
}
</style>