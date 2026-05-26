<template>
  <div class="login-page">
    <div class="left-panel">
      <div class="brand">
        <div class="logo-mark">HR</div>
        <div class="brand-text">
          <h1>人力资源管理系统</h1>
          <p>Human Resource Management System</p>
        </div>
      </div>
      <div class="feature-list">
        <div class="feature-item" v-for="(f, i) in features" :key="i" :style="{ animationDelay: `${i * 0.15}s` }">
          <span class="fi-icon">{{ f.icon }}</span>
          <div>
            <h3>{{ f.title }}</h3>
            <p>{{ f.desc }}</p>
          </div>
        </div>
      </div>
      <div class="footer-text">v1.0 · Powered by Go + Vue 3 + OceanBase</div>
    </div>

    <div class="right-panel">
      <div class="form-card">
        <div class="tab-bar">
          <button :class="{ active: mode === 'login' }" @click="switchMode('login')">登 录</button>
          <button :class="{ active: mode === 'register' }" @click="switchMode('register')">注 册</button>
          <div class="tab-indicator" :style="{ transform: mode === 'login' ? 'translateX(0)' : 'translateX(100%)' }"></div>
        </div>

        <!-- 登录表单 -->
        <form v-if="mode === 'login'" @submit.prevent="handleLogin" class="auth-form">
          <div class="form-field">
            <label>工号</label>
            <input v-model="loginForm.username" type="text" placeholder="请输入工号" required />
          </div>
          <div class="form-field">
            <label>密码</label>
            <input v-model="loginForm.password" type="password" placeholder="请输入密码" required />
          </div>
          <button type="submit" class="btn-primary" :disabled="loading">
            {{ loading ? '正在登录...' : '立即登录' }}
          </button>
        </form>

        <!-- 注册表单 -->
        <form v-else @submit.prevent="handleRegister" class="auth-form">
          <div class="form-field">
            <label>真实姓名 <span class="required">*</span></label>
            <input v-model="regForm.real_name" type="text" placeholder="请输入真实姓名" required />
          </div>
          <div class="form-field">
            <label>邮箱 <span class="required">*</span></label>
            <input v-model="regForm.email" type="email" placeholder="请输入邮箱" required />
          </div>
          <div class="form-field">
            <label>手机号 <span class="required">*</span></label>
            <input v-model="regForm.phone" type="tel" placeholder="请输入手机号" required />
          </div>
          <div class="form-row">
            <div class="form-field">
              <label>密码 <span class="required">*</span></label>
              <input v-model="regForm.password" type="password" placeholder="至少6位" required minlength="6" />
            </div>
            <div class="form-field">
              <label>确认密码 <span class="required">*</span></label>
              <input v-model="regForm.confirmPwd" type="password" placeholder="再次输入密码" required />
            </div>
          </div>
          <button type="submit" class="btn-primary" :disabled="loading">
            {{ loading ? '正在注册...' : '立即注册' }}
          </button>
        </form>

        <div v-if="errorMsg" class="msg error">{{ errorMsg }}</div>
        <div v-if="successMsg" class="msg success">{{ successMsg }}</div>
        <div v-if="registeredNo" class="msg employee-no">
          您的工号: <strong>{{ registeredNo }}</strong>
          <p class="hint">请使用此工号和密码登录</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { login, register } from '@/api/auth'

const router = useRouter()
const authStore = useAuthStore()

const mode = ref<'login' | 'register'>('login')
const loading = ref(false)
const errorMsg = ref('')
const successMsg = ref('')
const registeredNo = ref('')

const features = [
  { icon: '📋', title: '人员生命周期管理', desc: '常驻人员截止日期追踪、项目人员归属管理' },
  { icon: '⏰', title: 'OBG 智能打卡', desc: '打卡地点收集、常用地址管理、自动状态判定' },
  { icon: '📝', title: '日志与周报管理', desc: '每日提交检查、完成情况自动计入KPI考核' },
  { icon: '🔐', title: '三级权限体系', desc: '管理员 / HRBP / 全体员工，数据严格隔离' }
]

const loginForm = reactive({ username: '', password: '' })

const regForm = reactive({
  real_name: '', email: '', phone: '', password: '', confirmPwd: ''
})

function switchMode(m: 'login' | 'register') {
  mode.value = m
  errorMsg.value = ''
  successMsg.value = ''
  registeredNo.value = ''
}

async function handleLogin() {
  loading.value = true
  errorMsg.value = ''
  try {
    const { data } = await login(loginForm)
    authStore.setToken(data.token)
    authStore.setUser(data.user)
    router.push('/dashboard')
  } catch (e: any) {
    errorMsg.value = e.response?.data?.error || '登录失败，请稍后重试'
  } finally {
    loading.value = false
  }
}

