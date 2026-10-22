<template>
  <div>
    <div v-if="down" class="gva-form-box">服务发现不可用</div>
    <div v-else class="gva-form-box">
      <el-tabs>
        <el-tab-pane label="查询">
          <div class="border border-gray-200 p-4 mb-4">
            <div class="mb-2">过滤条件</div>
            <div class="flex gap-2 items-center flex-wrap">
              <el-select v-model="qName" clearable filterable placeholder="应用" class="!w-52">
                <el-option v-for="item in apps" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-select v-model="qEnv" clearable filterable placeholder="环境" class="!w-40">
                <el-option v-for="item in envs" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-select v-model="qRegion" clearable filterable placeholder="地域" class="!w-40">
                <el-option v-for="item in regions" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-radio-group v-model="qOnline">
                <el-radio value="">全部</el-radio>
                <el-radio value="1">在线</el-radio>
                <el-radio value="0">不在线</el-radio>
              </el-radio-group>
              <el-button type="primary" @click="search">查询</el-button>
            </div>
          </div>
          <div class="flex items-start">
            <div class="w-64 shrink-0 pr-4">
              <el-table :data="queryList" border empty-text="没有应用" highlight-current-row @row-click="openApp">
                <el-table-column label="应用" prop="name" show-overflow-tooltip />
              </el-table>
            </div>
            <div class="flex-1 min-w-0 pl-4">
              <div v-if="!current">点击左侧一个应用</div>
              <template v-else>
                <el-descriptions :column="1" border class="mb-4">
                  <el-descriptions-item label="应用">{{ current.name }}</el-descriptions-item>
                  <el-descriptions-item label="状态">{{ current.enabled ? '启用' : '停用' }}</el-descriptions-item>
                </el-descriptions>
                <el-table :data="nodes" border empty-text="没有节点">
                  <el-table-column label="" width="48">
                    <template #default="{ row }">
                      <span class="inline-block w-3 h-3 rounded-full" :class="row.online ? 'bg-green-500' : 'bg-red-500'" />
                    </template>
                  </el-table-column>
                  <el-table-column label="hostname" prop="hostname" min-width="160" show-overflow-tooltip />
                  <el-table-column label="地址" prop="addrs" min-width="180" show-overflow-tooltip />
                  <el-table-column label="环境" prop="env" width="100" />
                  <el-table-column label="地域" prop="region" width="100" />
                  <el-table-column label="状态" prop="status" width="80" />
                </el-table>
              </template>
            </div>
          </div>
        </el-tab-pane>
        <el-tab-pane label="管理">
          <div class="flex items-start">
            <div class="w-80 shrink-0 pr-4">
              <el-table :data="apps" border empty-text="没有应用" highlight-current-row @row-click="pick">
                <el-table-column label="应用" prop="name" />
                <el-table-column label="状态" width="80">
                  <template #default="{ row }">{{ row.enabled ? '启用' : '停用' }}</template>
                </el-table-column>
              </el-table>
            </div>
            <div class="flex-1 min-w-0 pl-4 border-l border-gray-200">
              <el-form label-width="80px" class="max-w-md">
                <el-form-item label="应用名"><el-input v-model="name" /></el-form-item>
                <el-form-item>
                  <el-button type="primary" @click="create">注册</el-button>
                  <el-button v-if="picked" @click="toggle">{{ picked.enabled ? '停用' : '启用' }}</el-button>
                  <el-button v-if="picked" type="danger" @click="remove">删除</el-button>
                </el-form-item>
              </el-form>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-6 mt-6">
            <div class="border border-gray-200 p-4">
              <div class="mb-2">环境</div>
              <el-table :data="envs" border empty-text="没有环境" highlight-current-row @row-click="(row) => (envPicked = row.name)">
                <el-table-column label="名称" prop="name" />
              </el-table>
              <div class="flex gap-2 mt-3">
                <el-input v-model="envName" placeholder="环境名" />
                <el-button type="primary" @click="addEnv">添加</el-button>
                <el-button type="danger" :disabled="!envPicked" @click="removeEnv">删除</el-button>
              </div>
            </div>
            <div class="border border-gray-200 p-4">
              <div class="mb-2">地域</div>
              <el-table :data="regions" border empty-text="没有地域" highlight-current-row @row-click="(row) => (regionPicked = row.name)">
                <el-table-column label="名称" prop="name" />
              </el-table>
              <div class="flex gap-2 mt-3">
                <el-input v-model="regionName" placeholder="地域名" />
                <el-button type="primary" @click="addRegion">添加</el-button>
                <el-button type="danger" :disabled="!regionPicked" @click="removeRegion">删除</el-button>
              </div>
            </div>
          </div>
        </el-tab-pane>
        <el-tab-pane label="模拟器">
          <div class="border border-gray-200 p-4 mb-4">
            <div class="mb-2">启动</div>
            <div class="flex gap-2 items-center">
              <el-select v-model="simApp" filterable placeholder="应用" class="!w-52">
                <el-option v-for="item in apps" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-select v-model="simEnv" filterable placeholder="环境" class="!w-40">
                <el-option v-for="item in envs" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-select v-model="simRegion" filterable placeholder="地域" class="!w-40">
                <el-option v-for="item in regions" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-input-number v-model="simCount" :min="1" :max="100" />
              <el-button type="primary" @click="startSims">启动</el-button>
            </div>
          </div>
          <div class="flex items-start">
            <div class="w-80 shrink-0 pr-4">
              <el-select v-model="simFilter" clearable filterable placeholder="按应用过滤" class="w-full mb-3" @change="loadSims">
                <el-option v-for="item in apps" :key="item.ID" :label="item.name" :value="item.name" />
              </el-select>
              <el-table :data="simulators" border empty-text="没有模拟器" highlight-current-row @row-click="openSim">
                <el-table-column label="应用" prop="appName" show-overflow-tooltip />
                <el-table-column label="地址" prop="addrs" show-overflow-tooltip />
              </el-table>
            </div>
            <div class="flex-1 min-w-0 pl-4">
              <div v-if="!simCurrent">点击左侧一个模拟器</div>
              <template v-else>
                <el-descriptions :column="1" border class="mb-4">
                  <el-descriptions-item label="应用">{{ simCurrent.appName }}</el-descriptions-item>
                  <el-descriptions-item label="环境">{{ simCurrent.env }}</el-descriptions-item>
                  <el-descriptions-item label="地域">{{ simCurrent.region }}</el-descriptions-item>
                  <el-descriptions-item label="hostname">{{ simCurrent.hostname }}</el-descriptions-item>
                  <el-descriptions-item label="IP">{{ simCurrent.ip }}</el-descriptions-item>
                  <el-descriptions-item label="端口">{{ simCurrent.port }}</el-descriptions-item>
                  <el-descriptions-item label="地址">{{ simCurrent.addrs }}</el-descriptions-item>
                </el-descriptions>
                <el-button type="danger" @click="stopSim">停止</el-button>
              </template>
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createEnv, createRegion, deleteApp, deleteEnv, deleteRegion, discoveryReady, listApps, listEnvs, listNodes, listRegions, listSimulators, queryApps, registerApp, setApp, startSimulators, stopSimulator } from '@/plugin/discovery/api/discovery'

