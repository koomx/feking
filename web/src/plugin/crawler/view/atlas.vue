<template>
  <div class="flex items-start">
    <div class="w-[420px] shrink-0 pr-4">
      <div class="mb-3 flex flex-col gap-2 border-b border-gray-200 pb-3">
        <el-input v-model="query.name" clearable placeholder="站点名称" @keyup.enter="search">
          <template #append>
            <el-select v-model="query.nameMode" class="name-mode">
              <el-option label="精确" value="exact" />
              <el-option label="模糊" value="partial" />
            </el-select>
          </template>
        </el-input>
        <div class="flex gap-2 items-center">
          <el-select v-model="query.categoryId" clearable placeholder="站点类型" class="!w-28">
            <el-option v-for="item in categories" :key="item.ID" :label="item.name" :value="item.ID" />
          </el-select>
          <el-select v-model="query.rankOp" clearable placeholder="权重" class="!w-24">
            <el-option label="大于" value="gt" />
            <el-option label="大于等于" value="gte" />
            <el-option label="等于" value="eq" />
            <el-option label="小于" value="lt" />
            <el-option label="小于等于" value="lte" />
          </el-select>
          <el-input-number v-model="query.rank" controls-position="right" class="!w-24" />
        </div>
        <div><el-button type="primary" @click="search">查询</el-button></div>
      </div>
      <div class="font-mono text-sm leading-6">
      <div v-if="!tree.length" class="text-sm">没有站点</div>
      <div
        v-for="row in visibleRows"
        :key="row.node.key"
        class="cursor-pointer whitespace-pre px-1"
        :class="row.node.key === currentKey ? 'bg-blue-50' : ''"
        @click="onNode(row.node)"
      >{{ row.prefix }}<span v-if="row.node.kind === 'site' ? !row.node.loaded || row.node.children.length : row.node.children?.length" @click.stop="toggle(row.node)">{{ expanded[row.node.key] ? '▼ ' : '▶ ' }}</span><span v-else>  </span>{{ row.node.label }}</div>
      </div>
    </div>
    <div class="flex-1 min-w-0 pl-4 border-l border-gray-200">
      <template v-if="mode === 'config'">
        <div v-if="!current" class="text-sm">点击左侧一个节点</div>
        <el-form v-else class="mt-1" label-width="140px" :model="nodeCfg">
          <div class="mb-3 text-sm">{{ current.label }}</div>
          <div class="mb-3 text-sm">{{ nodeCfgText }}</div>
          <el-form-item label="层数"><el-input-number v-model="nodeCfg.level" :min="1" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="间隔（分钟）"><el-input-number v-model="nodeCfg.intervalMin" :min="1" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="请求间隔（毫秒）"><el-input-number v-model="nodeCfg.delayMs" :min="0" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="并发"><el-input-number v-model="nodeCfg.parallelism" :min="1" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="超时（秒）"><el-input-number v-model="nodeCfg.timeoutSec" :min="1" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="User-Agent"><el-input v-model="nodeCfg.userAgent" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="启用调度"><el-switch v-model="nodeCfg.enabled" :disabled="nodeCfgLocked" /></el-form-item>
          <el-form-item label="白名单">
            <el-input v-model="nodeCfg.whitelist" type="textarea" :rows="3" :disabled="nodeCfgLocked" placeholder="子页面 URL 的正则，可空" />
          </el-form-item>
          <el-form-item label="黑名单">
            <el-input v-model="nodeCfg.blacklist" type="textarea" :rows="3" :disabled="nodeCfgLocked" placeholder="子页面 URL 的正则，可空" />
          </el-form-item>
          <el-form-item>
            <el-button v-if="nodeCfgLocked" type="primary" @click="nodeCfgEditing = true">修改</el-button>
            <el-button v-else type="primary" @click="saveNodeCfg">保存</el-button>
            <el-button v-if="nodeCfgOwn" @click="resetNodeCfg">恢复通用</el-button>
          </el-form-item>
        </el-form>
      </template>
      <template v-else>
      <div class="flex gap-2">
        <el-button type="primary" @click="createSite">新增站点</el-button>
        <el-button v-if="current && !creating" @click="createChild">新增子节点</el-button>
      </div>

      <el-form v-if="panel === 'site'" class="mt-4" label-width="90px" :model="form">
        <el-form-item v-if="form.ID" label="编号">
          <el-input :model-value="form.ID" disabled />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" :disabled="locked" />
        </el-form-item>
        <el-form-item label="根地址">
          <el-input v-model="form.rootUrl" :disabled="locked" />
        </el-form-item>
        <el-form-item label="重要程度">
          <el-input-number v-model="form.rank" :disabled="locked" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.categoryId" :disabled="locked" class="w-full">
            <el-option v-for="item in categories" :key="item.ID" :label="item.name" :value="item.ID" />
          </el-select>
        </el-form-item>
        <el-form-item label="地区">
          <el-radio-group v-model="national" :disabled="locked" @change="onScope">
            <el-radio :value="true">全国</el-radio>
            <el-radio :value="false">地方</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="!national" label="省">
          <el-select v-model="province" :disabled="locked" filterable class="w-full" @change="onProvince">
            <el-option v-for="item in provinces" :key="item.code" :label="item.name" :value="item.code" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="!national" label="市">
          <el-select v-model="city" :disabled="locked || !province" clearable filterable class="w-full" @change="onCity">
            <el-option v-for="item in cities" :key="item.code" :label="item.name" :value="item.code" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="!national" label="县">
          <el-select v-model="county" :disabled="locked || !city" clearable filterable class="w-full">
            <el-option v-for="item in counties" :key="item.code" :label="item.name" :value="item.code" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button v-if="locked" type="primary" @click="editing = true">修改</el-button>
          <el-button v-else type="primary" @click="saveSite">保存</el-button>
          <el-button v-if="form.ID" type="danger" @click="removeSite">删除</el-button>
        </el-form-item>
      </el-form>

      <el-form v-else-if="panel === 'map'" class="mt-4" label-width="90px" :model="node">
        <el-form-item v-if="node.ID" label="编号">
          <el-input :model-value="node.ID" disabled />
        </el-form-item>
        <el-form-item label="父节点">
          <el-input :model-value="parentLabel" disabled />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="node.name" :disabled="nodeLocked" />
        </el-form-item>
        <el-form-item label="path">
          <el-input v-model="node.path" :disabled="nodeLocked" placeholder="/yxs/ztb/" />
        </el-form-item>
        <el-form-item label="标签">
          <el-select v-model="node.tagId" :disabled="nodeLocked" class="w-full">
            <el-option v-for="item in tags" :key="item.ID" :label="item.name" :value="item.ID" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button v-if="nodeLocked" type="primary" @click="nodeEditing = true">修改</el-button>
          <el-button v-else type="primary" @click="saveNode">保存</el-button>
          <el-button v-if="node.ID" type="danger" @click="removeNode">删除</el-button>
        </el-form-item>
      </el-form>
      </template>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getRegion, listChildren } from '@/plugin/region/api/region'
