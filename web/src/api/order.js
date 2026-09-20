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

export function getAllOrders() {
  return request({ url: '/api/admin/orders', method: 'get' })
}
