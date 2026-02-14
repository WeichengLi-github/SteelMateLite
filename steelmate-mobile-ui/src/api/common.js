import request from './request'
import axios from 'axios'

export function uploadFile(file) {
    const formData = new FormData()
    formData.append('file', file)
    return axios.post('/api/v1/common/upload', formData, {
        headers: {
            'Content-Type': 'multipart/form-data'
        }
    }).then(res => res.data)
}
