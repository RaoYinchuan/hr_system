import request from '@/utils/request'

export function bindDingUser(data: {
  user_id: number
  ding_user_id: string
  ding_name?: string
}) {
  return request.post('/dingtalk/bind', data)
}

export function autoBindDingUsers() {
  return request.post('/dingtalk/auto-bind')
}

export function getDingBindings() {
  return request.get('/dingtalk/bindings')
}

export function syncDingAttendance(data: { date_from: string; date_to: string }) {
  return request.post('/dingtalk/sync', data)
}

export function quickSyncDingAttendance() {
  return request.post('/dingtalk/quick-sync')
}

export function testDingConnection() {
  return request.get('/dingtalk/test')
}
