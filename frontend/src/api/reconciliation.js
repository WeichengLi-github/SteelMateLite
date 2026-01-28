import request from './request'

// 同行管理
export const getPeers = () => {
    return request.get('/peers')
}

export const createPeer = (data) => {
    return request.post('/peers', data)
}

// 对账系统
export const generateReconciliationLink = (data) => {
    return request.post('/reconciliation/generate', data)
}

export const viewReconciliationDetails = (token) => {
    return request.get(`/reconciliation/view?token=${token}`)
}
