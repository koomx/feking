<template>
  <div class="gva-form-box">
    <el-tabs>
      <el-tab-pane label="状态">
        <div class="text-sm leading-8">
          <div>下载总数：{{ total }}</div>
          <div>今天下载：{{ today }}</div>
        </div>
      </el-tab-pane>
      <el-tab-pane label="查询">
        <div class="mb-3 max-w-3xl">
          <div class="flex items-center gap-2 mb-3">
            <el-radio v-model="query.mode" value="url">URL</el-radio>
            <el-input v-model="query.url" clearable placeholder="页面地址" class="flex-1" :disabled="query.mode !== 'url'" @keyup.enter="search" />
          </div>
          <div class="border border-gray-300 p-3" :class="query.mode === 'filter' ? '' : 'opacity-50'">
            <div class="flex items-center gap-2 mb-3">
              <el-radio v-model="query.mode" value="filter">过滤条件</el-radio>
            </div>
            <div class="flex gap-2 items-center flex-wrap">
              <el-input v-model="query.title" clearable placeholder="标题" class="!w-52" :disabled="query.mode !== 'filter'" @keyup.enter="search" />
              <el-select v-model="query.processed" class="!w-28" :disabled="query.mode !== 'filter'">
                <el-option label="未处理" value="pending" />
                <el-option label="已经处理" value="done" />
                <el-option label="全部" value="all" />
              </el-select>
              <el-select v-model="query.siteId" clearable filterable placeholder="站点" class="!w-52" :disabled="query.mode !== 'filter'">
                <el-option v-for="item in sites" :key="item.ID" :label="item.name" :value="item.ID" />
              </el-select>
            </div>
          </div>
          <el-button type="primary" class="mt-3" @click="search">查询</el-button>
        </div>
        <div class="flex items-start">
          <div class="w-64 shrink-0 pr-4">
            <el-table :data="pages" border empty-text="没有记录" highlight-current-row class="w-full" @row-click="openPage">
              <el-table-column label="标题" min-width="120">
                <template #default="{ row }">
                  <span class="inline-flex items-center gap-2 max-w-full">
                    <span v-if="row.processedAt > 0" class="inline-block w-2.5 h-2.5 rounded-full bg-blue-600 shrink-0" />
                    <span v-else class="inline-block w-2.5 h-2.5 bg-green-600 shrink-0 rotate-45" />
                    <span :class="row.processedAt > 0 ? 'text-gray-400' : 'font-bold'">{{ shortTitle(row.title) }}</span>
                  </span>
                </template>
              </el-table-column>
              <el-table-column label="站点" prop="siteName" width="120" show-overflow-tooltip />
            </el-table>
          </div>
          <div class="flex-1 min-w-0 pl-4 text-sm">
            <div v-if="!detail">点击左侧一条记录</div>
            <template v-else>
              <el-descriptions :column="1" border>
                <el-descriptions-item label="标题">{{ detail.title || '无标题' }}</el-descriptions-item>
                <el-descriptions-item label="地址">{{ detail.url }}</el-descriptions-item>
                <el-descriptions-item label="站点">{{ detail.siteName }}</el-descriptions-item>
                <el-descriptions-item label="下载时间">{{ formatTime(detail.downloadedAt) }}</el-descriptions-item>
                <el-descriptions-item label="处理时间">{{ formatTime(detail.processedAt) }}</el-descriptions-item>
                <el-descriptions-item label="状态">{{ detail.processedAt > 0 ? '已处理' : '未处理' }}</el-descriptions-item>
                <el-descriptions-item label="网页分类">{{ labelName(detail.labelId) }}</el-descriptions-item>
              </el-descriptions>
              <div class="mt-3 flex gap-2">
                <el-button v-if="!processing" type="primary" @click="startProcess">处理</el-button>
                <el-button type="danger" @click="removePage">删除</el-button>
              </div>
              <el-form v-if="processing" class="max-w-3xl border border-gray-300 p-4 mt-3" label-width="90px" :model="processForm">
                  <el-form-item label="标题"><el-input v-model="processForm.title" /></el-form-item>
                  <el-form-item label="网页分类">
                    <el-select v-model="processForm.labelId" filterable class="w-full">
                      <el-option v-for="item in labels" :key="item.ID" :label="item.name" :value="item.ID" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="属性">
                    <div class="w-full">
                      <el-table :data="processForm.fields" border empty-text="没有属性">
                        <el-table-column label="key" width="160">
                          <template #default="{ row }">
                            <el-input v-if="!row.existing" v-model="row.key" />
                            <span v-else>{{ row.key }}</span>
                          </template>
                        </el-table-column>
                        <el-table-column label="value" min-width="200">
                          <template #default="{ row }"><el-input v-model="row.value" /></template>
                        </el-table-column>
                        <el-table-column label="" width="80">
                          <template #default="{ $index }">
                            <el-button link type="danger" @click="processForm.fields.splice($index, 1)">删除</el-button>
                          </template>
                        </el-table-column>
                      </el-table>
                      <el-button type="success" class="mt-2" @click="processForm.fields.push({ key: '', value: '', existing: false })">增加</el-button>
                    </div>
                  </el-form-item>
                  <el-form-item>
                    <el-button type="primary" @click="confirmProcess">确定</el-button>
                    <el-button @click="processing = false">取消</el-button>
                  </el-form-item>
                </el-form>
              <div v-else class="mt-4">
                <el-table :data="detail.fields || []" border empty-text="没有属性">
                  <el-table-column label="key" prop="key" width="160" show-overflow-tooltip />
                  <el-table-column label="value" prop="value" min-width="200" show-overflow-tooltip />
                </el-table>
              </div>
              <div class="mt-4 border border-gray-200">
                <div class="px-3 py-2 border-b border-gray-200 bg-gray-50">内容</div>
                <pre class="p-3 whitespace-pre-wrap break-all">{{ detail.content }}</pre>
              </div>
            </template>
          </div>
        </div>
      </el-tab-pane>
      <el-tab-pane label="新增">
        <el-form class="max-w-3xl" label-width="110px" :model="form">
          <el-form-item label="url"><el-input v-model="form.url" /></el-form-item>
          <el-form-item label="content"><el-input v-model="form.content" type="textarea" :rows="8" /></el-form-item>
          <el-form-item label="siteId">
            <el-select v-model="form.siteId" filterable class="w-full" @change="onSite">
              <el-option v-for="item in sites" :key="item.ID" :label="item.name" :value="item.ID" />
            </el-select>
          </el-form-item>
          <el-form-item label="mapId">
            <el-select v-model="form.mapId" filterable class="w-full">
              <el-option label="站点根" :value="0" />
              <el-option v-for="item in maps" :key="item.ID" :label="`${item.name}  ${item.path}`" :value="item.ID" />
            </el-select>
          </el-form-item>
          <el-form-item label="title"><el-input v-model="form.title" /></el-form-item>
          <el-form-item label="statusCode"><el-input-number v-model="form.statusCode" :min="0" /></el-form-item>
          <el-form-item label="网页分类">
            <el-select v-model="form.labelId" filterable class="w-full">
              <el-option v-for="item in labels" :key="item.ID" :label="item.name" :value="item.ID" />
            </el-select>
          </el-form-item>
          <el-form-item><el-button type="primary" @click="submit">保存</el-button></el-form-item>
        </el-form>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deletePage, getPage, listLabel, listMap, listPage, listPageSites, pageStat, processPage, savePage } from '@/plugin/crawler/api/crawler'

