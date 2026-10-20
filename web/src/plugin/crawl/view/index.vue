<template>
  <div>
    <div class="gva-form-box">
      <el-form label-width="110px" :model="form">
        <el-form-item label="起始地址">
          <el-input v-model="form.url" placeholder="https://www.yuxi.gov.cn/yxs/ztb/" />
        </el-form-item>
        <el-form-item label="层数">
          <el-input-number v-model="form.level" :min="1" :max="10" />
        </el-form-item>
        <el-form-item label="间隔（分钟）">
          <el-input-number v-model="form.intervalMin" :min="1" />
        </el-form-item>
        <el-form-item label="按间隔抓取">
          <el-switch v-model="form.enabled" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="save">保存</el-button>
          <el-button @click="run">立即抓取</el-button>
        </el-form-item>
        <el-form-item v-if="form.lastRunAt" label="上次抓取">
          <span>{{ form.lastRunAt }}，{{ form.lastCount }} 个页面</span>
          <span v-if="form.lastError">，{{ form.lastError }}</span>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <el-table :data="list" empty-text="还没有抓取结果">
        <el-table-column label="层" prop="depth" width="70" />
        <el-table-column label="状态" prop="statusCode" width="80" />
        <el-table-column label="标题" prop="title" min-width="180" show-overflow-tooltip />
        <el-table-column label="地址" min-width="260">
          <template #default="{ row }">
            <a :href="row.url" target="_blank" rel="noopener noreferrer">{{ row.url }}</a>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination :current-page="page" :page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="onPage" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getCrawlTask, listCrawlPage, runCrawl, saveCrawlTask } from '@/plugin/crawl/api/crawl'

defineOptions({ name: 'Crawl' })

const form = reactive({
  url: '',
  level: 1,
  intervalMin: 60,
  enabled: false,
  lastRunAt: '',
  lastCount: 0,
  lastError: ''
})
const list = ref([])
const page = ref(1)
const pageSize = 20
const total = ref(0)

const fill = (data) => {
  form.url = data?.url || ''
  form.level = data?.level || 1
  form.intervalMin = data?.intervalMin || 60
  form.enabled = Boolean(data?.enabled)
  form.lastRunAt = data?.lastRunAt || ''
  form.lastCount = data?.lastCount || 0
  form.lastError = data?.lastError || ''
}

const load = async () => {
  const res = await getCrawlTask()
  if (res.code === 0) {
    fill(res.data)
  }
}

const loadPages = async () => {
  const res = await listCrawlPage({ page: page.value, pageSize })
  if (res.code === 0) {
    list.value = res.data.list || []
    total.value = res.data.total || 0
  }
}

const save = async () => {
  const res = await saveCrawlTask({
    url: form.url,
    level: form.level,
    intervalMin: form.intervalMin,
    enabled: form.enabled
  })
  if (res.code === 0) {
    fill(res.data)
    ElMessage.success('已保存')
  }
}

const run = async () => {
  const saved = await saveCrawlTask({
    url: form.url,
    level: form.level,
    intervalMin: form.intervalMin,
    enabled: form.enabled
  })
  if (saved.code !== 0) {
    return
  }
  fill(saved.data)
  const res = await runCrawl()
  if (res.code === 0) {
    fill(res.data)
    page.value = 1
    await loadPages()
    ElMessage.success('抓取完成')
  }
}

const onPage = (value) => {
  page.value = value
  loadPages()
}

onMounted(async () => {
  await load()
  await loadPages()
})
</script>