import { deleteAtlas, deleteMap, deleteNodeConfig, listAtlas, listCategory, listMap, listTag, nodeConfig, saveAtlas, saveMap, saveNodeConfig } from '@/plugin/crawler/api/crawler'

const props = defineProps({
  mode: { type: String, default: 'node' }
})

const nationalCode = '000000000000'
const query = reactive({ name: '', nameMode: 'exact', categoryId: undefined, rankOp: '', rank: 0 })
const tree = ref([])
const expanded = reactive({})
const currentKey = ref('')
const current = ref(null)
const panel = ref('')
const creating = ref(false)
const categories = ref([])
const tags = ref([])
const editing = ref(false)
const locked = computed(() => panel.value === 'site' && !creating.value && !editing.value && !!form.ID)
const form = reactive({ ID: 0, name: '', rootUrl: '', rank: 0, categoryId: undefined, regionCode: '' })
const national = ref(true)
const province = ref('')
const city = ref('')
const county = ref('')
const provinces = ref([])
const cities = ref([])
const counties = ref([])
const nodeEditing = ref(false)
const nodeLocked = computed(() => panel.value === 'map' && !creating.value && !nodeEditing.value && !!node.ID)
const node = reactive({ ID: 0, siteId: 0, parentId: 0, name: '', path: '', tagId: undefined })

