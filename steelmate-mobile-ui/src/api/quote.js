import request from './request'

export function getQuoteList(params) {
  return request({ url: '/quotes', method: 'get', params })
}

export function getQuoteById(id) {
  return request({ url: `/quotes/${id}`, method: 'get' })
}

export function getQuotePdf(id) {
  return request({ url: `/quotes/${id}/pdf`, method: 'get' })
}

export function saveQuote(data) {
  return request({ url: '/quotes', method: 'post', data })
}

export function calculatePrice(data) {
  return request({ url: '/quotes/calculate', method: 'post', data })
}
