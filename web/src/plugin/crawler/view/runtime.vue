<template>
  <div class="gva-form-box">
    <el-tabs>
      <el-tab-pane label="组件">
        <div>
          <div class="pb-4">
            <div class="mb-2">调度器</div>
            <el-table :data="components.scheduler" border empty-text="没有实例" :row-class-name="liveRow">
              <el-table-column label="实例" prop="id" show-overflow-tooltip />
              <el-table-column label="环境" prop="env" width="100" />
              <el-table-column label="地域" prop="region" width="100" />
              <el-table-column label="角色" width="90">
                <template #default="{ row }">{{ row.leader ? 'leader' : '空转' }}</template>
              </el-table-column>
              <el-table-column label="在线" width="80">
                <template #default="{ row }">{{ row.online ? '在线' : '不在线' }}</template>
              </el-table-column>
            </el-table>
          </div>
          <div class="border-t border-gray-200 py-4">
            <div class="mb-2">监控器</div>
            <el-table :data="components.monitor" border empty-text="没有实例" :row-class-name="liveRow">
              <el-table-column label="实例" prop="id" show-overflow-tooltip />
              <el-table-column label="环境" prop="env" width="80" />
              <el-table-column label="地域" prop="region" width="80" />
              <el-table-column label="在线" width="80">
                <template #default="{ row }">{{ row.online ? '在线' : '不在线' }}</template>
              </el-table-column>
            </el-table>
          </div>
          <div class="border-t border-gray-200 pt-4">
            <div class="mb-2">下载器</div>
            <el-table :data="components.downloader" border empty-text="没有实例" :row-class-name="liveRow">
              <el-table-column label="实例" prop="id" show-overflow-tooltip />
              <el-table-column label="环境" prop="env" width="80" />
              <el-table-column label="地域" prop="region" width="80" />
              <el-table-column label="在线" width="80">
                <template #default="{ row }">{{ row.online ? '在线' : '不在线' }}</template>
              </el-table-column>
            </el-table>
          </div>
        </div>
      </el-tab-pane>
      <el-tab-pane label="节点">
        <div class="border border-gray-200 p-4 mb-4">
          <div class="flex gap-2 items-center">
            <el-select v-model="siteId" clearable filterable placeholder="站点" class="!w-52">
              <el-option v-for="item in sites" :key="item.ID" :label="item.name" :value="item.ID" />
            </el-select>
            <el-button type="primary" @click="search">查询</el-button>
          </div>
        </div>
        <div class="flex items-start">
          <div class="w-80 shrink-0 pr-4">
            <el-table :data="nodes" border empty-text="没有调度" highlight-current-row @row-click="openNode">
              <el-table-column label="站点" prop="siteName" show-overflow-tooltip />
              <el-table-column label="节点" prop="nodeName" show-overflow-tooltip />
            </el-table>
          </div>
          <div class="flex-1 min-w-0 pl-4">
            <div v-if="!current">点击左侧一个节点</div>
            <template v-else>
              <el-descriptions :column="1" border class="mb-4">
                <el-descriptions-item label="站点">{{ current.siteName }}</el-descriptions-item>
                <el-descriptions-item label="节点">{{ current.nodeName }}</el-descriptions-item>
                <el-descriptions-item label="waiting">{{ detail.status.waiting || '' }}</el-descriptions-item>
                <el-descriptions-item label="running">{{ detail.status.running || '' }}</el-descriptions-item>
              </el-descriptions>
              <el-table :data="detail.tasks" border empty-text="没有任务" highlight-current-row @row-click="openTask">
                <el-table-column label="任务" prop="id" min-width="180" show-overflow-tooltip />
                <el-table-column label="状态" prop="phase" width="110" />
                <el-table-column label="加入ZSET时间" min-width="170">
                  <template #default="{ row }">{{ timeText(row.fields && row.fields.at) }}</template>
                </el-table-column>
              </el-table>
              <el-descriptions v-if="task" :column="1" border class="mt-4">
                <el-descriptions-item label="任务">{{ task.id }}</el-descriptions-item>
                <el-descriptions-item label="状态">{{ task.phase }}</el-descriptions-item>
                <el-descriptions-item label="加入ZSET时间">{{ timeText(task.fields && task.fields.at) }}</el-descriptions-item>
                <el-descriptions-item label="要下的网页数">{{ task.fields.total || '' }}</el-descriptions-item>
                <el-descriptions-item label="已下载">{{ task.fields.downloaded || '' }}</el-descriptions-item>
              </el-descriptions>
            </template>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { listPageSites, runtimeComponents, runtimeNode, runtimeNodes } from '@/plugin/crawler/api/crawler'

defineOptions({ name: 'CrawlerRuntime' })

const components = ref({ scheduler: [], monitor: [], downloader: [] })
const sites = ref([])
const siteId = ref()
const nodes = ref([])
const current = ref(null)
const detail = ref({ status: {}, tasks: [] })
const task = ref(null)

const liveRow = ({ row }) => (row.online ? 'crawl-live' : 'crawl-dead')

const timeText = (unix) => {
  const n = Number(unix)
  if (!n) return ''
  const date = new Date(n * 1000)
  const p = (v) => String(v).padStart(2, '0')
  return `${date.getFullYear()}-${p(date.getMonth() + 1)}-${p(date.getDate())} ${p(date.getHours())}:${p(date.getMinutes())}:${p(date.getSeconds())}`
}

const loadComponents = async () => {
  const res = await runtimeComponents()
  if (res.code !== 0) return
  components.value = res.data
}

const search = async () => {
  const res = await runtimeNodes({ siteId: siteId.value || undefined })
  if (res.code !== 0) return
  nodes.value = res.data.list || []
  if (current.value && !nodes.value.some((item) => item.siteId === current.value.siteId && item.mapId === current.value.mapId)) {
    current.value = null
    detail.value = { status: {}, tasks: [] }
    task.value = null
  }
}

const openNode = async (row) => {
  current.value = row
  task.value = null
  const res = await runtimeNode({ siteId: row.siteId, mapId: row.mapId })
  if (res.code !== 0) return
  detail.value = { status: res.data.status || {}, tasks: res.data.tasks || [] }
}

const openTask = (row) => {
  task.value = row
}

onMounted(async () => {
  const siteRes = await listPageSites()
  if (siteRes.code === 0) sites.value = siteRes.data.list || siteRes.data || []
  await loadComponents()
  await search()
})
</script>

<style scoped>
:deep(.el-table tr.crawl-live td),
:deep(.el-table tr.crawl-live .cell) {
  color: #16a34a !important;
}
:deep(.el-table tr.crawl-dead td),
:deep(.el-table tr.crawl-dead .cell) {
  color: #dc2626 !important;
}
</style>