defineOptions({ name: 'Discovery' })

const down = ref(false)
const apps = ref([])
const queryList = ref([])
const qName = ref('')
const qEnv = ref('')
const qRegion = ref('')
const qOnline = ref('')
const current = ref(null)
const nodes = ref([])
const name = ref('')
const picked = ref(null)
const envs = ref([])
const regions = ref([])
const envName = ref('')
const regionName = ref('')
const envPicked = ref('')
const regionPicked = ref('')
const simApp = ref('')
const simEnv = ref('')
const simRegion = ref('')
const simCount = ref(1)
const simFilter = ref('')
const simulators = ref([])
const simCurrent = ref(null)

const loadSims = async () => {
  const res = await listSimulators({ app: simFilter.value || undefined })
  if (res.code !== 0) return
  simulators.value = res.data.list || []
  if (simCurrent.value && !simulators.value.some((item) => item.id === simCurrent.value.id)) simCurrent.value = null
}

const openSim = (row) => {
  simCurrent.value = row
}

const loadDict = async () => {
  const envRes = await listEnvs()
  if (envRes.code === 0) envs.value = envRes.data.list || []
  const regionRes = await listRegions()
  if (regionRes.code === 0) regions.value = regionRes.data.list || []
}

const addEnv = async () => {
  const res = await createEnv({ name: envName.value })
  if (res.code !== 0) return
  envName.value = ''
  await loadDict()
}

