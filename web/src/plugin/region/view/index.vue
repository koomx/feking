<template>
  <div class="gva-table-box">
    <div class="gva-btn-list flex-wrap">
      <el-radio-group v-model="level" @change="onLevelChange">
        <el-radio-button :value="0">全国</el-radio-button>
        <el-radio-button :value="1">省</el-radio-button>
        <el-radio-button :value="2">市</el-radio-button>
        <el-radio-button :value="3">县/区</el-radio-button>
      </el-radio-group>
      <el-select
        v-if="level > 1"
        v-model="provinceCode"
        clearable
        filterable
        placeholder="选择省"
        class="w-44"
        @change="onProvinceChange"
      >
        <el-option v-for="item in provinces" :key="item.code" :label="item.name" :value="item.code" />
      </el-select>
      <el-select
        v-if="level === 3"
        v-model="cityCode"
        clearable
        filterable
        placeholder="选择市"
        class="w-44"
        :disabled="!provinceCode"
        @change="reload"
      >
        <el-option v-for="item in cities" :key="item.code" :label="item.name" :value="item.code" />
      </el-select>
      <el-input
        v-model="keyword"
        clearable
        placeholder="按名称搜索"
        class="w-44"
        @keyup.enter="reload"
        @clear="reload"
      />
      <el-button type="primary" @click="reload">查询</el-button>
    </div>
    <el-table :data="list" row-key="code" empty-text="没有区划">
      <el-table-column label="名称" min-width="160">
        <template #default="{ row }">
          <el-button v-if="row.level > 0 && row.level < 3" link type="primary" @click="drill(row)">{{ row.name }}</el-button>
          <span v-else>{{ row.name }}</span>
        </template>
      </el-table-column>
      <el-table-column label="编码" prop="code" min-width="160" />
      <el-table-column label="上级" prop="parentName" min-width="140" />
      <el-table-column label="区号" width="100">
        <template #default="{ row }">{{ row.areaCode || '—' }}</template>
      </el-table-column>
      <el-table-column label="邮编" width="120">
        <template #default="{ row }">{{ row.postCode || '—' }}</template>
      </el-table-column>
    </el-table>
    <div v-if="paged" class="gva-pagination">
      <el-pagination
        :current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="onPage"
      />
    </div>
    <div v-else class="gva-pagination text-sm text-gray-500">共 {{ list.length }} 条</div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { listChildren, listRegion } from '@/plugin/region/api/region'

defineOptions({ name: 'Region' })

const level = ref(1)
const provinceCode = ref('')
const cityCode = ref('')
const keyword = ref('')
const provinces = ref([])
const cities = ref([])
const list = ref([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const paged = ref(true)

const loadProvinces = async () => {
  const res = await listChildren({ parentCode: '' })
  provinces.value = res.data || []
}

const loadCities = async () => {
  if (!provinceCode.value) {
    cities.value = []
    return
  }
  const res = await listChildren({ parentCode: provinceCode.value })
  cities.value = res.data || []
}

const load = async () => {
  const parentCode = level.value === 3 ? cityCode.value : level.value === 2 ? provinceCode.value : ''
  if (parentCode && !keyword.value) {
    const res = await listChildren({ parentCode })
    list.value = res.data || []
    total.value = list.value.length
    paged.value = false
    return
  }
  const res = await listRegion({
    level: level.value,
    parentCode,
    keyword: keyword.value,
    page: page.value,
    pageSize: pageSize.value
  })
  list.value = res.data?.list || []
  total.value = res.data?.total || 0
  paged.value = true
}

const reload = () => {
  page.value = 1
  load()
}

const onLevelChange = async () => {
  provinceCode.value = ''
  cityCode.value = ''
  cities.value = []
  keyword.value = ''
  page.value = 1
  await load()
}

const onProvinceChange = async () => {
  cityCode.value = ''
  await loadCities()
  reload()
}

const drill = async (row) => {
  keyword.value = ''
  page.value = 1
  if (row.level === 1) {
    level.value = 2
    provinceCode.value = row.code
    cityCode.value = ''
    await loadCities()
    await load()
    return
  }
  level.value = 3
  provinceCode.value = row.parentCode
  await loadCities()
  cityCode.value = row.code
  await load()
}

const onPage = (value) => {
  page.value = value
  load()
}

onMounted(async () => {
  await loadProvinces()
  await load()
})
</script>
