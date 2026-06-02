import request from '@/utils/request'

export function checkIn(data: {
  check_type: 'in' | 'out'
  location_id?: number
  latitude?: number
  longitude?: number
  address?: string
  remark?: string
}) {
  return request.post('/attendance/check-in', data)
}

export function getAttendanceList(params?: Record<string, any>) {
  return request.get('/attendance', { params })
}

export function getAttendanceSummary() {
  return request.get('/attendance/summary')
}

export function getUncheckedEmployees() {
  return request.get('/attendance/unchecked')
}

export function getLocations() {
  return request.get('/attendance/locations')
}

export function createLocation(data: Record<string, any>) {
  return request.post('/attendance/locations', data)
}
