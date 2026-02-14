import request from './request'

export function getTaskList(params) {
  return request({ url: '/stock/check-tasks', method: 'get', params })
}

export function completeTask(taskId, data) {
  return request({ url: `/stock/check-tasks/complete/${taskId}`, method: 'post', data })
}
