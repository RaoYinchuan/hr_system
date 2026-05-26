import request from '@/utils/request'

export function login(data: { username: string; password: string }) {
  return request.post('/auth/login', data)
}

export function register(data: {
  password: string
  real_name: string
  phone: string
  email: string
}) {
  return request.post('/auth/register', data)
}

export function getProfile() {
  return request.get('/profile')
}
