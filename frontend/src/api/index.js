import request from './request'

// 产品管理
export const getProducts = (keyword = '') => {
    return request.get('/products', { params: { keyword } })
}

export const getProductDetail = (id) => {
    return request.get(`/products/${id}`)
}

// 库存管理
export const getInventoryList = (productId = null) => {
    const params = {}
    if (productId) {
        params.product_id = productId
    }
    return request.get('/inventory/list', { params })
}

export const uploadInventory = (formData) => {
    return request.post('/inventory/upload', formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
    })
}

// 报价系统
export const generateQuote = (params) => {
    return request.post('/quote/generate', params)
}

export const confirmQuote = (params) => {
    return request.post('/quote/confirm', params)
}

// 订单管理
export const getOrders = (params) => {
    return request.get('/orders', { params })
}

export const getOrderDetail = (id) => {
    return request.get(`/orders/${id}`)
}

export const cancelOrder = (id) => {
    return request.post(`/orders/${id}/cancel`)
}

export const createPayment = (id, data) => {
    return request.post(`/orders/${id}/payments`, data)
}

export const updateOrderStatus = (id, status) => {
    return request.patch(`/orders/${id}/status`, { status })
}

// 客户管理
export const getCustomers = (keyword = '') => {
    return request.get('/customers', { params: { keyword } })
}

export const createCustomer = (data) => {
    return request.post('/customers', data)
}

// 行情管理
export const createPrice = (data) => {
    return request.post('/market/prices', data)
}

// 合同管理
export const generateContract = (data) => {
    return request.post('/contracts/generate', data)
}

// 对账管理
export const generateReconciliationLink = (data) => {
    return request.post('/reconciliation/generate', data)
}

export const viewReconciliationDetails = (token) => {
    return request.get(`/reconciliation/view?token=${token}`)
}

// 物流管理
export const generateOutboundOrder = (data) => {
    return request.post('/logistics/outbound-order', data)
}

export const generateDispatchNote = (data) => {
    return request.post('/logistics/dispatch-note', data)
}

// 财务管理
export const getUnpaidOrders = () => {
    return request.get('/finance/unpaid-orders')
}

export const getPaymentHistory = (orderId = '') => {
    return request.get('/finance/payment-history', { params: { order_id: orderId } })
}
