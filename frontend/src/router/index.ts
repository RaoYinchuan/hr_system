import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    meta: { requiresAuth: true },
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '工作台', roles: ['admin', 'hrbp', 'employee'] }
      },
      {
        path: 'personnel',
        name: 'PersonnelList',
        component: () => import('@/views/personnel/PersonnelList.vue'),
        meta: { title: '人员管理', roles: ['admin', 'hrbp'] }
      },
      {
        path: 'attendance',
        name: 'Attendance',
        component: () => import('@/views/attendance/AttendanceView.vue'),
        meta: { title: '考勤管理', roles: ['admin', 'hrbp', 'employee'] }
      },
      {
        path: 'logs',
        name: 'Logs',
        component: () => import('@/views/logs/LogView.vue'),
        meta: { title: '日志管理', roles: ['admin', 'hrbp', 'employee'] }
      },
      {
        path: 'admin/users',
        name: 'UserManagement',
        component: () => import('@/views/admin/UserManagement.vue'),
        meta: { title: '用户管理', roles: ['admin'] }
      },
      {
        path: 'wiki',
        name: 'Wiki',
        component: () => import('@/views/wiki/WikiView.vue'),
        meta: { title: '知识库', roles: ['admin', 'hrbp', 'employee'] }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/login'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, _from, next) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth === false) {
    if (authStore.token) {
      next('/dashboard')
    } else {
      next()
    }
    return
  }

  if (!authStore.token) {
    next('/login')
    return
  }

  const allowedRoles = to.meta.roles as string[] | undefined
  if (allowedRoles && !allowedRoles.includes(authStore.user?.role || '')) {
    next('/dashboard')
    return
  }

  next()
})

export default router
