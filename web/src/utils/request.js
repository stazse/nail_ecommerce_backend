import axios from 'axios'

// 创建 axios 实例
const service = axios.create({
  baseURL: '/',
  timeout: 5000
})

// 请求拦截器
service.interceptors.request.use(
  config => {
    // 在发送请求之前做些什么，比如添加 token
    return config
  },
  error => {
    // 处理请求错误
    console.error('Request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  response => {
    // 对响应数据做些什么
    return response.data
  },
  error => {
    // 处理响应错误
    console.error('Response error:', error)
    return Promise.reject(error)
  }
)

export default service