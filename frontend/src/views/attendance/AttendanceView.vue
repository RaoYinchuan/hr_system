<template>
  <div class="page-attendance">
    <!-- 第一栏：钉钉对接 -->
    <div class="card dingtalk-bar">
      <div class="dingtalk-bar-inner">
        <div class="dingtalk-title">钉钉考勤对接</div>
        <div class="dingtalk-actions">
          <el-button size="small" @click="testConnection">测试连接</el-button>
          <el-button size="small" type="success" @click="runAutoBind">自动绑定</el-button>
          <el-button size="small" type="primary" @click="quickSync" :loading="syncing">同步今日考勤</el-button>
          <el-button size="small" text type="primary" @click="showBindings = true">查看绑定 ({{ bindings.length }})</el-button>
        </div>
      </div>
      <div v-if="connStatus" class="conn-status" :class="connStatus.ok ? 'ok' : 'fail'">{{ connStatus.message }}</div>
      <div v-if="syncMsg" class="sync-msg">{{ syncMsg }}</div>
    </div>

    <!-- 第二栏：汇总卡片（独立一行） -->
    <div class="card" v-if="authStore.canManagePersonnel && summary">
      <div class="summary-cards">
        <div class="sc-item">
          <span class="sc-num">{{ summary.total }}</span>
          <span class="sc-label">应打卡</span>
        </div>
        <div class="sc-item sc-green">
          <span class="sc-num">{{ summary.checked_in }}</span>
          <span class="sc-label">已打卡</span>
        </div>
        <div class="sc-item sc-red">
          <span class="sc-num">{{ summary.unchecked }}</span>
          <span class="sc-label">未打卡</span>
        </div>
        <div class="sc-item sc-orange">
          <span class="sc-num">{{ summary.late }}</span>
          <span class="sc-label">迟到</span>
        </div>
      </div>
    </div>

    <!-- 第三栏：筛选 + 打卡记录 -->
    <div class="card" v-if="statusFilter !== 'unchecked'">
      <div class="filters">
        <el-date-picker v-model="dateFilter" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" @change="onFilterChange" />
        <el-select v-model="statusFilter" placeholder="筛选" clearable @change="onFilterChange" style="width: 130px">
          <el-option label="全部记录" value="" />
          <el-option label="正常" value="normal" />
          <el-option label="迟到(超15min)" value="late" />
          <el-option label="早退" value="early_leave" />
          <el-option label="未打卡" value="unchecked" />
        </el-select>
        <el-button type="primary" @click="onFilterChange">查询</el-button>
      </div>
      <el-table :data="records" v-loading="loading" stripe style="margin-top: 1rem;">
        <el-table-column prop="user.real_name" label="姓名" width="100" v-if="authStore.canManagePersonnel" />
        <el-table-column label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="row.check_type === 'in' ? 'success' : 'info'" size="small">
              {{ row.check_type === 'in' ? '签到' : '签退' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="打卡时间" width="180">
          <template #default="{ row }">{{ row.check_time?.replace('T', ' ').slice(0, 19) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'normal' ? 'success' : 'danger'" size="small">
              {{ ({ normal: '正常', late: '迟到', early_leave: '早退' } as Record<string, string>)[row.status] || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="打卡地点" min-width="200">
          <template #default="{ row }">{{ row.location?.name || row.address || '--' }}</template>
        </el-table-column>
        <el-table-column prop="remark" label="来源" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.remark === '钉钉同步'" type="warning" size="small">钉钉</el-tag>
            <el-tag v-else size="small">系统</el-tag>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 未打卡员工表格 -->
    <div class="card" v-else>
      <div class="filters">
        <el-date-picker v-model="dateFilter" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" @change="onFilterChange" />
        <el-select v-model="statusFilter" placeholder="筛选" clearable @change="onFilterChange" style="width: 130px">
          <el-option label="全部记录" value="" />
          <el-option label="正常" value="normal" />
          <el-option label="迟到" value="late" />
          <el-option label="早退" value="early_leave" />
          <el-option label="未打卡" value="unchecked" />
        </el-select>
        <el-button type="primary" @click="onFilterChange">查询</el-button>
      </div>
      <el-table :data="uncheckedList" v-loading="loading" stripe style="margin-top: 1rem;">
        <el-table-column prop="real_name" label="姓名" width="120" />
        <el-table-column prop="employee_no" label="工号" width="120" />
        <el-table-column prop="phone" label="手机号" width="140" />
        <el-table-column label="部门" width="140">
          <template #default="{ row }">{{ row.department?.name || '未分配' }}</template>
        </el-table-column>
        <el-table-column label="状态">
          <template #default>
            <el-tag type="danger" size="small">未打卡</el-tag>
          </template>
        </el-table-column>
      </el-table>
      <div v-if="uncheckedList.length === 0 && !loading" class="empty-hint">今日所有员工均已打卡</div>
    </div>

    <!-- 绑定管理弹窗 -->
    <el-dialog v-model="showBindings" title="钉钉用户绑定" width="700px">
      <div style="margin-bottom: 1rem;">
        <el-button size="small" type="success" @click="runAutoBind">自动绑定（按手机号）</el-button>
      </div>
      <el-table :data="bindings" v-loading="loadingBindings" stripe size="small">
        <el-table-column prop="user.real_name" label="本地姓名" width="100" />
        <el-table-column prop="user.employee_no" label="工号" width="100" />
        <el-table-column prop="user.phone" label="手机号" width="130" />
        <el-table-column prop="ding_user_id" label="钉钉UserID" min-width="180" show-overflow-tooltip />
        <el-table-column label="绑定时间" width="170">
          <template #default="{ row }">{{ row.created_at?.replace('T', ' ').slice(0, 19) }}</template>
        </el-table-column>
      </el-table>
      <div v-if="bindings.length === 0 && !loadingBindings" class="empty-hint">暂无绑定记录</div>
      <div v-if="autoBindResult" class="debug-box">
        <pre>{{ JSON.stringify(autoBindResult, null, 2) }}</pre>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { getAttendanceList, getAttendanceSummary, getUncheckedEmployees } from '@/api/attendance'
import {
  testDingConnection,
  autoBindDingUsers,
  getDingBindings,
  quickSyncDingAttendance
} from '@/api/dingtalk'

const authStore = useAuthStore()
const loading = ref(false)
const syncing = ref(false)
const loadingBindings = ref(false)

const records = ref<any[]>([])
const uncheckedList = ref<any[]>([])
const bindings = ref<any[]>([])
const summary = ref<any>(null)
const connStatus = ref<any>(null)
const syncMsg = ref('')
const autoBindResult = ref<any>(null)

const dateFilter = ref('')
const statusFilter = ref('')
const showBindings = ref(false)

// ========== 钉钉 ==========

async function testConnection() {
  try {
    const { data } = await testDingConnection()
    connStatus.value = { ok: data.status === '连接成功', message: data.message }
  } catch (e: any) {
    connStatus.value = { ok: false, message: e.response?.data?.error || '连接失败' }
  }
}

async function loadBindings() {
  loadingBindings.value = true
  try {
    const { data } = await getDingBindings()
    bindings.value = data.data || []
  } finally {
    loadingBindings.value = false
  }
}

async function runAutoBind() {
  try {
    const { data } = await autoBindDingUsers()
    autoBindResult.value = data
    ElMessage.success(data.message)
    loadBindings()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '自动绑定失败')
  }
}

async function quickSync() {
  syncing.value = true
  syncMsg.value = ''
  try {
    const { data } = await quickSyncDingAttendance()
    const synced = data.synced || 0
    const count = data.count || 0
    syncMsg.value = `已从钉钉拉取 ${count} 人考勤数据，同步 ${synced} 条记录。`
    if (synced === 0) syncMsg.value += '（今日数据可能已同步过）'
    ElMessage.success(syncMsg.value)
    loadRecords()
    loadSummary()
  } catch (e: any) {
    syncMsg.value = '同步失败: ' + (e.response?.data?.error || e.message)
    ElMessage.error(syncMsg.value)
  } finally {
    syncing.value = false
  }
}

// ========== 考勤 ==========

async function loadRecords() {
  loading.value = true
  try {
    const params: Record<string, any> = {}
    if (dateFilter.value) params.date = dateFilter.value
    if (statusFilter.value && statusFilter.value !== 'unchecked') params.status = statusFilter.value
    const { data } = await getAttendanceList(params)
    records.value = data.data || []
  } finally {
    loading.value = false
  }
}

async function loadUnchecked() {
  loading.value = true
  try {
    const { data } = await getUncheckedEmployees()
    uncheckedList.value = data.data || []
  } finally {
    loading.value = false
  }
}

async function loadSummary() {
  if (!authStore.canManagePersonnel) return
  try {
    const { data } = await getAttendanceSummary()
    summary.value = data.data
  } catch (e) { console.error(e) }
}

async function onFilterChange() {
  if (statusFilter.value === 'unchecked') {
    uncheckedList.value = []
    loadUnchecked()
  } else {
    records.value = []
    loadRecords()
  }
  loadSummary()
}

onMounted(() => {
  loadRecords()
  loadSummary()
  loadBindings()
})
</script>

<style scoped>
.page-attendance {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.card {
  background: #fff;
  border-radius: 10px;
  padding: 1.25rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}

/* ===== 钉钉对接栏 ===== */
.dingtalk-bar {
  background: linear-gradient(135deg, #fff 0%, #f0f9ff 100%);
  border: 1px solid #e0f2fe;
}

.dingtalk-bar-inner {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.dingtalk-title {
  font-size: 0.95rem;
  font-weight: 700;
  color: #0f172a;
}

.dingtalk-actions {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.conn-status {
  padding: 0.5rem 0.75rem;
  border-radius: 6px;
  font-size: 0.82rem;
  margin-top: 0.75rem;
}

.conn-status.ok {
  background: #f0fdf4;
  color: #16a34a;
  border: 1px solid #bbf7d0;
}

.conn-status.fail {
  background: #fef2f2;
  color: #dc2626;
  border: 1px solid #fecaca;
}

.sync-msg {
  padding: 0.5rem 0.75rem;
  border-radius: 6px;
  font-size: 0.82rem;
  margin-top: 0.5rem;
  background: #eff6ff;
  color: #2563eb;
  border: 1px solid #bfdbfe;
}

/* ===== 汇总卡片 ===== */
.summary-cards {
  display: flex;
  gap: 0.6rem;
}

.sc-item {
  flex: 1;
  text-align: center;
  padding: 2rem 0.5rem;
  background: #f8fafc;
  border-radius: 8px;
  border: 1px solid #e2e8f0;
}

.sc-num {
  display: block;
  font-size: 1.8rem;
  font-weight: 700;
  color: #0f172a;
}

.sc-label {
  font-size: 0.9rem;
  color: #64748b;
  display: block;
  margin-top: 5.5px;
}

.sc-green .sc-num { color: #16a34a; }
.sc-red .sc-num { color: #ef4444; }
.sc-orange .sc-num { color: #f59e0b; }

/* ===== 筛选栏 ===== */
.filters {
  display: flex;
  gap: 0.75rem;
  align-items: center;
}

/* ===== 通用 ===== */
.empty-hint {
  text-align: center;
  padding: 2rem;
  color: #94a3b8;
}

.debug-box {
  margin-top: 1rem;
  padding: 1rem;
  background: #fffbeb;
  border: 1px solid #fbbf24;
  border-radius: 8px;
}

.debug-box pre {
  font-size: 0.75rem;
  background: #fef3c7;
  padding: 0.75rem;
  border-radius: 6px;
  max-height: 200px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
}

@media (max-width: 900px) {
  .dingtalk-bar-inner {
    flex-direction: column;
    gap: 0.75rem;
    align-items: flex-start;
  }
}
</style>
