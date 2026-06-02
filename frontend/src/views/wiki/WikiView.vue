<template>
  <div class="page-wiki">
    <!-- 工具栏 -->
    <div class="card toolbar-card">
      <div class="toolbar-left">
        <el-input v-model="docURL" placeholder="粘贴语雀文档链接" clearable style="width: 450px;">
          <template #prepend>语雀地址</template>
        </el-input>
        <el-button type="primary" @click="fetchSingle" :loading="loading">获取文档</el-button>
        <el-button @click="showBatch = true" v-if="authStore.canManagePersonnel">批量获取</el-button>
      </div>
    </div>

    <!-- 文档内容 -->
    <div class="card" v-if="currentDoc">
      <div class="doc-header">
        <h2 class="doc-title">{{ currentDoc.title }}</h2>
        <div class="doc-meta">
          <el-tag size="small" type="info">{{ currentDoc.method === 'html_fetch' ? 'HTML抓取' : 'API' }}</el-tag>
          <span class="doc-url">{{ currentDoc.url }}</span>
        </div>
      </div>
      <div class="doc-content" v-loading="loading">
        <div class="doc-body" v-html="formatBody(currentDoc.body)"></div>
      </div>
    </div>

    <!-- 空状态 -->
    <div class="card empty-card" v-if="!currentDoc && !loading">
      <div class="empty-icon">📖</div>
      <h3>语雀文档查看</h3>
      <p>粘贴语雀文档链接，即可在系统内查看内容</p>
    </div>

    <!-- 错误提示 -->
    <div class="card error-card" v-if="errorMsg">
      <div class="error-msg">{{ errorMsg }}</div>
    </div>

    <!-- 批量获取弹窗 -->
    <el-dialog v-model="showBatch" title="批量获取语雀文档" width="650px">
      <el-input v-model="batchText" type="textarea" :rows="8" placeholder="每行一个语雀文档链接&#10;https://yuque.antfin.com/user/book/doc1&#10;https://yuque.antfin.com/user/book/doc2" />
      <div v-if="batchResults.length > 0" class="batch-results">
        <div class="br-item" v-for="(item, i) in batchResults" :key="i" @click="loadBatchItem(item)">
          <span class="br-title">{{ item.title || '未知' }}</span>
          <span class="br-count" v-if="item.word_count">{{ item.word_count }} 字</span>
          <span class="br-error" v-if="item.error">{{ item.error }}</span>
        </div>
      </div>
      <template #footer>
        <el-button @click="showBatch = false">关闭</el-button>
        <el-button type="primary" @click="fetchBatch" :loading="batchLoading">获取全部</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { getYuqueDoc, batchGetYuqueDocs } from '../../api/yuque'

const authStore = useAuthStore()
const loading = ref(false)
const batchLoading = ref(false)
const docURL = ref('')
const currentDoc = ref<any>(null)
const errorMsg = ref('')
const showBatch = ref(false)
const batchText = ref('')
const batchResults = ref<any[]>([])

async function fetchSingle() {
  if (!docURL.value.trim()) {
    ElMessage.warning('请输入语雀文档链接')
    return
  }
  loading.value = true
  errorMsg.value = ''
  currentDoc.value = null
  try {
    const { data } = await getYuqueDoc(docURL.value.trim())
    currentDoc.value = data.data
    if (!currentDoc.value.title) {
      currentDoc.value.title = '未命名文档'
    }
  } catch (e: any) {
    errorMsg.value = e.response?.data?.error || '获取失败'
  } finally {
    loading.value = false
  }
}

async function fetchBatch() {
  const urls = batchText.value.split('\n').map(s => s.trim()).filter(s => s.startsWith('http'))
  if (urls.length === 0) {
    ElMessage.warning('请输入至少一个有效链接')
    return
  }
  batchLoading.value = true
  try {
    const { data } = await batchGetYuqueDocs(urls)
    batchResults.value = data.data || []
    ElMessage.success(`已获取 ${batchResults.value.length} 个文档`)
  } catch (e: any) {
    ElMessage.error('批量获取失败')
  } finally {
    batchLoading.value = false
  }
}

function loadBatchItem(item: any) {
  if (item.error) return
  currentDoc.value = item
  docURL.value = item.url || ''
  showBatch.value = false
}

