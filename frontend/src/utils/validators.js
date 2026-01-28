/**
 * 表单验证工具
 */

// 手机号验证
export const validatePhone = (phone) => {
    if (!phone) return { valid: false, message: '请输入手机号' }
    const phoneReg = /^1[3-9]\d{9}$/
    if (!phoneReg.test(phone)) {
        return { valid: false, message: '请输入正确的手机号' }
    }
    return { valid: true }
}

// 必填验证
export const required = (value, fieldName = '此字段') => {
    if (value === null || value === undefined || value === '') {
        return { valid: false, message: `${fieldName}不能为空` }
    }
    return { valid: true }
}

// 数字验证
export const validateNumber = (value, options = {}) => {
    const { min, max, fieldName = '数值', allowZero = false } = options

    if (value === null || value === undefined || value === '') {
        return { valid: false, message: `请输入${fieldName}` }
    }

    const num = parseFloat(value)
    if (isNaN(num)) {
        return { valid: false, message: `${fieldName}必须是数字` }
    }

    if (!allowZero && num === 0) {
        return { valid: false, message: `${fieldName}不能为0` }
    }

    if (min !== undefined && num < min) {
        return { valid: false, message: `${fieldName}不能小于${min}` }
    }

    if (max !== undefined && num > max) {
        return { valid: false, message: `${fieldName}不能大于${max}` }
    }

    return { valid: true, value: num }
}

// 金额格式化
export const formatAmount = (amount, decimals = 2) => {
    if (amount === null || amount === undefined) return '0.00'
    return parseFloat(amount).toFixed(decimals)
}

// 金额显示（带万转换）
export const formatAmountDisplay = (amount) => {
    if (!amount) return '¥0'
    if (amount >= 10000) {
        return `¥${(amount / 10000).toFixed(2)}万`
    }
    return `¥${amount.toFixed(2)}`
}

// 批量验证
export const validateForm = (validations) => {
    for (const validation of validations) {
        const result = validation()
        if (!result.valid) {
            return result
        }
    }
    return { valid: true }
}

// 日期格式化
export const formatDate = (dateStr, format = 'datetime') => {
    if (!dateStr) return '-'
    const date = new Date(dateStr)

    if (format === 'date') {
        return date.toLocaleDateString('zh-CN')
    } else if (format === 'time') {
        return date.toLocaleTimeString('zh-CN')
    }
    return date.toLocaleString('zh-CN')
}

// 订单状态映射
export const orderStatusMap = {
    pending: { text: '待确认', type: 'default', tagType: 'default' },
    locked: { text: '已锁货', type: 'primary', tagType: 'primary' },
    shipping: { text: '待发货', type: 'warning', tagType: 'warning' },
    shipped: { text: '已发货', type: 'success', tagType: 'success' },
    partial_paid: { text: '部分收款', type: 'warning', tagType: 'warning' },
    completed: { text: '已完成', type: 'success', tagType: 'success' },
    cancelled: { text: '已取消', type: 'danger', tagType: 'danger' }
}

export const getOrderStatus = (status) => orderStatusMap[status] || { text: status, type: 'info', tagType: 'info' }