defineOptions({ name: 'CrawlerStore' })

const total = ref(0)
const today = ref(0)
const sites = ref([])
const maps = ref([])
const labels = ref([])
const blank = () => ({ url: '', content: '', siteId: undefined, mapId: 0, title: '', statusCode: 0, labelId: undefined })
const form = reactive(blank())
const query = reactive({ mode: 'filter', url: '', title: '', processed: 'pending', siteId: undefined })
const pages = ref([])
const currentId = ref(0)
const detail = ref(null)
const processing = ref(false)
const processForm = reactive({ title: '', labelId: undefined, fields: [] })

const labelName = (id) => labels.value.find((item) => item.ID === id)?.name || ''

const startProcess = () => {
  processForm.title = detail.value.title || ''
  processForm.labelId = detail.value.labelId || undefined
  processForm.fields = (detail.value.fields || []).map((item) => ({ key: item.key, value: item.value, existing: true }))
  processing.value = true
}

const confirmProcess = async () => {
  try {
    await ElMessageBox.confirm('是否保存这次处理？', '处理', { type: 'warning' })
  } catch {
    return
  }
  const res = await processPage({
    id: detail.value.ID,
    title: processForm.title,
    labelId: processForm.labelId,
    fields: processForm.fields.filter((item) => item.key.trim())
  })
  if (res.code !== 0) return
  ElMessage.success('已处理')
  processing.value = false
  const id = detail.value.ID
  await search()
  await openPage({ ID: id })
}

const removePage = async () => {
  try {
    await ElMessageBox.confirm('删除这条下载记录？', '删除', { type: 'warning' })
  } catch {
    return
  }
  const res = await deletePage({ id: detail.value.ID })
  if (res.code !== 0) return
  ElMessage.success('已删除')
  detail.value = null
  currentId.value = 0
  processing.value = false
  await search()
  await loadStat()
}

const openPage = async (item) => {
  currentId.value = item.ID
  processing.value = false
  const res = await getPage({ id: item.ID })
  if (res.code === 0) detail.value = res.data
}

const shortTitle = (title) => {
  const text = title || '无标题'
  const chars = Array.from(text)
  return chars.length > 10 ? chars.slice(0, 10).join('') : text
}

const formatTime = (unix) => {
  if (!unix) return ''
  const date = new Date(unix * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

const search = async () => {
  if (query.mode === 'url' && !query.url.trim()) {
    ElMessage.warning('请填写地址')
    return
  }
  const res = await listPage(query.mode === 'url'
    ? { url: query.url.trim() }
    : { title: query.title || undefined, processed: query.processed, siteId: query.siteId || undefined })
  if (res.code !== 0) return
  pages.value = res.data.list || []
  if (!pages.value.some((item) => item.ID === currentId.value)) {
    currentId.value = 0
    detail.value = null
  }
}

const loadStat = async () => {
  const res = await pageStat()
  if (res.code !== 0) return
  total.value = res.data.total || 0
  today.value = res.data.today || 0
}

const onSite = async () => {
  form.mapId = 0
  maps.value = []
  if (!form.siteId) return
  const res = await listMap({ siteId: form.siteId })
  if (res.code === 0) maps.value = res.data.list || []
}

const submit = async () => {
  const res = await savePage({ ...form })
  if (res.code !== 0) return
  ElMessage.success('已保存')
  Object.assign(form, blank())
  maps.value = []
  await loadStat()
}

onMounted(async () => {
  await loadStat()
  await search()
  const [siteRes, labelRes] = await Promise.all([listPageSites(), listLabel()])
  if (siteRes.code === 0) sites.value = siteRes.data.list || []
  if (labelRes.code === 0) labels.value = labelRes.data.list || []
})
</script>
