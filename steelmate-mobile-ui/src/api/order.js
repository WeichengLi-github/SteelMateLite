import request from './request'

export function convertQuoteToOrder(quoteId) {
  return request({ url: `/orders/convert/${quoteId}`, method: 'post' })
}

export function confirmShipment(orderId) {
  return request({ url: `/orders/ship/${orderId}`, method: 'post' })
}

export function getOrderList(params) {
  return request({ url: '/orders', method: 'get', params })
}

export function getOrderById(id) {
  return request({ url: `/orders/${id}`, method: 'get' })
}

export function getOrderContract(id) {
  return request({ url: `/orders/${id}/contract`, method: 'get' })
}
