import request from './request'

export function getProductList(params) {
  return request({
    url: '/products',
    method: 'get',
    params
  })
}

export function saveProduct(data) {
  return request({
    url: '/products',
    method: 'post',
    data
  })
}

export function deleteProduct(id) {
  return request({
    url: `/products/${id}`,
    method: 'delete'
  })
}

export function searchProduct(keyword) {
  return request({
    url: '/products/search',
    method: 'get',
    params: { keyword }
  })
}
