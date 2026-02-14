import request from './request'

export function getCustomerList(params) {
  return request({
    url: '/customers',
    method: 'get',
    params
  })
}

export function saveCustomer(data) {
  return request({
    url: '/customers',
    method: 'post',
    data
  })
}

export function deleteCustomer(id) {
  return request({
    url: `/customers/${id}`,
    method: 'delete'
  })
}

export function searchCustomer(keyword) {
  return request({
    url: '/customers/search',
    method: 'get',
    params: { keyword }
  })
}