const removeEnv = async () => {
  try {
    await ElMessageBox.confirm('删除这个环境？', '删除', { type: 'warning' })
  } catch {
    return
  }
  const res = await deleteEnv({ name: envPicked.value })
  if (res.code !== 0) return
  envPicked.value = ''
  await loadDict()
}

const addRegion = async () => {
  const res = await createRegion({ name: regionName.value })
  if (res.code !== 0) return
  regionName.value = ''
  await loadDict()
}

const removeRegion = async () => {
  try {
    await ElMessageBox.confirm('删除这个地域？', '删除', { type: 'warning' })
  } catch {
    return
  }
  const res = await deleteRegion({ name: regionPicked.value })
  if (res.code !== 0) return
  regionPicked.value = ''
  await loadDict()
}

const startSims = async () => {
  const res = await startSimulators({ appName: simApp.value, env: simEnv.value, region: simRegion.value, count: simCount.value })
  await loadSims()
  if (res.code !== 0) return
  ElMessage.success('已启动')
}

const stopSim = async () => {
  const res = await stopSimulator({ id: simCurrent.value.id })
  if (res.code !== 0) return
  simCurrent.value = null
  await loadSims()
}

const load = async () => {
  const res = await listApps()
  if (res.code !== 0) {
    down.value = true
    return
  }
  apps.value = res.data.list || []
}

const nodeQuery = () => ({
  env: qEnv.value || undefined,
  region: qRegion.value || undefined,
  online: qOnline.value || undefined
})

const search = async () => {
  const res = await queryApps({ name: qName.value || undefined, ...nodeQuery() })
  if (res.code !== 0) return
  queryList.value = res.data.list || []
  if (current.value && !queryList.value.some((item) => item.name === current.value.name)) {
    current.value = null
    nodes.value = []
  } else if (current.value) {
    await openApp(current.value)
  }
}

const openApp = async (row) => {
  current.value = row
  const res = await listNodes({ app: row.name, ...nodeQuery() })
  nodes.value = res.code === 0 ? res.data.list || [] : []
}

const pick = (row) => {
  picked.value = row
  name.value = row.name
}

const create = async () => {
  const res = await registerApp({ name: name.value })
  if (res.code !== 0) return
  ElMessage.success('已注册')
  name.value = ''
  await load()
}

const toggle = async () => {
  const res = await setApp({ name: picked.value.name, enabled: !picked.value.enabled })
  if (res.code !== 0) return
  await load()
  picked.value = apps.value.find((item) => item.name === picked.value.name) || null
}

const remove = async () => {
  try {
    await ElMessageBox.confirm('删除这个应用？', '删除', { type: 'warning' })
  } catch {
    return
  }
  const res = await deleteApp({ name: picked.value.name })
  if (res.code !== 0) return
  picked.value = null
  if (current.value && current.value.name === name.value) {
    current.value = null
    nodes.value = []
  }
  await load()
}

onMounted(async () => {
  const res = await discoveryReady()
  if (res.code !== 0) {
    down.value = true
    return
  }
  await load()
  await loadDict()
  await search()
  await loadSims()
})
</script>
