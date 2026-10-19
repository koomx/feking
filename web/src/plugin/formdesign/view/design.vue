<template>
  <div class="gva-table-box">
    <div class="flex flex-col space-y-2 p-4">
      <span class="text-lg font-semibold text-gray-700">{{ form.title }}</span>
      <span class="text-sm text-gray-500">{{ form.description }}</span>
    </div>
    <div class="p-4 flex justify-end">
      <el-button @click="back">返回列表</el-button>
      <el-button type="primary" @click="save">保存</el-button>
    </div>
  <fc-designer ref="designer" :config="config" height="calc(100vh - 160px)" />
  </div>
</template>

<script setup>

import {
  updateDynamicForm,
  findDynamicForm,
} from '@/plugin/formdesign/api/dynamicform'


import {ref} from "vue";
import FcDesigner from '@form-create/designer'
import {useRoute, useRouter} from "vue-router";
import {ElMessage} from "element-plus";

const route = useRoute()
const router = useRouter()

defineOptions({
  name: 'FormGenerator'
})

const designer = ref(null)

const config = {
  fieldReadonly: false
}

const form = ref({})

const init = async () => {
  if (route.params.uuid) {
    const res = await findDynamicForm({uuid:route.params.uuid})
    form.value = res.data
    designer.value.setRule(form.value.formData.rule)
    designer.value.setOption(form.value.formData.option)
  }
}

init()

const save = async () => {
  const rule = designer.value.getRule();
  const option = designer.value.getOption();
  form.value.formData = {
    rule:JSON.stringify(rule),
    option:JSON.stringify(option)
  }
  const res = await updateDynamicForm(form.value)
  if (res.code === 0) {
    ElMessage.success('保存成功')
    router.push({name: 'df'})
  }
}

const back = () => {
  router.push({name: 'df'})
}

</script>
