import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import {
  getCart as getCartApi,
  addToCart as addToCartApi,
  updateCartItem as updateCartItemApi,
  removeFromCart as removeFromCartApi,
  clearCart as clearCartApi
} from '@/api/cart'

export const useCartStore = defineStore('cart', () => {
  const items = ref([])

  const totalCount = computed(() => items.value.reduce((sum, item) => sum + item.quantity, 0))
  const totalPrice = computed(() => items.value.reduce((sum, item) => sum + item.price * item.quantity, 0))

  async function fetchCart() {
    const res = await getCartApi()
    if (res.code === 0) {
      items.value = res.data?.items || []
    }
  }

  async function addToCart(productId, quantity = 1, customization = {}) {
    const res = await addToCartApi({ product_id: productId, quantity, ...customization })
    if (res.code === 0) {
      await fetchCart()
    }
    return res
  }

  async function updateQuantity(cartId, quantity) {
    const res = await updateCartItemApi(cartId, { quantity })
    if (res.code === 0) {
      await fetchCart()
    }
    return res
  }

  async function removeItem(cartId) {
    const res = await removeFromCartApi(cartId)
    if (res.code === 0) {
      await fetchCart()
    }
    return res
  }

  async function clearCart() {
    const res = await clearCartApi()
    if (res.code === 0) {
      items.value = []
    }
    return res
  }

  return { items, totalCount, totalPrice, fetchCart, addToCart, updateQuantity, removeItem, clearCart }
})
