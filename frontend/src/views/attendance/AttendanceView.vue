<template>
  <div class="page-attendance">
    <div class="toolbar">
      <div class="filters">
        <el-date-picker v-model="dateFilter" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" @change="onFilterChange" />
        <el-select v-model="statusFilter" placeholder="筛选" clearable @change="onFilterChange" style="width: 130px">
          <el-option label="全部打卡记录" value="" />
          <el-option label="正常" value="normal" />
          <el-option label="迟到" value="late" />
          <el-option label="早退" value="early_leave" />
          <el-option label="未打卡" value="unchecked" />
        </el-select>
        <el-button type="primary" @click="onFilterChange">查询</el-button>
      </div>
      <div class="actions">
        <el-button type="warning" @click="doCheckIn('in')">签 到</el-button>
        <el-button @click="doCheckIn('out')">签 退</el-button>
      </div>
    </div>

    <!-- 考勤汇总卡片 -->
    <div class="summary-bar" v-if="authStore.canManagePersonnel && summary">
      <div class="sb-item">应打卡 <strong>{{ summary.total }}</strong></div>
      <div class="sb-item sb-green">已打卡 <strong>{{ summary.checked_in }}</strong></div>
      <div class="sb-item sb-red">未打卡 <strong>{{ summary.unchecked }}</strong></div>
      <div class="sb-item sb-orange">迟到 <strong>{{ summary.late }}</strong></div>
    </div>

    <!-- 管理员：打卡地点管理 -->
    <div class="card" v-if="authStore.isAdmin">
      <div class="card-header">
        <h3>打卡地点管理</h3>
        <el-button size="small" type="primary" @click="showLocationDialog = true">新增地点</el-button>
      </div>
      <el-table :data="locations" size="small" stripe>
        <el-table-column prop="name" label="地点名称" />
        <el-table-column prop="address" label="地址" />
        <el-table-column prop="radius" label="有效范围" width="100">
          <template #default="{ row }">{{ row.radius }}米</template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 正常打卡记录表格 -->
    <div class="card" v-if="statusFilter !== 'unchecked'">
      <h3 class="card-title">{{ statusFilter === 'late' ? '迟到记录' : statusFilter === 'early_leave' ? '早退记录' : statusFilter === 'normal' ? '正常打卡记录' : '打卡记录' }}</h3>
      <el-table :data="records" v-loading="loading" stripe>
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
        <el-table-column prop="location.name" label="打卡地点" />
      </el-table>
    </div>

    <!-- 未打卡员工列表 -->
    <div class="card" v-else>
      <h3 class="card-title">今日未打卡员工</h3>
      <el-table :data="uncheckedList" v-loading="loading" stripe>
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
      <div v-if="uncheckedList.length === 0 && !loading" class="empty-hint">
        今日所有员工均已打卡
      </div>
    </div>

    <el-dialog v-model="showLocationDialog" title="新增打卡地点" width="450px">
      <el-form :model="locForm" label-width="80px">
        <el-form-item label="地点名称"><el-input v-model="locForm.name" /></el-form-item>
        <el-form-item label="详细地址"><el-input v-model="locForm.address" /></el-form-item>
        <el-form-item label="纬度"><el-input v-model.number="locForm.latitude" type="number" /></el-form-item>
        <el-form-item label="经度"><el-input v-model.number="locForm.longitude" type="number" /></el-form-item>
        <el-form-item label="范围(米)"><el-input v-model.number="locForm.radius" type="number" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showLocationDialog = false">取消</el-button>
        <el-button type="primary" @click="submitLocation">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { checkIn, getAttendanceList, getAttendanceSummary, getUncheckedEmployees, getLocations, createLocation } from '@/api/attendance'

const authStore = useAuthStore()
const loading = ref(false)
const records = ref<any[]>([])
const uncheckedList = ref<any[]>([])
const locations = ref<any[]>([])
const summary = ref<any>(null)
const dateFilter = ref('')
const statusFilter = ref('')
const showLocationDialog = ref(false)
const locForm = reactive({ name: '', address: '', latitude: 0, longitude: 0, radius: 500 })

async function loadRecords() {
  loading.value = true
  try {
    const params: Record<string, any> = {}
    if (dateFilter.value) params.date = dateFilter.value
    if (statusFilter.value && statusFilter.value !== 'unchecked') params.status = statusFilter.value
    const { data } = await getAttendanceList(params)
    records.value = data.data || []
  } finally { loading.value = false }
}

async function loadUnchecked() {
  loading.value = true
  try {
    const { data } = await getUncheckedEmployees()
    uncheckedList.value = data.data || []
  } finally { loading.value = false }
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

async function loadLocations() {
  const { data } = await getLocations()
  locations.value = data.data || []
}

async function doCheckIn(type: 'in' | 'out') {
  try {
    const { data } = await checkIn({ check_type: type })
    ElMessage.success(data.message)
    loadRecords()
    loadSummary()
  } catch (e: any) { ElMessage.error(e.response?.data?.error || '打卡失败') }
}

async function submitLocation() {
  try {
    await createLocation(locForm)
    ElMessage.success('打卡地点创建成功')
    showLocationDialog.value = false
    loadLocations()
  } catch (e: any) { ElMessage.error(e.response?.data?.error || '创建失败') }
}

onMounted(() => {
  loadRecords()
  loadSummary()
  if (authStore.isAdmin) loadLocations()
})
</script>

<style scoped>
.page-attendance { display: flex; flex-direction: column; gap: 1rem; }

.toolbar {
  display: flex; justify-content: space-between; align-items: center;
  background: #fff; padding: 1rem 1.25rem; border-radius: 10px; box-shadow: 0 1px 3px rgba(0,0,0,0.04);
}

.filters { display: flex; gap: 0.75rem; align-items: center; }
.actions { display: flex; gap: 0.5rem; }

.summary-bar {
  display: flex; gap: 1rem; background: #fff; padding: 1rem 1.25rem;
  border-radius: 10px; box-shadow: 0 1px 3px rgba(0,0,0,0.04);
}

.sb-item {
  flex: 1; text-align: center; padding: 0.75rem; background: #f8fafc;
  border-radius: 8px; font-size: 0.88rem; color: #334155;
}

.sb-item strong { display: block; font-size: 1.5rem; margin-top: 0.25rem; color: #0f172a; }
.sb-green strong { color: #16a34a; }
.sb-red strong { color: #ef4444; }
.sb-orange strong { color: #f59e0b; }

.card { background: #fff; border-radius: 10px; padding: 1.25rem; box-shadow: 0 1px 3px rgba(0,0,0,0.04); }
.card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
.card-header h3, .card-title { font-size: 1rem; font-weight: 700; color: #0f172a; margin: 0 0 1rem; }

.empty-hint { text-align: center; padding: 2rem; color: #94a3b8; font-size: 0.9rem; }
</style>
