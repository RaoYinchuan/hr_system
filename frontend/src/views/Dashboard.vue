<template>
  <div class="dashboard">
    <div class="stats-row">
      <div class="stat-card" v-for="(s, i) in stats" :key="i" :style="{ animationDelay: `${i * 0.08}s` }">
        <div class="stat-icon">{{ s.icon }}</div>
        <div class="stat-body">
          <span class="stat-value">{{ s.value }}</span>
          <span class="stat-label">{{ s.label }}</span>
        </div>
      </div>
    </div>

    <div class="grid-2col">
      <div class="card" v-if="authStore.user?.role !== 'admin'">
        <h3 class="card-title">今日考勤</h3>
        <div class="checkin-actions" v-if="!hasCheckedIn">
          <button class="btn-checkin" @click="doCheckIn('in')">签 到</button>
          <button class="btn-checkout" @click="doCheckIn('out')">签 退</button>
        </div>
        <div v-else class="checked-status">
          <span class="check-badge">✓ 今日已完成打卡</span>
        </div>
        <p v-if="checkMsg" class="check-msg">{{ checkMsg }}</p>
      </div>

      <div class="card" v-if="authStore.user?.role !== 'admin'">
        <h3 class="card-title">今日日志</h3>
        <form @submit.prevent="submitTodayLog" class="log-form">
          <textarea v-model="todayLogContent" placeholder="请填写今日工作内容..." rows="5"></textarea>
          <button type="submit" class="btn-submit-log">提交日志</button>
        </form>
        <p v-if="logMsg" class="log-msg">{{ logMsg }}</p>
      </div>
    </div>

    <!-- 管理员/HRBP 专用 -->
    <div class="grid-2col" v-if="authStore.canManagePersonnel">
      <!-- 考勤汇总 -->
      <div class="card">
        <h3 class="card-title">今日考勤情况</h3>
        <div class="attendance-overview" v-if="attendanceSummary">
          <div class="ao-item">
            <span class="ao-num">{{ attendanceSummary.total }}</span>
            <span class="ao-label">应打卡</span>
          </div>
          <div class="ao-item ao-green">
            <span class="ao-num">{{ attendanceSummary.checked_in }}</span>
            <span class="ao-label">已打卡</span>
          </div>
          <div class="ao-item ao-red">
            <span class="ao-num">{{ attendanceSummary.unchecked }}</span>
            <span class="ao-label">未打卡</span>
          </div>
          <div class="ao-item ao-orange">
            <span class="ao-num">{{ attendanceSummary.late }}</span>
            <span class="ao-label">迟到</span>
          </div>
        </div>
        <button class="btn-secondary" @click="loadAttendanceSummary">刷新</button>
      </div>

      <!-- 日志提交检查 -->
      <div class="card">
        <h3 class="card-title">日志提交情况检查 (今日)</h3>
        <div v-if="submissionData" class="submission-summary">
          <span>应提交: <strong>{{ submissionData.total }}</strong></span>
          <span>已提交: <strong class="text-green">{{ submissionData.submitted }}</strong></span>
          <span>未提交: <strong class="text-red">{{ submissionData.not_submitted }}</strong></span>
        </div>
        <button class="btn-secondary" @click="loadSubmission">刷新检查</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { checkIn, getAttendanceSummary } from '@/api/attendance'
import { submitLog, checkSubmission } from '@/api/log'

const authStore = useAuthStore()

const stats = ref([
  { icon: '👥', label: '在职人员', value: '--' },
  { icon: '📋', label: '今日日志提交率', value: '--%' },
  { icon: '⏰', label: '今日出勤率', value: '--%' },
  { icon: '📊', label: '本月KPI均分', value: '--' }
])

const hasCheckedIn = ref(false)
const checkMsg = ref('')
const todayLogContent = ref('')
const logMsg = ref('')
const submissionData = ref<any>(null)
const attendanceSummary = ref<any>(null)

async function doCheckIn(type: 'in' | 'out') {
  try {
    const { data } = await checkIn({ check_type: type })
    checkMsg.value = data.message
    hasCheckedIn.value = true
  } catch (e: any) {
    checkMsg.value = e.response?.data?.error || '打卡失败'
  }
}

