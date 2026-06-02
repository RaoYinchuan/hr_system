import request from '@/utils/request'

export function submitLog(data: { log_date: string; log_type: string; content: string }) {
  return request.post('/logs', data)
}

export function getLogList(params?: Record<string, any>) {
  return request.get('/logs', { params })
}

export function reviewLog(id: number, data: { review_status: string; review_comment?: string }) {
  return request.put(`/logs/${id}/review`, data)
}

export function checkSubmission(date?: string) {
  return request.get('/logs/submission-check', { params: { date } })
}

export function generateKPI(month: string) {
  return request.post('/kpi/generate', null, { params: { month } })
}

export function getKPIList(params?: Record<string, any>) {
  return request.get('/kpi', { params })
}
