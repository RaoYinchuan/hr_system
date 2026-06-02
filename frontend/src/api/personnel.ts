import request from '@/utils/request'

export function getPersonnelList(params?: Record<string, any>) {
  return request.get('/personnel', { params })
}

export function getPersonnelDetail(id: number) {
  return request.get(`/personnel/${id}`)
}

export function createPersonnel(data: Record<string, any>) {
  return request.post('/personnel', data)
}

export function updatePersonnel(id: number, data: Record<string, any>) {
  return request.put(`/personnel/${id}`, data)
}

export function terminatePersonnel(id: number) {
  return request.post(`/personnel/${id}/terminate`)
}
