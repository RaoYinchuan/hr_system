<template>
  <div class="page-personnel">
    <div class="toolbar">
      <div class="filters">
        <el-select v-model="filters.personnel_type" placeholder="人员类型" clearable style="width: 140px">
          <el-option label="常驻人员" value="resident" />
          <el-option label="项目人员" value="project" />
        </el-select>
        <el-select v-model="filters.employment_status" placeholder="在职状态" clearable style="width: 140px">
          <el-option label="在职" value="active" />
          <el-option label="试用期" value="probation" />
          <el-option label="已离职" value="resigned" />
        </el-select>
        <el-input v-model="filters.keyword" placeholder="搜索姓名/工号" clearable style="width: 200px" @keyup.enter="loadData" />
        <el-button type="primary" @click="loadData">查询</el-button>
      </div>
      <el-button type="warning" @click="openCreateDialog" v-if="authStore.canManagePersonnel">
        + 新增人员
      </el-button>
    </div>

    <el-table :data="tableData" v-loading="loading" stripe style="width: 100%">
      <el-table-column prop="user.real_name" label="姓名" width="100" />
      <el-table-column prop="user.employee_no" label="工号" width="110" />
      <el-table-column label="人员类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.personnel_type === 'resident' ? 'success' : 'warning'" size="small">
            {{ row.personnel_type === 'resident' ? '常驻人员' : '项目人员' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="截止日期/当前项目" min-width="160">
        <template #default="{ row }">
          <span v-if="row.personnel_type === 'resident'">{{ row.contract_end_date?.slice(0, 10) || '未设置' }}</span>
          <span v-else>{{ row.current_project?.name || '未分配' }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="entry_date" label="入职日期" width="120">
        <template #default="{ row }">{{ row.entry_date?.slice(0, 10) }}</template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="statusColor(row.employment_status)" size="small">
            {{ statusLabel(row.employment_status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="160" fixed="right" v-if="authStore.canManagePersonnel">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openEditDialog(row)">编辑</el-button>
          <el-button link type="danger" size="small" @click="handleTerminate(row)"
            v-if="row.employment_status === 'active'">办理离职</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total"
      layout="total, prev, pager, next" style="margin-top: 1rem; justify-content: flex-end;"
      @current-change="loadData" />

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑人员档案' : '新增人员'" width="600px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="员工ID" v-if="!isEdit">
          <el-input v-model.number="form.user_id" placeholder="输入员工ID" />
        </el-form-item>
        <el-form-item label="人员类型">
          <el-radio-group v-model="form.personnel_type">
            <el-radio value="resident">常驻人员</el-radio>
            <el-radio value="project">项目人员</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="截止日期" v-if="form.personnel_type === 'resident'" required>
          <el-date-picker v-model="form.contract_end_date" type="date" value-format="YYYY-MM-DD"
            placeholder="请选择合同截止日期" style="width: 100%" />
        </el-form-item>
        <el-form-item label="当前项目" v-if="form.personnel_type === 'project'" required>
          <el-select v-model="form.current_project_id" placeholder="请选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="入职日期" required>
          <el-date-picker v-model="form.entry_date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="身份证号"><el-input v-model="form.id_card" /></el-form-item>
        <el-form-item label="学历">
          <el-select v-model="form.education" placeholder="请选择" style="width: 100%">
            <el-option label="高中" value="高中" /><el-option label="大专" value="大专" />
            <el-option label="本科" value="本科" /><el-option label="硕士" value="硕士" />
            <el-option label="博士" value="博士" />
          </el-select>
        </el-form-item>
        <el-form-item label="紧急联系人"><el-input v-model="form.emergency_contact" /></el-form-item>
        <el-form-item label="紧急电话"><el-input v-model="form.emergency_phone" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { getPersonnelList, createPersonnel, updatePersonnel, terminatePersonnel } from '@/api/personnel'
import request from '@/utils/request'

const authStore = useAuthStore()
const loading = ref(false)
const tableData = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filters = reactive({ personnel_type: '', employment_status: '', keyword: '' })
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const submitting = ref(false)
const projects = ref<any[]>([])

const form = reactive({
  user_id: 0, personnel_type: 'resident', contract_end_date: '',
  current_project_id: null as number | null, entry_date: '',
  id_card: '', education: '', emergency_contact: '', emergency_phone: ''
})

async function loadData() {
  loading.value = true
  try {
    const { data } = await getPersonnelList({ page: page.value, page_size: pageSize.value, ...filters })
    tableData.value = data.data || []
    total.value = data.total || 0
  } finally { loading.value = false }
}

async function loadProjects() {
  const { data } = await request.get('/projects')
  projects.value = data.data || []
}

function openCreateDialog() {
  isEdit.value = false
  Object.assign(form, { user_id: 0, personnel_type: 'resident', contract_end_date: '', current_project_id: null, entry_date: '', id_card: '', education: '', emergency_contact: '', emergency_phone: '' })
  dialogVisible.value = true
}

function openEditDialog(row: any) {
  isEdit.value = true
  editId.value = row.id
  Object.assign(form, { user_id: row.user_id, personnel_type: row.personnel_type, contract_end_date: row.contract_end_date?.slice(0, 10) || '', current_project_id: row.current_project_id, entry_date: row.entry_date?.slice(0, 10) || '', id_card: row.id_card, education: row.education, emergency_contact: row.emergency_contact, emergency_phone: row.emergency_phone })
  dialogVisible.value = true
}

async function submitForm() {
  if (form.personnel_type === 'resident' && !form.contract_end_date) { ElMessage.warning('常驻人员必须填写截止日期'); return }
  if (form.personnel_type === 'project' && !form.current_project_id) { ElMessage.warning('项目人员必须选择当前项目'); return }
  submitting.value = true
  try {
    if (isEdit.value) { await updatePersonnel(editId.value, form); ElMessage.success('更新成功') }
    else { await createPersonnel(form); ElMessage.success('创建成功') }
    dialogVisible.value = false
    loadData()
  } catch (e: any) { ElMessage.error(e.response?.data?.error || '操作失败') }
  finally { submitting.value = false }
}

async function handleTerminate(row: any) {
  await ElMessageBox.confirm(`确认为 ${row.user?.real_name} 办理离职？`, '确认操作', { type: 'warning' })
  try { await terminatePersonnel(row.id); ElMessage.success('离职手续已办理'); loadData() }
  catch (e: any) { ElMessage.error(e.response?.data?.error || '操作失败') }
}

function statusLabel(s: string) {
  return ({ active: '在职', probation: '试用期', resigned: '已离职', terminated: '已终止' } as any)[s] || s
}

function statusColor(s: string) {
  return ({ active: 'success', probation: 'warning', resigned: 'info', terminated: 'danger' } as any)[s] || ''
}

onMounted(() => { loadData(); loadProjects() })
</script>

<style scoped>
.page-personnel { display: flex; flex-direction: column; gap: 1rem; }
.toolbar {
  display: flex; justify-content: space-between; align-items: center;
  background: #fff; padding: 1rem 1.25rem; border-radius: 10px; box-shadow: 0 1px 3px rgba(0,0,0,0.04);
}
.filters { display: flex; gap: 0.75rem; align-items: center; }
</style>
