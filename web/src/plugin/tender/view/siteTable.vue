<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list flex-wrap">
        <el-radio-group v-model="scope" @change="onScopeChange">
          <el-radio-button value="all">全部</el-radio-button>
          <el-radio-button value="national">全国</el-radio-button>
          <el-radio-button value="local">地方</el-radio-button>
        </el-radio-group>
        <el-select v-if="scope === 'local'" v-model="provinceCode" clearable filterable placeholder="省" class="w-40" @change="onProvinceChange">
          <el-option v-for="item in provinces" :key="item.code" :label="item.name" :value="item.code" />
        </el-select>
        <el-select v-if="scope === 'local'" v-model="cityCode" clearable filterable placeholder="市" class="w-40" :disabled="!provinceCode" @change="onCityChange">
          <el-option v-for="item in cities" :key="item.code" :label="item.name" :value="item.code" />
        </el-select>
        <el-select v-if="scope === 'local'" v-model="countyCode" clearable filterable placeholder="县/区" class="w-40" :disabled="!cityCode" @change="reload">
          <el-option v-for="item in counties" :key="item.code" :label="item.name" :value="item.code" />
        </el-select>
        <el-input v-model="keyword" clearable placeholder="名称或网址" class="w-44" @keyup.enter="reload" @clear="reload" />
        <el-button type="primary" @click="reload">查询</el-button>
        <el-button v-if="manage" type="primary" @click="openCreate">新增</el-button>
        <el-button v-if="manage" @click="download('xlsx')">导出 Excel</el-button>
        <el-button v-if="manage" @click="download('csv')">导出 CSV</el-button>
        <el-button v-if="manage" @click="downloadTemplate">下载模板</el-button>
        <el-upload v-if="manage" :show-file-list="false" accept=".xlsx,.csv" :http-request="importFile">
          <el-button>导入</el-button>
        </el-upload>
      </div>
      <el-table :data="list" row-key="ID" empty-text="还没有招标网址">
        <el-table-column label="编号" prop="siteCode" width="110" />
        <el-table-column label="名称" prop="name" min-width="140" />
        <el-table-column label="网址" min-width="220">
          <template #default="{ row }">
            <a :href="row.url" target="_blank" rel="noopener noreferrer">{{ row.url }}</a>
          </template>
        </el-table-column>
        <el-table-column label="地域" min-width="120">
          <template #default="{ row }">{{ row.regionName || row.regionCode }}</template>
        </el-table-column>
        <el-table-column label="备注" prop="remark" min-width="160" show-overflow-tooltip />
        <el-table-column v-if="manage" label="操作" width="140">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">修改</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination :current-page="page" :page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="onPage" />
      </div>
    </div>

    <el-dialog v-if="manage" v-model="visible" :title="form.ID ? '修改招标网址' : '新增招标网址'" width="520px">
      <el-form label-width="80px">
        <el-form-item v-if="form.ID" label="编号">
          <el-input :model-value="form.siteCode" disabled />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="网址">
          <el-input v-model="form.url" />
        </el-form-item>
        <el-form-item label="范围">
          <el-radio-group v-model="form.national" @change="onFormScope">
            <el-radio :value="true">全国</el-radio>
            <el-radio :value="false">地方</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="!form.national" label="省">
          <el-select v-model="form.provinceCode" filterable class="w-full" @change="onFormProvince">
            <el-option v-for="item in provinces" :key="item.code" :label="item.name" :value="item.code" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="!form.national" label="市">
          <el-select v-model="form.cityCode" clearable filterable class="w-full" :disabled="!form.provinceCode" @change="onFormCity">
            <el-option v-for="item in formCities" :key="item.code" :label="item.name" :value="item.code" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="!form.national" label="县/区">
          <el-select v-model="form.countyCode" clearable filterable class="w-full" :disabled="!form.cityCode">
            <el-option v-for="item in formCounties" :key="item.code" :label="item.name" :value="item.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" @click="save">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listChildren } from '@/plugin/region/api/region'
import { createTender, deleteTender, exportTender, importTender, listTender, tenderTemplate, updateTender } from '@/plugin/tender/api/tender'

defineOptions({ name: 'TenderSiteTable' })

const props = defineProps({
  manage: { type: Boolean, default: false }
})
const manage = props.manage

