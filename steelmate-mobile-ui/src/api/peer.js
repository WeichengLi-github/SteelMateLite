import request from './request'

export function getPeerList(params) {
  return request({
    url: '/peers',
    method: 'get',
    params
  })
}

export function savePeer(data) {
  return request({
    url: '/peers',
    method: 'post',
    data
  })
}

export function deletePeer(id) {
  return request({
    url: `/peers/${id}`,
    method: 'delete'
  })
}