const visibleRows = computed(() => {
  const rows = []
  const walk = (nodes, ancestors) => {
    nodes.forEach((node, index) => {
      const last = index === nodes.length - 1
      let prefix = ''
      ancestors.forEach((isLast) => {
        prefix += isLast ? '    ' : '│   '
      })
      if (ancestors.length) prefix += last ? '└── ' : '├── '
      rows.push({ node, prefix })
      if (node.children?.length && expanded[node.key]) walk(node.children, ancestors.concat(last))
    })
  }
  walk(tree.value, [])
  return rows
})

const openSite = async (site) => {
  if (!site.loaded) {
    const mapRes = await listMap({ siteId: site.raw.ID })
    const maps = mapRes.code === 0 ? mapRes.data.list || [] : []
    site.children = buildChildren(maps, 0)
    site.loaded = true
    expandAll(site.children)
  }
  expanded[site.key] = true
}

const toggle = async (item) => {
  if (item.kind === 'site' && !item.loaded) {
    await openSite(item)
    return
  }
  expanded[item.key] = !expanded[item.key]
}

const expandAll = (nodes) => {
  nodes.forEach((node) => {
    expanded[node.key] = true
    if (node.children?.length) expandAll(node.children)
  })
}

const parentLabel = computed(() => {
  if (!node.parentId) return '站点根'
  const found = findNode(tree.value, `map-${node.parentId}`)
  return found?.label || '站点根'
})

const findNode = (list, key) => {
  for (const item of list) {
    if (item.key === key) return item
    const child = findNode(item.children || [], key)
    if (child) return child
  }
  return null
}

const buildChildren = (maps, parentId) => {
  return maps.filter((item) => item.parentId === parentId).map((item) => ({
    key: `map-${item.ID}`,
    kind: 'map',
    label: `${item.name}  ${item.path}`,
    raw: item,
    children: buildChildren(maps, item.ID)
  }))
}

const searchParams = () => ({
  keepId: undefined,
  name: query.name || undefined,
  nameMode: query.name ? query.nameMode : undefined,
  categoryId: query.categoryId || undefined,
  rankOp: query.rankOp || undefined,
  rank: query.rankOp ? query.rank : undefined
})

const hasFilter = () => !!(query.name.trim() || query.categoryId || query.rankOp)

const search = () => {
  const keepSiteId = hasFilter() || !current.value ? 0 : siteIdOf(current.value)
  loadTree(hasFilter() ? '' : currentKey.value, keepSiteId)
}

const loadTree = async (keepKey, keepSiteId) => {
  const res = await listAtlas({ ...searchParams(), keepId: keepSiteId || undefined })
  const sites = res.code === 0 ? res.data.list || [] : []
  tree.value = sites.map((site) => ({
    key: `site-${site.ID}`,
    kind: 'site',
    label: site.name,
    raw: site,
    loaded: false,
    children: []
  }))
  await nextTick()
  if (keepKey) {
    const siteKey = keepKey.startsWith('site-') ? keepKey : `site-${keepSiteId}`
    const site = findNode(tree.value, siteKey)
    if (site) await openSite(site)
    const target = findNode(tree.value, keepKey)
    if (target) {
      currentKey.value = keepKey
      onNode(target)
      return
    }
  }
  if (hasFilter()) {
    currentKey.value = ''
    current.value = null
    panel.value = ''
  }
}

