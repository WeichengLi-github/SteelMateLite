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

export const batchCreatePrices = (data) => {
    return request.post('/market/prices/batch', data)
}

export const getMarketPrices = (productId, date = '', productName = '') => {
    const params = { product_id: productId }
    if (date) params.date = date
    if (productName) params.product_name = productName
    return request.get('/market/prices', { params })
}

export const getPriceTrend = (productId, days = 30, vendorId = '', priceType = '') => {
    const params = { product_id: productId, days }
    if (vendorId) params.vendor_id = vendorId
    if (priceType) params.price_type = priceType
    return request.get('/market/prices/trend', { params })
}

export const getPriceCompare = (productId) => {
    return request.get('/market/prices/compare', { params: { product_id: productId } })
}

export const parsePriceImage = (imageBase64) => {
    return request.post('/market/prices/parse-image', { image_base64: imageBase64 })
}

// 供应商管理
export const getVendors = () => {
    return request.get('/vendors')
}

export const createVendor = (data) => {
    return request.post('/vendors', data)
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

// 货源聚合 API（新增）
export const getSourceList = (productId) => {
    return request.get('/source/list', { params: { product_id: productId } })
}

// 供应商报价单管理（新增）
export const getVendorSheets = () => {
    return request.get('/vendor-sheets')
}

export const uploadVendorSheet = (data) => {
    return request.post('/vendor-sheets/upload', data)
}

export const getVendorSheetItems = (sheetId) => {
    return request.get(`/vendor-sheets/${sheetId}/items`)
}

export const updateVendorItem = (itemId, data) => {
    return request.patch(`/vendor-sheets/items/${itemId}`, data)
}

// 产品管理（增删改）
export const createProduct = (data) => {
    return request.post('/products', data)
}

export const updateProduct = (id, data) => {
    return request.patch(`/products/${id}`, data)
}

export const deleteProduct = (id) => {
    return request.delete(`/products/${id}`)
}

export const clearProducts = (force = false) => {
    return request.delete('/products', { params: { force } })
}