function formatBody(body: string): string {
  if (!body) return '<p style="color:#94a3b8">暂无内容</p>'

  // 如果是纯文本，用段落包裹
  if (!body.includes('<') && !body.includes('&lt;')) {
    return body.split('\n').filter(s => s.trim()).map(s => `<p>${s}</p>`).join('')
  }

  // 解码 Unicode 转义字符（如 \u003c -> <）
  let html = body
  if (body.includes('\\u')) {
    try {
      html = JSON.parse('"' + body.replace(/"/g, '\\"') + '"')
    } catch (e) {
      // 如果解码失败，直接使用原内容
    }
  }

  // 清理语雀特有的标签
  html = html.replace(/<!doctype[^>]*>/g, '')
  html = html.replace(/<meta[^>]*>/g, '')
  html = html.replace(/data-lake-id="[^"]*"/g, '')
  html = html.replace(/fid="[^"]*"/g, '')
  html = html.replace(/list="[^"]*"/g, '')
  html = html.replace(/<span[^>]*>(.*?)<\/span>/g, '$1') // 简化 span
  html = html.replace(/lake-fontsize-\d+/g, '')

  return html
}
</script>

<style scoped>
@import url('https://fonts.googleapis.com/css2?family=Noto+Serif+SC:wght@400;600&family=DM+Sans:wght@400;500&display=swap');

.page-wiki {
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

/* 工具栏 */
.toolbar-card {
  display: flex;
  align-items: center;
}

.toolbar-left {
  display: flex;
  gap: 0.75rem;
  align-items: center;
}

/* 文档头部 */
.doc-header {
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #f1f5f9;
}

.doc-title {
  font-family: 'Noto Serif SC', serif;
  font-size: 1.5rem;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 0.5rem;
  line-height: 1.4;
}

.doc-meta {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.doc-url {
  font-size: 0.75rem;
  color: #94a3b8;
  word-break: break-all;
}

/* 文档内容 */
.doc-content {
  min-height: 200px;
}

.doc-body {
  font-family: 'DM Sans', 'Noto Serif SC', -apple-system, sans-serif;
  font-size: 0.95rem;
  line-height: 1.8;
  color: #334155;
}

.doc-body :deep(p) {
  margin: 0 0 0.8rem;
}

.doc-body :deep(h1),
.doc-body :deep(h2),
.doc-body :deep(h3) {
  color: #0f172a;
  margin: 1.5rem 0 0.5rem;
}

.doc-body :deep(h1) { font-size: 1.4rem; }
.doc-body :deep(h2) { font-size: 1.2rem; }
.doc-body :deep(h3) { font-size: 1.05rem; }

.doc-body :deep(ul),
.doc-body :deep(ol) {
  padding-left: 1.5rem;
  margin-bottom: 0.8rem;
}

.doc-body :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 1rem 0;
}

.doc-body :deep(td),
.doc-body :deep(th) {
  border: 1px solid #e2e8f0;
  padding: 0.5rem 0.75rem;
  font-size: 0.88rem;
}

.doc-body :deep(th) {
  background: #f8fafc;
  font-weight: 600;
}

.doc-body :deep(code) {
  background: #f1f5f9;
  padding: 0.15rem 0.4rem;
  border-radius: 4px;
  font-size: 0.85rem;
}

.doc-body :deep(blockquote) {
  border-left: 3px solid #f59e0b;
  padding-left: 1rem;
  margin: 0.8rem 0;
  color: #64748b;
}

/* 空状态 */
.empty-card {
  text-align: center;
  padding: 4rem 2rem;
}

.empty-icon {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.empty-card h3 {
  font-size: 1.1rem;
  color: #0f172a;
  margin: 0 0 0.5rem;
}

.empty-card p {
  color: #94a3b8;
  font-size: 0.88rem;
}

/* 错误 */
.error-card {
  background: #fef2f2;
  border: 1px solid #fecaca;
}

.error-msg {
  color: #dc2626;
  font-size: 0.88rem;
}

/* 批量结果 */
.batch-results {
  margin-top: 1rem;
  max-height: 300px;
  overflow-y: auto;
}

.br-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.6rem 0.75rem;
  border-bottom: 1px solid #f1f5f9;
  cursor: pointer;
  transition: background 0.2s;
}

.br-item:hover {
  background: #f8fafc;
}

.br-title {
  font-size: 0.88rem;
  color: #0f172a;
  font-weight: 500;
}

.br-count {
  font-size: 0.75rem;
  color: #94a3b8;
}

.br-error {
  font-size: 0.75rem;
  color: #ef4444;
}
</style>