const loadOptions = async () => {
  const [categoryRes, tagRes, provinceRes] = await Promise.all([listCategory(), listTag(), listChildren()])
  if (categoryRes.code === 0) categories.value = categoryRes.data.list || []
  if (tagRes.code === 0) tags.value = tagRes.data.list || []
  if (provinceRes.code === 0) provinces.value = provinceRes.data || []
}

const onScope = () => {
  province.value = ''
  city.value = ''
  county.value = ''
  cities.value = []
  counties.value = []
}

const onProvince = async () => {
  city.value = ''
  county.value = ''
  counties.value = []
  const res = await listChildren({ parentCode: province.value })
  cities.value = res.code === 0 ? res.data || [] : []
}

const onCity = async () => {
  county.value = ''
  const res = await listChildren({ parentCode: city.value })
  counties.value = res.code === 0 ? res.data || [] : []
}

const regionCode = () => (national.value ? nationalCode : county.value || city.value || province.value)

const applyRegion = async (code) => {
  if (!code || code === nationalCode) {
    national.value = true
    onScope()
    return
  }
  national.value = false
  const chain = []
  let currentCode = code
  while (currentCode && currentCode !== nationalCode) {
    const res = await getRegion({ code: currentCode })
    if (res.code !== 0 || !res.data) break
    chain.unshift(res.data)
    currentCode = res.data.parentCode
  }
  province.value = chain.find((item) => item.level === 1)?.code || ''
  if (province.value) await onProvince()
  city.value = chain.find((item) => item.level === 2)?.code || ''
  if (city.value) await onCity()
  county.value = chain.find((item) => item.level === 3)?.code || ''
}

const showSite = async (row, isNew) => {
  Object.assign(form, {
    ID: row.ID || 0,
    name: row.name || '',
    rootUrl: row.rootUrl || '',
    rank: row.rank || 0,
    categoryId: row.categoryId,
    regionCode: row.regionCode || nationalCode
  })
  creating.value = isNew
  editing.value = isNew
  panel.value = 'site'
  await applyRegion(form.regionCode)
}

const showMap = (row, isNew) => {
  Object.assign(node, {
    ID: row.ID || 0,
    siteId: row.siteId,
    parentId: row.parentId || 0,
    name: row.name || '',
    path: row.path || '',
    tagId: row.tagId
  })
  creating.value = isNew
  nodeEditing.value = isNew
  panel.value = 'map'
}

const nodeCfg = reactive({ level: 1, intervalMin: 60, delayMs: 1000, parallelism: 2, timeoutSec: 20, userAgent: '', enabled: false, whitelist: '', blacklist: '' })
const nodeCfgOwn = ref(false)
const nodeCfgEditing = ref(false)
const nodeCfgLocked = computed(() => nodeCfgOwn.value && !nodeCfgEditing.value)
const nodeCfgText = computed(() => (nodeCfgOwn.value ? '当前使用本节点配置' : '尚未单独配置，当前沿用通用配置'))

const fillNodeCfg = (data) => {
  nodeCfg.level = data.level
  nodeCfg.intervalMin = data.intervalMin
  nodeCfg.delayMs = data.delayMs
  nodeCfg.parallelism = data.parallelism
  nodeCfg.timeoutSec = data.timeoutSec
  nodeCfg.userAgent = data.userAgent
  nodeCfg.enabled = Boolean(data.enabled)
  nodeCfg.whitelist = data.whitelist || ''
  nodeCfg.blacklist = data.blacklist || ''
}

const nodeTarget = (data) => ({
  siteId: siteIdOf(data),
  mapId: data.kind === 'map' ? data.raw.ID : 0
})

