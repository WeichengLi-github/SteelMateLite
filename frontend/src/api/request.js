import axios from 'axios'
import { showToast } from 'vant'

// 创建axios实例
const request = axios.create({
    baseURL: '/api',
    timeout: 180000 // 180秒超时，AI解析图片+二次校验需要较长时间
})

// 响应拦截器
request.interceptors.response.use(
    response => {
        const responseData = response.data

        // 兼容两种返回格式：
        // 1. 标准格式：{ code: 200, data: {...}, message: '' }
        // 2. 直接返回数据格式：{ vendors: [...] } 或 { prices: [...] }
        if (responseData && typeof responseData.code !== 'undefined') {
            // 标准格式
            if (responseData.code === 200) {
                return responseData.data
            } else {
                showToast(responseData.message || '请求失败')
                return Promise.reject(new Error(responseData.message))
            }
        } else {
            // 直接返回数据格式 - 直接透传
            return responseData
        }
    },
    error => {
        showToast(error.message || '网络错误')
        return Promise.reject(error)
    }
)

export default request
