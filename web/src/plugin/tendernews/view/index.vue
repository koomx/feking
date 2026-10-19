<template>
  <el-tabs>
    <el-tab-pane label="地图" lazy>
      <NewsMap />
    </el-tab-pane>
    <el-tab-pane label="列表">
    <div class="gva-table-box">
      <div class="gva-btn-list flex-wrap">
        <el-select v-model="siteCode" clearable filterable placeholder="来源网址" class="w-52" @change="reload">
          <el-option v-for="item in sites" :key="item.siteCode" :label="`${item.siteCode} ${item.name}`" :value="item.siteCode" />
        </el-select>
        <el-select v-model="handleStatus" clearable placeholder="处理状态" class="w-36" @change="reload">
          <el-option label="未处理" value="0" />
          <el-option label="投标成功" value="1" />
          <el-option label="放弃投标" value="2" />
        </el-select>
        <el-select v-model="read" clearable placeholder="是否已读" class="w-32" @change="reload">
          <el-option label="未读" value="0" />
          <el-option label="已读" value="1" />
        </el-select>
        <el-select v-model="expired" clearable placeholder="是否过期" class="w-32" @change="reload">
          <el-option label="未过期" value="0" />
          <el-option label="已过期" value="1" />
        </el-select>
        <el-select v-model="needPush" clearable placeholder="是否推送" class="w-32" @change="reload">
          <el-option label="不推送" value="0" />
          <el-option label="要推送" value="1" />
        </el-select>
        <el-button type="primary" @click="reload">查询</el-button>
      </div>
      <el-table :data="list" row-key="newsCode" empty-text="还没有招标新闻">
        <el-table-column label="编号" prop="newsCode" width="110" />
        <el-table-column label="标题" min-width="180">
          <template #default="{ row }">
            <el-button link :style="{ color: row.read ? '#409eff' : '#67c23a' }" @click="openView(row)">{{ row.title }}</el-button>
          </template>
        </el-table-column>
        <el-table-column label="具体网址" min-width="200">
          <template #default="{ row }">
            <a v-if="row.url" :href="row.url" target="_blank" rel="noopener noreferrer" :style="row.expired ? { color: '#f56c6c' } : null">{{ row.url }}</a>
          </template>
        </el-table-column>
        <el-table-column label="来源" min-width="140">
          <template #default="{ row }">
            <a v-if="row.siteUrl" :href="row.siteUrl" target="_blank" rel="noopener noreferrer" :style="row.expired ? { color: '#f56c6c' } : null">{{ row.siteName || row.siteCode }}</a>
            <span v-else>{{ row.siteName || row.siteCode }}</span>
          </template>
        </el-table-column>
        <el-table-column label="地域" prop="regionName" width="120" />
        <el-table-column label="发布日期" width="120">
          <template #default="{ row }">{{ day(row.publishDate) }}</template>
        </el-table-column>
        <el-table-column label="过期日期" width="120">
          <template #default="{ row }">{{ day(row.expireDate) }}</template>
        </el-table-column>
        <el-table-column label="已读" width="80">
          <template #default="{ row }">
            <span :style="{ color: row.read ? '#409eff' : '#67c23a' }">{{ row.read ? '已读' : '未读' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="要推送" width="90">
          <template #default="{ row }">{{ row.needPush === 1 ? '要推送' : '不推送' }}</template>
        </el-table-column>
        <el-table-column label="已推送" width="90">
          <template #default="{ row }">{{ row.pushed === 1 ? '已推送' : '未推送' }}</template>
        </el-table-column>
        <el-table-column label="处理" width="100">
          <template #default="{ row }">{{ handleText(row.handleStatus) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="280">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">修改</el-button>
            <el-button link type="success" @click="handle(row, 1)">投标成功</el-button>
            <el-button link type="warning" @click="handle(row, 2)">放弃投标</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination :current-page="page" :page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="onPage" />
      </div>
    </div>
    </el-tab-pane>

    <el-tab-pane label="新增">
      <div class="gva-form-box">
        <el-form label-width="90px">
          <el-form-item label="标题">
            <el-input v-model="createForm.title" />
          </el-form-item>
          <el-form-item label="具体网址">
            <el-input v-model="createForm.url" />
          </el-form-item>
          <el-form-item label="来源网址">
            <el-select v-model="createForm.siteCode" filterable class="w-full">
              <el-option v-for="item in sites" :key="item.siteCode" :label="`${item.siteCode} ${item.name}`" :value="item.siteCode" />
            </el-select>
          </el-form-item>
          <el-form-item label="发布日期">
            <el-date-picker v-model="createForm.publishDate" type="date" value-format="YYYY-MM-DD" />
          </el-form-item>
          <el-form-item label="过期日期">
            <el-date-picker v-model="createForm.expireDate" type="date" value-format="YYYY-MM-DD" />
          </el-form-item>
          <el-form-item label="是否推送">
            <el-switch v-model="createForm.needPush" :active-value="1" :inactive-value="0" />
          </el-form-item>
          <el-form-item label="正文">
            <el-input v-model="createForm.content" type="textarea" :rows="5" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="create">保存</el-button>
          </el-form-item>
        </el-form>
      </div>
    </el-tab-pane>

    <el-tab-pane label="通知" lazy>
      <div class="gva-table-box">
        <el-checkbox-group v-model="notifyIds">
          <div v-for="item in notifyGroups" :key="item.ID" class="mb-2">
            <el-checkbox :value="item.ID">{{ item.name }}</el-checkbox>
          </div>
        </el-checkbox-group>
        <p v-if="!notifyGroups.length" class="mb-3 text-sm text-gray-500">还没有飞书群，先到飞书插件里添加。</p>
        <el-button type="primary" @click="saveNotifyConfig">保存</el-button>
      </div>
    </el-tab-pane>

    <el-dialog v-model="editVisible" title="修改招标新闻" width="560px">
      <el-form label-width="90px">
        <el-form-item v-if="form.newsCode" label="编号">
          <el-input :model-value="form.newsCode" disabled />
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="具体网址">
          <el-input v-model="form.url" />
        </el-form-item>
        <el-form-item label="来源网址">
          <el-select v-model="form.siteCode" filterable class="w-full">
            <el-option v-for="item in sites" :key="item.siteCode" :label="`${item.siteCode} ${item.name}`" :value="item.siteCode" />
          </el-select>
        </el-form-item>
        <el-form-item label="发布日期">
          <el-date-picker v-model="form.publishDate" type="date" value-format="YYYY-MM-DD" class="w-full" />
        </el-form-item>
        <el-form-item label="过期日期">
          <el-date-picker v-model="form.expireDate" type="date" value-format="YYYY-MM-DD" class="w-full" />
        </el-form-item>
        <el-form-item label="是否推送">
          <el-switch v-model="form.needPush" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-form-item label="正文">
          <el-input v-model="form.content" type="textarea" :rows="5" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" @click="save">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="viewVisible" title="招标新闻" width="640px">
      <p class="mb-2 text-sm text-gray-500">{{ current.newsCode }} · <a v-if="current.siteUrl" :href="current.siteUrl" target="_blank" rel="noopener noreferrer">{{ current.siteName }}</a><span v-else>{{ current.siteName }}</span> · {{ day(current.publishDate) }} 至 {{ day(current.expireDate) }}</p>
      <p v-if="current.url" class="mb-2"><a :href="current.url" target="_blank" rel="noopener noreferrer">{{ current.url }}</a></p>
      <h3 class="mb-3 text-lg">{{ current.title }}</h3>
      <div class="whitespace-pre-wrap">{{ current.content || '无正文' }}</div>
    </el-dialog>
  </el-tabs>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listTender } from '@/plugin/tender/api/tender'
import { createNews, deleteNews, getNews, getNotify, handleNews, listNews, saveNotify, updateNews } from '@/plugin/tendernews/api/news'
import NewsMap from './map.vue'

defineOptions({ name: 'TenderNews' })

const sites = ref([])
const siteCode = ref('')
const handleStatus = ref('')
const read = ref('')
const expired = ref('')
const needPush = ref('')
const list = ref([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const editVisible = ref(false)
const viewVisible = ref(false)
const current = ref({})
const notifyGroups = ref([])
const notifyIds = ref([])
const createForm = reactive({
  title: '',
  url: '',
  siteCode: '',
  publishDate: '',
  expireDate: '',
  needPush: 0,
  content: ''
})
const form = reactive({
  newsCode: '',
  title: '',
  url: '',
  siteCode: '',
  publishDate: '',
  expireDate: '',
  needPush: 0,
  content: ''
})

const day = (value) => (value ? String(value).slice(0, 10) : '')
const handleText = (value) => ({ 0: '未处理', 1: '投标成功', 2: '放弃投标' }[value] || '未处理')

const load = async () => {
  const res = await listNews({
    siteCode: siteCode.value,
    handleStatus: handleStatus.value,
    read: read.value,
    expired: expired.value,
    needPush: needPush.value,
    page: page.value,
    pageSize: pageSize.value
  })
  let rows = res.data?.list || []
  list.value = rows
  total.value = res.data?.total || 0
}

const reload = () => {
  page.value = 1
  load()
}

const resetForm = () => {
  form.newsCode = ''
  form.title = ''
  form.url = ''
  form.siteCode = ''
  form.publishDate = ''
  form.expireDate = ''
  form.needPush = 0
  form.content = ''
}

const create = async () => {
  if (!createForm.title || !createForm.url || !createForm.siteCode || !createForm.publishDate || !createForm.expireDate) {
    ElMessage.warning('请填写标题、具体网址、来源网址和日期')
    return
  }
  const res = await createNews({ ...createForm })
  if (res.code === 0) {
    ElMessage.success('添加成功')
    createForm.title = ''
    createForm.url = ''
    createForm.siteCode = ''
    createForm.publishDate = ''
    createForm.expireDate = ''
    createForm.needPush = 0
    createForm.content = ''
    load()
  }
}

const openEdit = (row) => {
  form.newsCode = row.newsCode
  form.title = row.title
  form.url = row.url
  form.siteCode = row.siteCode
  form.publishDate = day(row.publishDate)
  form.expireDate = day(row.expireDate)
  form.needPush = row.needPush
  form.content = row.content
  editVisible.value = true
}

const openView = async (row) => {
  const res = await getNews({ code: row.newsCode })
  if (res.code === 0) {
    current.value = res.data
    viewVisible.value = true
    load()
  }
}

const save = async () => {
  if (!form.title || !form.url || !form.siteCode || !form.publishDate || !form.expireDate) {
    ElMessage.warning('请填写标题、具体网址、来源网址和日期')
    return
  }
  const payload = { ...form }
  const res = form.newsCode ? await updateNews(payload) : await createNews(payload)
  if (res.code === 0) {
    ElMessage.success(form.newsCode ? '修改成功' : '添加成功')
    editVisible.value = false
    load()
  }
}

const handle = async (row, status) => {
  const text = status === 1 ? '投标成功' : '放弃投标'
  await ElMessageBox.confirm(`把「${row.title}」标为${text}？`, '处理', { type: 'warning' })
  const res = await handleNews({ code: row.newsCode, handleStatus: status })
  if (res.code === 0) {
    ElMessage.success('已处理')
    load()
  }
}

const remove = async (row) => {
  await ElMessageBox.confirm(`删除「${row.title}」？`, '确认删除', { type: 'warning' })
  const res = await deleteNews({ code: row.newsCode })
  if (res.code === 0) {
    ElMessage.success('删除成功')
    load()
  }
}

const onPage = (value) => {
  page.value = value
  load()
}

const loadNotify = async () => {
  const res = await getNotify()
  if (res.code === 0) {
    notifyGroups.value = res.data?.groups || []
    notifyIds.value = res.data?.ids || []
  }
}

const saveNotifyConfig = async () => {
  const res = await saveNotify({ ids: notifyIds.value })
  if (res.code === 0) {
    ElMessage.success('保存成功')
  }
}

onMounted(async () => {
  const res = await listTender({ page: 1, pageSize: 200 })
  sites.value = res.data?.list || []
  await load()
  await loadNotify()
})
</script>