const loadNodeCfg = async (data) => {
  const res = await nodeConfig(nodeTarget(data))
  if (res.code !== 0) return
  nodeCfgOwn.value = !!res.data.own
  nodeCfgEditing.value = !nodeCfgOwn.value
  fillNodeCfg(res.data.config)
}

const saveNodeCfg = async () => {
  if (!current.value) return
  const message = nodeCfgOwn.value ? '是否覆盖这个节点的配置？' : '是否保存这个节点的配置？'
  try {
    await ElMessageBox.confirm(message, '保存', { type: 'warning' })
  } catch {
    return
  }
  const res = await saveNodeConfig({ ...nodeTarget(current.value), ...nodeCfg })
  if (res.code !== 0) return
  nodeCfgOwn.value = true
  nodeCfgEditing.value = false
  fillNodeCfg(res.data)
  ElMessage.success('已保存')
}

const resetNodeCfg = async () => {
  if (!current.value) return
  try {
    await ElMessageBox.confirm('是否去掉这个节点的单独配置，改回通用配置？', '恢复通用', { type: 'warning' })
  } catch {
    return
  }
  const res = await deleteNodeConfig(nodeTarget(current.value))
  if (res.code !== 0) return
  nodeCfgOwn.value = false
  nodeCfgEditing.value = true
  fillNodeCfg(res.data)
  ElMessage.success('已恢复通用配置')
}

const onNode = async (data) => {
  current.value = data
  currentKey.value = data.key
  if (data.kind === 'site') await openSite(data)
  if (props.mode === 'config') {
    await loadNodeCfg(data)
    return
  }
  if (data.kind === 'site') showSite(data.raw, false)
  else showMap(data.raw, false)
}

const createSite = () => {
  current.value = null
  currentKey.value = ''
  showSite({}, true)
}

const siteIdOf = (data) => (data?.kind === 'site' ? data.raw.ID : data?.raw.siteId)

const createChild = () => {
  if (!current.value) return
  const siteId = siteIdOf(current.value)
  const parentId = current.value.kind === 'map' ? current.value.raw.ID : 0
  showMap({ siteId, parentId }, true)
}

const saveSite = async () => {
  const code = regionCode()
  if (!form.name.trim() || !form.rootUrl.trim() || !form.categoryId || !code) {
    ElMessage.warning('名称、根地址、类型和地区都要填')
    return
  }
  const res = await saveAtlas({ ...form, regionCode: code })
  if (res.code !== 0) return
  ElMessage.success('已保存')
  const id = res.data?.ID || form.ID
  await loadTree(id ? `site-${id}` : '', id)
}

const removeSite = async () => {
  try {
    await ElMessageBox.confirm('删除这个站点？', '删除', { type: 'warning' })
  } catch {
    return
  }
  const res = await deleteAtlas({ ID: form.ID })
  if (res.code !== 0) return
  current.value = null
  panel.value = ''
  await loadTree('')
}

const saveNode = async () => {
  if (!node.name.trim() || !node.path.trim() || !node.tagId) {
    ElMessage.warning('名称、path 和标签都要填')
    return
  }
  const res = await saveMap({ ...node })
  if (res.code !== 0) return
  ElMessage.success('已保存')
  const key = node.ID ? `map-${node.ID}` : `site-${node.siteId}`
  await loadTree(key, node.siteId)
}

const removeNode = async () => {
  try {
    await ElMessageBox.confirm('删除这个节点？', '删除', { type: 'warning' })
  } catch {
    return
  }
  const siteKey = `site-${node.siteId}`
  const res = await deleteMap({ ID: node.ID })
  if (res.code !== 0) return
  await loadTree(siteKey, node.siteId)
}

onMounted(async () => {
  await loadOptions()
  await loadTree('')
})
</script>

<style scoped>
:deep(.el-input-group__append) {
  padding: 0;
  width: 76px;
  background: transparent;
}
:deep(.name-mode) {
  margin: 0;
  width: 76px;
}
</style>
