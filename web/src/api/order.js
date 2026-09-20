import request from '@/utils/request'

export function createOrder(data) {
  return request({ url: '/api/order', method: 'post', data })
}

export function getOrders() {
  return request({ url: '/api/order', method: 'get' })
}

export function getOrderDetail(id) {
  return request({ url: `/api/order/${id}`, method: 'get' })
}

export function cancelOrder(id) {
  return request({ url: `/api/order/${id}/cancel`, method: 'put' })
}

export function getAllOrders(params) {
  return request({ url: '/api/admin/orders', method: 'get', params })
}

export function getAdminOrderDetail(id) {
  return request({ url: `/api/admin/orders/${id}`, method: 'get' })
}

export function updateOrderStatus(id, status) {
  return request({ url: `/api/admin/orders/${id}/status`, method: 'put', data: { status } })
}
