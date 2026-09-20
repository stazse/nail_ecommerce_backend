import request from '@/utils/request'

export function getProducts(params) {
  return request({ url: '/api/product', method: 'get', params })
}

export function getProduct(id) {
  return request({ url: `/api/product/${id}`, method: 'get' })
}

export function searchProducts(keyword, params = {}) {
  return request({ url: '/api/product/search', method: 'get', params: { ...params, keyword } })
}

export function getAdminProducts(params) {
  return request({ url: '/api/admin/products', method: 'get', params })
}

export function addProduct(data) {
  return request({
    url: '/api/admin/products',
    method: 'post',
    data,
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

export function updateProduct(data) {
  return request({
    url: '/api/admin/products',
    method: 'put',
    data,
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

export function deleteProduct(id) {
  return request({ url: `/api/admin/products/${id}`, method: 'delete' })
}

export function toggleProductStatus(id) {
  return request({ url: `/api/admin/products/${id}/status`, method: 'post' })
}
