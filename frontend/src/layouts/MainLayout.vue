<template>
  <div class="app-layout">
    <aside class="sidebar" :class="{ collapsed: sidebarCollapsed }">
      <div class="sidebar-brand" @click="sidebarCollapsed = !sidebarCollapsed">
        <div class="brand-icon">HR</div>
        <span v-show="!sidebarCollapsed" class="brand-name">HR 管理系统</span>
      </div>

      <nav class="sidebar-nav">
        <router-link
          v-for="item in visibleMenus"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          active-class="nav-item--active"
        >
          <span class="nav-icon">{{ item.icon }}</span>
          <span v-show="!sidebarCollapsed" class="nav-label">{{ item.label }}</span>
        </router-link>
      </nav>

      <div class="sidebar-footer">
        <div class="user-brief" v-show="!sidebarCollapsed">
          <div class="avatar">{{ authStore.user?.real_name?.charAt(0) }}</div>
          <div class="user-meta">
            <span class="name">{{ authStore.user?.real_name }}</span>
            <span class="role-tag" :class="authStore.user?.role">{{ roleLabel }}</span>
          </div>
        </div>
        <button class="btn-logout" @click="handleLogout">
          {{ sidebarCollapsed ? '⏻' : '退出登录' }}
        </button>
      </div>
    </aside>

    <main class="main-area">
      <header class="topbar">
        <h2 class="page-title">{{ currentTitle }}</h2>
        <div class="topbar-right">
          <span class="greeting">{{ greeting }}，{{ authStore.user?.real_name }}</span>
        </div>
      </header>
      <section class="content-area">
        <router-view />
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const sidebarCollapsed = ref(false)

const allMenus = [
  { path: '/dashboard', icon: '📊', label: '工作台', roles: ['admin', 'hrbp', 'employee'] },
  { path: '/personnel', icon: '👥', label: '人员管理', roles: ['admin', 'hrbp'] },
  { path: '/attendance', icon: '⏰', label: '考勤管理', roles: ['admin', 'hrbp', 'employee'] },
  { path: '/logs', icon: '📝', label: '日志管理', roles: ['admin', 'hrbp', 'employee'] },
  { path: '/wiki', icon: '📖', label: '知识库', roles: ['admin', 'hrbp', 'employee'] },
  { path: '/admin/users', icon: '⚙️', label: '用户管理', roles: ['admin'] }
]

const visibleMenus = computed(() =>
  allMenus.filter(m => m.roles.includes(authStore.user?.role || ''))
)

const currentTitle = computed(() => {
  const match = allMenus.find(m => route.path.startsWith(m.path))
  return match?.label || '工作台'
})

const roleLabel = computed(() => {
  const map: Record<string, string> = { admin: '管理员', hrbp: 'HRBP', employee: '员工' }
  return map[authStore.user?.role || ''] || '员工'
})

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 12) return '上午好'
  if (h < 18) return '下午好'
  return '晚上好'
})

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
@import url('https://fonts.googleapis.com/css2?family=DM+Sans:wght@400;500;600;700&display=swap');

.app-layout {
  display: flex;
  min-height: 100vh;
  font-family: 'DM Sans', -apple-system, BlinkMacSystemFont, sans-serif;
  background: #f1f5f9;
}

.sidebar {
  width: 240px;
  background: #0f172a;
  display: flex;
  flex-direction: column;
  transition: width 0.3s;
  flex-shrink: 0;
}

.sidebar.collapsed { width: 68px; }

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 1.25rem 1rem;
  cursor: pointer;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.brand-icon {
  width: 36px;
  height: 36px;
  background: linear-gradient(135deg, #f59e0b, #d97706);
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  font-size: 0.85rem;
  color: #0f172a;
  flex-shrink: 0;
}

.brand-name { color: #f1f5f9; font-weight: 700; font-size: 0.95rem; white-space: nowrap; }

.sidebar-nav {
  flex: 1;
  padding: 0.75rem 0.5rem;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.65rem 0.75rem;
  border-radius: 8px;
  color: #94a3b8;
  text-decoration: none;
  font-size: 0.88rem;
  font-weight: 500;
  transition: background 0.2s, color 0.2s;
  white-space: nowrap;
}

.nav-item:hover { background: rgba(255, 255, 255, 0.06); color: #e2e8f0; }
.nav-item--active { background: rgba(245, 158, 11, 0.12) !important; color: #f59e0b !important; }

.nav-icon { font-size: 1.15rem; width: 24px; text-align: center; flex-shrink: 0; }

.sidebar-footer {
  padding: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.user-brief { display: flex; align-items: center; gap: 0.6rem; margin-bottom: 0.75rem; }

.avatar {
  width: 32px; height: 32px; background: #1e3a5f; border-radius: 8px;
  display: flex; align-items: center; justify-content: center;
  color: #f59e0b; font-weight: 700; font-size: 0.85rem; flex-shrink: 0;
}

.user-meta { display: flex; flex-direction: column; gap: 2px; overflow: hidden; }
.name { color: #e2e8f0; font-size: 0.82rem; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

.role-tag { font-size: 0.65rem; padding: 1px 6px; border-radius: 4px; font-weight: 600; width: fit-content; }
.role-tag.admin { background: rgba(239, 68, 68, 0.15); color: #f87171; }
.role-tag.hrbp { background: rgba(59, 130, 246, 0.15); color: #60a5fa; }
.role-tag.employee { background: rgba(34, 197, 94, 0.15); color: #4ade80; }

.btn-logout {
  width: 100%; padding: 0.55rem; background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08); border-radius: 6px;
  color: #94a3b8; cursor: pointer; font-size: 0.8rem; font-family: inherit; transition: background 0.2s, color 0.2s;
}

.btn-logout:hover { background: rgba(239, 68, 68, 0.1); color: #f87171; }

.main-area { flex: 1; display: flex; flex-direction: column; min-width: 0; }

.topbar {
  display: flex; align-items: center; justify-content: space-between;
  padding: 1rem 2rem; background: #fff; border-bottom: 1px solid #e2e8f0;
}

.page-title { font-size: 1.15rem; font-weight: 700; color: #0f172a; margin: 0; }
.greeting { font-size: 0.85rem; color: #64748b; }

.content-area { flex: 1; padding: 1.5rem 2rem; overflow-y: auto; }
</style>
