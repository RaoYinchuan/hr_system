<template>
  <div class="page-users">
    <div class="toolbar">
      <div class="filters">
        <el-input v-model="keyword" placeholder="搜索姓名/用户名/工号" clearable style="width: 240px" @keyup.enter="loadUsers" />
        <el-select v-model="roleFilter" placeholder="角色筛选" clearable @change="loadUsers" style="width: 130px">
          <el-option label="管理员" value="admin" /><el-option label="HRBP" value="hrbp" /><el-option label="员工" value="employee" />
        </el-select>
        <el-button type="primary" @click="loadUsers">查询</el-button>
      </div>
    </div>

    <div class="card">
      <el-table :data="users" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="real_name" label="姓名" width="100" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="employee_no" label="工号" width="110" />
        <el-table-column prop="phone" label="手机号" width="130" />
        <el-table-column label="部门" width="120">
          <template #default="{ row }">{{ row.department?.name || '未分配' }}</template>
        </el-table-column>
        <el-table-column label="角色" width="110">
          <template #default="{ row }">
            <el-tag :type="{ admin: 'danger', hrbp: '', employee: 'success' }[row.role] as any" size="small">
              {{ { admin: '管理员', hrbp: 'HRBP', employee: '员工' }[row.role] }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-select v-model="row.role" size="small" style="width: 90px" @change="changeRole(row)">
              <el-option label="管理员" value="admin" /><el-option label="HRBP" value="hrbp" /><el-option label="员工" value="employee" />
            </el-select>
            <el-button link :type="row.status === 1 ? 'danger' : 'success'" size="small" @click="toggleStatus(row)">
              {{ row.status === 1 ? '禁用' : '启用' }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import request from '@/utils/request'

const loading = ref(false)
const users = ref<any[]>([])
const keyword = ref('')
const roleFilter = ref('')

async function loadUsers() {
  loading.value = true
  try {
    const params: Record<string, any> = {}
    if (keyword.value) params.keyword = keyword.value
    if (roleFilter.value) params.role = roleFilter.value
    const { data } = await request.get('/users', { params })
    users.value = data.data || []
  } finally { loading.value = false }
}

async function changeRole(user: any) {
  try { await request.put(`/users/${user.id}/role`, { role: user.role }); ElMessage.success('角色已更新') }
  catch { ElMessage.error('更新失败'); loadUsers() }
}

async function toggleStatus(user: any) {
  const newStatus = user.status === 1 ? 0 : 1
  try { await request.put(`/users/${user.id}/status`, { status: newStatus }); user.status = newStatus; ElMessage.success('状态已更新') }
  catch { ElMessage.error('更新失败') }
}

onMounted(loadUsers)
</script>

<style scoped>
.page-users { display: flex; flex-direction: column; gap: 1rem; }
.toolbar { display: flex; justify-content: space-between; align-items: center; background: #fff; padding: 1rem 1.25rem; border-radius: 10px; box-shadow: 0 1px 3px rgba(0,0,0,0.04); }
.filters { display: flex; gap: 0.75rem; }
.card { background: #fff; border-radius: 10px; padding: 1.25rem; box-shadow: 0 1px 3px rgba(0,0,0,0.04); }
</style>
