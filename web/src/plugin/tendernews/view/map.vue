<template>
  <div class="gva-table-box">
    <div class="gva-btn-list">
      <el-button v-if="adcode" @click="back">返回全国</el-button>
      <span>{{ title }}</span>
    </div>
    <div ref="chartEl" style="height: 640px" />
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'
import { newsStats } from '@/plugin/tendernews/api/news'

defineOptions({ name: 'TenderNewsMap' })

const chartEl = ref(null)
const chart = shallowRef(null)
const adcode = ref('')
const areaName = ref('')
const active = ref(0)
const unread = ref(0)
const title = computed(() => {
  const place = adcode.value ? `${areaName.value} 全省` : '全国'
  return `${place} ${active.value}｜${unread.value}`
})

const geoUrl = (code) => `https://geo.datav.aliyun.com/areas_v3/bound/${code}_full.json`

const render = async (code, regionCode) => {
  const [geoRes, statRes] = await Promise.all([
    fetch(geoUrl(code)),
    newsStats({ regionCode })
  ])
  if (!geoRes.ok) {
    throw new Error('地图加载失败')
  }
  const geo = await geoRes.json()
  const rows = statRes.data?.list || []
  active.value = statRes.data?.active || 0
  unread.value = statRes.data?.unread || 0
  const byCode = {}
  const byName = {}
  rows.forEach((item) => {
    const key = String(item.code || '')
    const value = { active: Number(item.active) || 0, unread: Number(item.unread) || 0 }
    byName[item.name] = value
    if (key.length >= 6) {
      byCode[key.slice(0, 6)] = value
    }
  })
  const data = (geo.features || []).map((feature) => {
    const featureCode = String(feature.properties?.adcode || '').padStart(6, '0')
    const name = feature.properties?.name
    const hit = byCode[featureCode] || byName[name] || { active: 0, unread: 0 }
    let areaColor = '#f5f7fa'
    if (hit.unread > 0) {
      areaColor = '#67c23a'
    } else if (hit.active > 0) {
      areaColor = '#409eff'
    }
    return {
      name,
      value: hit.active,
      active: hit.active,
      unread: hit.unread,
      adcode: featureCode,
      itemStyle: { areaColor }
    }
  })
  echarts.registerMap(code, geo)
  chart.value.setOption({
    tooltip: {
      trigger: 'item',
      formatter: ({ name, data }) => `${name}<br/>投标期间 ${data?.active || 0}<br/>未读 ${data?.unread || 0}`
    },
    series: [{
      type: 'map',
      map: code,
      roam: true,
      data,
      itemStyle: { borderColor: '#fff', borderWidth: 1 },
      label: {
        show: true,
        color: '#303133',
        fontSize: 12,
        formatter: ({ data }) => `${data?.active || 0}｜${data?.unread || 0}`
      }
    }]
  }, true)
}

const open = async (code, regionCode, name) => {
  try {
    await render(code, regionCode)
    adcode.value = code === '100000' ? '' : code
    areaName.value = name || ''
  } catch (error) {
    ElMessage.error(error.message || '地图加载失败')
  }
}

const back = () => open('100000', '', '')

const onClick = (params) => {
  if (adcode.value) {
    return
  }
  const code = params.data?.adcode
  if (!code || code.length < 6) {
    return
  }
  open(code.slice(0, 6), `${code.slice(0, 6)}000000`, params.name)
}

const onResize = () => chart.value?.resize()

onMounted(async () => {
  chart.value = echarts.init(chartEl.value)
  chart.value.on('click', onClick)
  window.addEventListener('resize', onResize)
  await back()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  chart.value?.dispose()
})
</script>
