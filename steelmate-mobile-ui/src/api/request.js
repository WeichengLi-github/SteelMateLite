import axios from 'axios'
import { showToast, showFailToast } from 'vant'

const request = axios.create({
  baseURL: '/api/v1',
  timeout: 10000
})

// 请求拦截
request.interceptors.request.use(config => {
  return config
}, error => {
  return Promise.reject(error)
})

// 响应拦截
request.interceptors.response.use(response => {
  const res = response.data
  // 对接后端的 Result<T> 结构
  if (res.code !== 200) {
    showFailToast(res.message || '系统错误')
    return Promise.reject(new Error(res.message || 'Error'))
  }
  return res.data
}, error => {
  showFailToast('网络连接失败')
  return Promise.reject(error)
})

export default request