async function submitTodayLog() {
  if (!todayLogContent.value.trim()) return
  try {
    const today = new Date().toISOString().slice(0, 10)
    const { data } = await submitLog({ log_date: today, log_type: 'daily', content: todayLogContent.value })
    logMsg.value = data.message
  } catch (e: any) {
    logMsg.value = e.response?.data?.error || '提交失败'
  }
}

async function loadSubmission() {
  try {
    const { data } = await checkSubmission()
    submissionData.value = data
  } catch (e) {
    console.error(e)
  }
}

async function loadAttendanceSummary() {
  try {
    const { data } = await getAttendanceSummary()
    attendanceSummary.value = data.data
    if (data.data.total > 0) {
      stats.value[0].value = String(data.data.total)
      const checkRate = Math.round(data.data.checked_in / data.data.total * 100)
      stats.value[2].value = checkRate + '%'
    }
  } catch (e) {
    console.error(e)
  }
}

onMounted(() => {
  if (authStore.canManagePersonnel) {
    loadSubmission()
    loadAttendanceSummary()
  }
})
</script>

<style scoped>
.dashboard { display: flex; flex-direction: column; gap: 1.5rem; }

.stats-row { display: grid; grid-template-columns: repeat(4, 1fr); gap: 1rem; }

.stat-card {
  background: #fff; border-radius: 12px; padding: 1.25rem; display: flex; align-items: center; gap: 1rem;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04); opacity: 0; animation: fadeUp 0.4s ease forwards;
}

@keyframes fadeUp {
  from { opacity: 0; transform: translateY(12px); }
  to   { opacity: 1; transform: translateY(0); }
}

.stat-icon { font-size: 2rem; }
.stat-value { font-size: 1.6rem; font-weight: 700; color: #0f172a; display: block; }
.stat-label { font-size: 0.78rem; color: #64748b; }

.grid-2col { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }

.card { background: #fff; border-radius: 12px; padding: 1.5rem; box-shadow: 0 1px 3px rgba(0,0,0,0.04); }
.card-title { font-size: 1rem; font-weight: 700; color: #0f172a; margin: 0 0 1rem; }

.checkin-actions { display: flex; gap: 0.75rem; }

.btn-checkin, .btn-checkout, .btn-submit-log, .btn-secondary {
  padding: 0.65rem 1.5rem; border: none; border-radius: 8px; font-weight: 600;
  cursor: pointer; font-family: inherit; font-size: 0.88rem; transition: transform 0.15s;
}

.btn-checkin { background: #f59e0b; color: #fff; }
.btn-checkout { background: #0f172a; color: #fff; }
.btn-submit-log { background: #f59e0b; color: #fff; width: 100%; margin-top: 0.5rem; }
.btn-secondary { background: #e2e8f0; color: #334155; margin-top: 0.75rem; }

.checked-status { padding: 1rem; }
.check-badge { color: #16a34a; font-weight: 600; }
.check-msg, .log-msg { margin-top: 0.5rem; font-size: 0.82rem; color: #64748b; }

.log-form textarea {
  width: 100%; border: 1.5px solid #e2e8f0; border-radius: 8px; padding: 0.75rem;
  font-family: inherit; font-size: 0.88rem; resize: vertical; outline: none; box-sizing: border-box;
}

.log-form textarea:focus { border-color: #f59e0b; }

.submission-summary { display: flex; gap: 2rem; font-size: 0.9rem; color: #334155; margin-bottom: 0.5rem; }
.text-green { color: #16a34a; }
.text-red { color: #ef4444; }

/* 考勤汇总样式 */
.attendance-overview {
  display: flex; gap: 1rem; margin-bottom: 0.75rem;
}

.ao-item {
  flex: 1; text-align: center; padding: 1rem 0.5rem;
  background: #f8fafc; border-radius: 10px; border: 1px solid #e2e8f0;
}

.ao-num { display: block; font-size: 1.8rem; font-weight: 700; color: #0f172a; }
.ao-label { font-size: 0.78rem; color: #64748b; margin-top: 0.25rem; display: block; }

.ao-green .ao-num { color: #16a34a; }
.ao-red .ao-num { color: #ef4444; }
.ao-orange .ao-num { color: #f59e0b; }

@media (max-width: 900px) {
  .stats-row { grid-template-columns: repeat(2, 1fr); }
  .grid-2col { grid-template-columns: 1fr; }
  .attendance-overview { flex-wrap: wrap; }
}
</style>
