import request from '@/utils/request'

// 获取商品列表
export function getProducts() {
    return request({
        url: '/api/product/',
        method: 'get'
    })
}

// 添加商品（假设管理员功能，实际应添加权限控制）
export function addProduct(data) {
    return request({
        url: '/api/product/',
        method: 'post',
        data
    })
}