async function handleRegister() {
  if (regForm.password !== regForm.confirmPwd) {
    errorMsg.value = '两次输入的密码不一致'
    return
  }
  loading.value = true
  errorMsg.value = ''
  successMsg.value = ''
  registeredNo.value = ''
  try {
    const { data } = await register({
      password: regForm.password,
      real_name: regForm.real_name,
      phone: regForm.phone,
      email: regForm.email
    })
    successMsg.value = data.message
    registeredNo.value = data.employee_no
    loginForm.username = data.employee_no
    loginForm.password = ''
    mode.value = 'login'
  } catch (e: any) {
    errorMsg.value = e.response?.data?.error || '注册失败，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
@import url('https://fonts.googleapis.com/css2?family=DM+Sans:wght@400;500;600;700&display=swap');

.login-page { display: flex; min-height: 100vh; font-family: 'DM Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; }

.left-panel {
  width: 45%; background: linear-gradient(160deg, #0c1220 0%, #162032 40%, #0d3b66 100%);
  display: flex; flex-direction: column; justify-content: center; padding: 4rem; position: relative; overflow: hidden;
}

.left-panel::before {
  content: ''; position: absolute; inset: 0;
  background: radial-gradient(ellipse at 15% 85%, rgba(245, 158, 11, 0.08) 0%, transparent 50%),
              radial-gradient(ellipse at 85% 15%, rgba(14, 116, 144, 0.1) 0%, transparent 50%);
  pointer-events: none;
}

.brand { position: relative; z-index: 1; margin-bottom: 3.5rem; }

.logo-mark {
  width: 56px; height: 56px; background: linear-gradient(135deg, #f59e0b, #d97706);
  border-radius: 14px; display: flex; align-items: center; justify-content: center;
  font-size: 1.25rem; font-weight: 800; color: #0c1220; margin-bottom: 1.5rem;
}

.brand-text h1 { color: #f1f5f9; font-size: 2rem; font-weight: 700; margin: 0 0 0.5rem; }
.brand-text p { color: #64748b; font-size: 0.85rem; letter-spacing: 0.1em; text-transform: uppercase; margin: 0; }

.feature-list { position: relative; z-index: 1; display: flex; flex-direction: column; gap: 1.75rem; }

.feature-item {
  display: flex; gap: 1rem; align-items: flex-start;
  opacity: 0; animation: fadeSlideUp 0.5s ease forwards;
}

@keyframes fadeSlideUp {
  from { opacity: 0; transform: translateY(16px); }
  to   { opacity: 1; transform: translateY(0); }
}

.fi-icon {
  font-size: 1.5rem; width: 44px; height: 44px; background: rgba(255, 255, 255, 0.06);
  border-radius: 10px; display: flex; align-items: center; justify-content: center; flex-shrink: 0;
}

.feature-item h3 { color: #e2e8f0; font-size: 0.95rem; font-weight: 600; margin: 0 0 0.25rem; }
.feature-item p { color: #64748b; font-size: 0.82rem; line-height: 1.5; margin: 0; }

.footer-text { position: absolute; bottom: 2rem; left: 4rem; color: #334155; font-size: 0.75rem; }

.right-panel { flex: 1; display: flex; align-items: center; justify-content: center; background: #f8fafc; padding: 2rem; }
.form-card { width: 100%; max-width: 440px; }

.tab-bar {
  display: flex; position: relative; background: #e2e8f0; border-radius: 10px;
  padding: 4px; margin-bottom: 2rem; overflow: hidden;
}

.tab-bar button {
  flex: 1; padding: 0.7rem; background: none; border: none; cursor: pointer;
  font-size: 0.9rem; font-weight: 600; color: #64748b; position: relative; z-index: 1;
  transition: color 0.3s; font-family: inherit;
}

.tab-bar button.active { color: #0f172a; }

.tab-indicator {
  position: absolute; top: 4px; left: 4px; width: calc(50% - 4px); height: calc(100% - 8px);
  background: #fff; border-radius: 8px; transition: transform 0.35s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06);
}

.auth-form { display: flex; flex-direction: column; gap: 1.15rem; }
.form-row { display: flex; gap: 1rem; }
.form-row .form-field { flex: 1; }
.form-field { display: flex; flex-direction: column; gap: 0.4rem; }
.form-field label { font-size: 0.8rem; font-weight: 600; color: #334155; }
.required { color: #ef4444; }

.form-field input {
  padding: 0.7rem 0.9rem; border: 1.5px solid #e2e8f0; border-radius: 8px;
  font-size: 0.9rem; font-family: inherit; outline: none; background: #fff;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.form-field input:focus { border-color: #f59e0b; box-shadow: 0 0 0 3px rgba(245, 158, 11, 0.12); }
.form-field input::placeholder { color: #94a3b8; }

.btn-primary {
  margin-top: 0.5rem; padding: 0.8rem; background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
  color: #fff; border: none; border-radius: 8px; font-size: 0.95rem; font-weight: 700;
  font-family: inherit; cursor: pointer; letter-spacing: 0.08em; transition: transform 0.15s, box-shadow 0.15s;
}

.btn-primary:hover:not(:disabled) { transform: translateY(-1px); box-shadow: 0 6px 20px rgba(245, 158, 11, 0.3); }
.btn-primary:disabled { opacity: 0.65; cursor: not-allowed; }

.msg { margin-top: 1rem; text-align: center; font-size: 0.85rem; padding: 0.6rem; border-radius: 6px; }
.msg.error { color: #dc2626; background: #fef2f2; }
.msg.success { color: #16a34a; background: #f0fdf4; }

.msg.employee-no {
  background: #fffbeb; border: 1.5px solid #f59e0b; color: #92400e;
  padding: 1rem; margin-top: 1rem; border-radius: 8px;
}

.msg.employee-no strong {
  font-size: 1.4rem; letter-spacing: 0.1em; color: #d97706; display: block; margin-top: 0.4rem;
}

.msg.employee-no .hint { font-size: 0.78rem; color: #b45309; margin: 0.4rem 0 0; }

@media (max-width: 900px) {
  .left-panel { display: none; }
}
</style>
