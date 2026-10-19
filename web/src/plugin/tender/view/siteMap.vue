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
import { tenderStats } from '@/plugin/tender/api/tender'

defineOptions({ name: 'TenderSiteMap' })

const chartEl = ref(null)
const chart = shallowRef(null)
const adcode = ref('')
const areaName = ref('')
const total = ref(0)
const title = computed(() => (adcode.value ? `${areaName.value} 全省 ${total.value}` : `全国 ${total.value}`))

const geoUrl = (code) => `https://geo.datav.aliyun.com/areas_v3/bound/${code}_full.json`

const loadGeo = async (code) => {
  const res = await fetch(geoUrl(code))
  if (!res.ok) {
    throw new Error('地图加载失败')
  }
  return res.json()
}

const render = async (code, regionCode) => {
  const [geo, statRes] = await Promise.all([
    loadGeo(code),
    tenderStats({ regionCode })
  ])
  const rows = statRes.data?.list || []
  total.value = statRes.data?.total || 0
  const byCode = {}
  const byName = {}
  rows.forEach((item) => {
    const code = String(item.code || '')
    const count = Number(item.count) || 0
    byName[item.name] = count
    if (code.length >= 6) {
      byCode[code.slice(0, 6)] = count
    }
    byCode[code.padEnd(6, '0').slice(0, 6)] = count
  })
  const data = (geo.features || []).map((feature) => {
    const adcode = String(feature.properties?.adcode || '').padStart(6, '0')
    const name = feature.properties?.name
    return {
      name,
      value: byCode[adcode] ?? byName[name] ?? 0,
      adcode
    }
  })
  const max = Math.max(1, ...data.map((item) => item.value))
  echarts.registerMap(code, geo)
  chart.value.setOption({
    tooltip: { trigger: 'item', formatter: ({ name, value }) => `${name}<br/>${value || 0}` },
    visualMap: { min: 0, max, left: 16, bottom: 16, text: ['多', '少'], calculable: true },
    series: [{
      type: 'map',
      map: code,
      roam: true,
      data,
      label: {
        show: true,
        formatter: ({ value }) => `${value || 0}`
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
  const regionCode = `${code.slice(0, 6).padEnd(6, '0')}000000`
  open(code.slice(0, 6), regionCode, params.name)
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
