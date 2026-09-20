import request from '@/utils/request'

export function getCustomizationOptions() {
  return request({ url: '/api/customization/options', method: 'get' })
}

export function getNailProfiles() {
  return request({ url: '/api/nail-profiles', method: 'get' })
}

export function createNailProfile(data) {
  return request({ url: '/api/nail-profiles', method: 'post', data })
}

export function updateNailProfile(id, data) {
  return request({ url: `/api/nail-profiles/${id}`, method: 'put', data })
}

export function deleteNailProfile(id) {
  return request({ url: `/api/nail-profiles/${id}`, method: 'delete' })
}

export function uploadNailProfileImage(id, formData) {
  return request({
    url: `/api/nail-profiles/${id}/images`,
    method: 'post',
    data: formData,
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

export function uploadReferenceImage(formData) {
  return request({
    url: '/api/customization/reference-images',
    method: 'post',
    data: formData,
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}
