import request from './request'

export function stockIn(data) {
  return request({
    url: '/stock/in',
    method: 'post',
    data
  })
}

export function getStockBatches(params) {
  return request({
    url: '/stock/batches',
    method: 'get',
    params
  })
}

export function getStockSummary() {
  return request({
    url: '/stock/summary',
    method: 'get'
  })
}

export const getBatches = getStockBatches