const nationalCode = '000000000000'
const scope = ref('all')
const provinceCode = ref('')
const cityCode = ref('')
const countyCode = ref('')
const keyword = ref('')
const provinces = ref([])
const cities = ref([])
const counties = ref([])
const list = ref([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const visible = ref(false)
const formCities = ref([])
const formCounties = ref([])
const form = reactive({
  ID: 0,
  siteCode: '',
  name: '',
  url: '',
  remark: '',
  national: false,
  provinceCode: '',
  cityCode: '',
  countyCode: ''
})

const filterRegionCode = () => {
  if (scope.value === 'national') {
    return nationalCode
  }
  if (scope.value !== 'local') {
    return ''
  }
  return countyCode.value || cityCode.value || provinceCode.value
}

const load = async () => {
  const res = await listTender({
    regionCode: filterRegionCode(),
    keyword: keyword.value,
    page: page.value,
    pageSize: pageSize.value
  })
  list.value = res.data?.list || []
  total.value = res.data?.total || 0
}

const reload = () => {
  page.value = 1
  load()
}

const loadProvinces = async () => {
  const res = await listChildren({ parentCode: '' })
  provinces.value = res.data || []
}

const onScopeChange = () => {
  provinceCode.value = ''
  cityCode.value = ''
  countyCode.value = ''
  cities.value = []
  counties.value = []
  reload()
}

const onProvinceChange = async () => {
  cityCode.value = ''
  countyCode.value = ''
  counties.value = []
  cities.value = []
  if (provinceCode.value) {
    const res = await listChildren({ parentCode: provinceCode.value })
    cities.value = res.data || []
  }
  reload()
}

const onCityChange = async () => {
  countyCode.value = ''
  counties.value = []
  if (cityCode.value) {
    const res = await listChildren({ parentCode: cityCode.value })
    counties.value = res.data || []
  }
  reload()
}

const resetForm = () => {
  form.ID = 0
  form.siteCode = ''
  form.name = ''
  form.url = ''
  form.remark = ''
  form.national = false
  form.provinceCode = ''
  form.cityCode = ''
  form.countyCode = ''
  formCities.value = []
  formCounties.value = []
}

const openCreate = () => {
  resetForm()
  visible.value = true
}

const openEdit = async (row) => {
  resetForm()
  form.ID = row.ID
  form.siteCode = row.siteCode
  form.name = row.name
  form.url = row.url
  form.remark = row.remark
  form.national = row.regionCode === nationalCode
  if (!form.national && row.regionCode) {
    const province = row.regionCode.slice(0, 2) + '0000000000'
    const city = row.regionCode.slice(0, 4) + '00000000'
    form.provinceCode = province
    const cityRes = await listChildren({ parentCode: province })
    formCities.value = cityRes.data || []
    if (row.regionLevel >= 2) {
      form.cityCode = city
      const countyRes = await listChildren({ parentCode: city })
      formCounties.value = countyRes.data || []
    }
    if (row.regionLevel >= 3) {
      form.countyCode = row.regionCode
    }
  }
  visible.value = true
}

const onFormScope = () => {
  form.provinceCode = ''
  form.cityCode = ''
  form.countyCode = ''
  formCities.value = []
  formCounties.value = []
}

const onFormProvince = async () => {
  form.cityCode = ''
  form.countyCode = ''
  formCounties.value = []
  formCities.value = []
  if (form.provinceCode) {
    const res = await listChildren({ parentCode: form.provinceCode })
    formCities.value = res.data || []
  }
}

const onFormCity = async () => {
  form.countyCode = ''
  formCounties.value = []
  if (form.cityCode) {
    const res = await listChildren({ parentCode: form.cityCode })
    formCounties.value = res.data || []
  }
}

const chosenRegion = () => {
  if (form.national) {
    return nationalCode
  }
  return form.countyCode || form.cityCode || form.provinceCode
}

const save = async () => {
  const regionCode = chosenRegion()
  if (!form.name || !form.url || !regionCode) {
    ElMessage.warning('请填写名称、网址和地域')
    return
  }
  const payload = { ID: form.ID, name: form.name, url: form.url, remark: form.remark, regionCode }
  const res = form.ID ? await updateTender(payload) : await createTender(payload)
  if (res.code === 0) {
    ElMessage.success(form.ID ? '修改成功' : '添加成功')
    visible.value = false
    load()
  }
}

const saveBlob = (res, filename) => {
  const blob = res.data instanceof Blob ? res.data : new Blob([res.data])
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = filename
  link.click()
  URL.revokeObjectURL(link.href)
}

const download = async (format) => {
  const res = await exportTender({ regionCode: filterRegionCode(), keyword: keyword.value, format })
  saveBlob(res, format === 'csv' ? 'tender-sites.csv' : 'tender-sites.xlsx')
}

const downloadTemplate = async () => {
  const res = await tenderTemplate({ format: 'xlsx' })
  saveBlob(res, 'tender-sites-template.xlsx')
}

const importFile = async (option) => {
  const data = new FormData()
  data.append('file', option.file)
  const res = await importTender(data)
  if (res.code === 0) {
    const created = res.data?.created || 0
    const updated = res.data?.updated || 0
    const errors = res.data?.errors || []
    ElMessage.success(`新增 ${created} 条，更新 ${updated} 条`)
    if (errors.length) {
      ElMessage.warning(errors.join('；'))
    }
    load()
  }
}

const remove = async (row) => {
  await ElMessageBox.confirm(`删除「${row.name}」？`, '确认删除', { type: 'warning' })
  const res = await deleteTender({ id: row.ID })
  if (res.code === 0) {
    ElMessage.success('删除成功')
    load()
  }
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
