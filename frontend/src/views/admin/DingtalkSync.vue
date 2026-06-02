<template>
  <div class="page-dingtalk">
    <!-- 连接状态 -->
    <div class="card">
      <div class="card-header">
        <h3>钉钉考勤对接</h3>
        <div class="header-actions">
          <el-button size="small" @click="testConnection">测试连接</el-button>
          <el-button size="small" type="primary" @click="quickSync" :loading="syncing">一键同步今日考勤</el-button>
        </div>
      </div>
      <div v-if="connStatus" class="conn-status" :class="connStatus.ok ? 'ok' : 'fail'">
        {{ connStatus.message }}
      </div>
      <div v-if="syncMsg" class="sync-msg">
        {{ syncMsg }}
      </div>
    </div>

    <!-- 绑定管理 -->
    <div class="card">
      <div class="card-header">
        <h3>用户绑定管理</h3>
        <div class="header-actions">
          <el-button size="small" type="success" @click="runAutoBind">自动绑定（按手机号）</el-button>
        </div>
      </div>

      <el-table :data="bindings" v-loading="loadingBindings" stripe>
        <el-table-column prop="user.real_name" label="本地姓名" width="120" />
        <el-table-column prop="user.employee_no" label="工号" width="120" />
        <el-table-column prop="ding_user_id" label="钉钉UserID" min-width="200" show-overflow-tooltip />
        <el-table-column prop="ding_name" label="钉钉姓名" width="120" />
        <el-table-column label="状态" width="80">
          <template #default>
            <el-tag type="success" size="small">已绑定</el-tag>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="bindings.length === 0 && !loadingBindings" class="empty-hint">
        暂无绑定记录，请先点击"自动绑定"
      </div>
    </div>

    <!-- 手动绑定 -->
    <div class="card">
      <div class="card-header">
        <h3>手动绑定</h3>
      </div>
      <el-form :model="bindForm" label-width="100px" inline>
        <el-form-item label="本地用户ID">
          <el-input v-model.number="bindForm.user_id" placeholder="输入用户ID" style="width: 120px" />
        </el-form-item>
        <el-form-item label="钉钉UserID">
          <el-input v-model="bindForm.ding_user_id" placeholder="钉钉userId" style="width: 240px" />
        </el-form-item>
        <el-form-item label="钉钉姓名">
          <el-input v-model="bindForm.ding_name" placeholder="可选" style="width: 120px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="submitBind">绑定</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 手动同步 -->
    <div class="card">
      <div class="card-header">
        <h3>手动同步考勤数据</h3>
      </div>
      <el-form inline>
        <el-form-item label="开始时间">
          <el-date-picker v-model="syncRange.date_from" type="datetime" value-format="YYYY-MM-DD HH:mm:ss"
            placeholder="开始时间" style="width: 200px" />
        </el-form-item>
        <el-form-item label="结束时间">
          <el-date-picker v-model="syncRange.date_to" type="datetime" value-format="YYYY-MM-DD HH:mm:ss"
            placeholder="结束时间" style="width: 200px" />
        </el-form-item>
        <el-form-item>
          <el-button type="warning" @click="manualSync" :loading="syncing">拉取并同步</el-button>
        </el-form-item>
      </el-form>
      <div v-if="manualSyncMsg" class="sync-msg">{{ manualSyncMsg }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  testDingConnection,
  autoBindDingUsers,
  getDingBindings,
  bindDingUser,
  syncDingAttendance,
  quickSyncDingAttendance
} from '@/api/dingtalk'

const loadingBindings = ref(false)
const syncing = ref(false)
const bindings = ref<any[]>([])
const connStatus = ref<any>(null)
const syncMsg = ref('')
const manualSyncMsg = ref('')

const bindForm = reactive({
  user_id: 0,
  ding_user_id: '',
  ding_name: ''
})

const syncRange = reactive({
  date_from: '',
  date_to: ''
})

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
    ElMessage.success(data.message)
    loadBindings()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '自动绑定失败')
  }
}

async function submitBind() {
  if (!bindForm.user_id || !bindForm.ding_user_id) {
    ElMessage.warning('请填写用户ID和钉钉UserID')
    return
  }
  try {
    await bindDingUser(bindForm)
    ElMessage.success('绑定成功')
    bindForm.user_id = 0
    bindForm.ding_user_id = ''
    bindForm.ding_name = ''
    loadBindings()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '绑定失败')
  }
}

async function quickSync() {
  syncing.value = true
  syncMsg.value = ''
  try {
    const { data } = await quickSyncDingAttendance()
    const synced = data.synced || 0
    const count = data.count || 0
    syncMsg.value = `已从钉钉拉取 ${count} 人考勤数据，同步 ${synced} 条记录到本地系统。`
    if (synced === 0) {
      syncMsg.value += '（今日数据可能已同步过，不会重复写入）'
    }
    ElMessage.success(syncMsg.value)
  } catch (e: any) {
    syncMsg.value = '同步失败: ' + (e.response?.data?.error || e.message)
    ElMessage.error(syncMsg.value)
  } finally {
    syncing.value = false
  }
}

async function manualSync() {
  if (!syncRange.date_from || !syncRange.date_to) {
    ElMessage.warning('请选择时间范围')
    return
  }
  syncing.value = true
  manualSyncMsg.value = ''
  try {
    const { data } = await syncDingAttendance(syncRange)
    const synced = data.synced || 0
    manualSyncMsg.value = `已同步 ${synced} 条记录到本地系统。`
    ElMessage.success(manualSyncMsg.value)
  } catch (e: any) {
    manualSyncMsg.value = '同步失败: ' + (e.response?.data?.error || e.message)
    ElMessage.error(manualSyncMsg.value)
  } finally {
    syncing.value = false
  }
}

onMounted(loadBindings)
</script>

<style scoped>
.page-dingtalk { display: flex; flex-direction: column; gap: 1rem; }

.card {
  background: #fff; border-radius: 10px; padding: 1.25rem;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
}

.card-header {
  display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;
}

.card-header h3 { font-size: 1rem; font-weight: 700; color: #0f172a; margin: 0; }
.header-actions { display: flex; gap: 0.5rem; }

.conn-status {
  padding: 0.75rem 1rem; border-radius: 6px; font-size: 0.88rem; margin-bottom: 0.5rem;
}

.conn-status.ok { background: #f0fdf4; color: #16a34a; border: 1px solid #bbf7d0; }
.conn-status.fail { background: #fef2f2; color: #dc2626; border: 1px solid #fecaca; }

.sync-msg {
  padding: 0.75rem 1rem; border-radius: 6px; font-size: 0.88rem;
  background: #eff6ff; color: #2563eb; border: 1px solid #bfdbfe;
}

.empty-hint { text-align: center; padding: 2rem; color: #94a3b8; }
</style>
