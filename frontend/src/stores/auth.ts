import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

interface UserInfo {
  id: number
  username: string
  real_name: string
  role: 'admin' | 'hrbp' | 'employee'
  email: string
  phone: string
  employee_no: string
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('hr_token') || '')
  const user = ref<UserInfo | null>(
    JSON.parse(localStorage.getItem('hr_user') || 'null')
  )

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const isHRBP = computed(() => user.value?.role === 'hrbp')
  const canManagePersonnel = computed(() =>
    ['admin', 'hrbp'].includes(user.value?.role || '')
  )

  function setToken(t: string) {
    token.value = t
    localStorage.setItem('hr_token', t)
  }

  function setUser(u: UserInfo) {
    user.value = u
    localStorage.setItem('hr_user', JSON.stringify(u))
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('hr_token')
    localStorage.removeItem('hr_user')
  }

  return { token, user, isLoggedIn, isAdmin, isHRBP, canManagePersonnel, setToken, setUser, logout }
})
