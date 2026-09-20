import request from '@/utils/request'

export function register(data) {
  return request({ url: '/api/user/register', method: 'post', data })
}

export function login(data) {
  return request({ url: '/api/user/login', method: 'post', data })
}

export function getAllUsers(params) {
  return request({ url: '/api/admin/users', method: 'get', params })
}

export function addUser(data) {
  return request({ url: '/api/admin/users', method: 'post', data })
}

export function updateUser(data) {
  return request({ url: '/api/admin/users', method: 'put', data })
}

export function deleteUser(id) {
  return request({ url: `/api/admin/users/${id}`, method: 'delete' })
}

export function resetPassword(id, data) {
  return request({ url: `/api/admin/users/${id}/reset-password`, method: 'post', data })
}

export function setUserEnable(data) {
  return request({ url: '/api/admin/users/enable', method: 'post', data })
}

export function setUserRole(data) {
  return request({ url: '/api/admin/users/role', method: 'post', data })
}

export function getDashboardStats(params) {
  return request({ url: '/api/admin/dashboard', method: 'get', params })
}
