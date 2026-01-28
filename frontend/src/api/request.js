import axios from 'axios'
import { showToast } from 'vant'

// 创建axios实例
const request = axios.create({
    baseURL: '/api',
    timeout: 10000
})

// 响应拦截器
request.interceptors.response.use(
    response => {
        const { code, data, message } = response.data
        if (code === 200) {
            return data
        } else {
            showToast(message || '请求失败')
            return Promise.reject(new Error(message))
        }
    },
    error => {
        showToast(error.message || '网络错误')
        return Promise.reject(error)
    }
)

export default request
