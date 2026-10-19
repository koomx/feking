<template>
  <form-create
      v-model="model"
      :rule="rule"
      :option="option"
      @submit="onSubmit"
  ></form-create>
</template>

<script setup>

import {ref} from "vue";
import FcDesigner from '@form-create/designer'

defineOptions({
  name: 'FormView'
})

import {
  findDynamicForm,
} from '@/plugin/formdesign/api/dynamicform'
import formCreate from "@form-create/element-ui";

const model = defineModel()

const props = defineProps({
  uuid: {
    type: String,
    required: true
  }
})

const designer = ref(null)

const option = ref({})
const rule = ref([])

const config = {
  fieldReadonly: false,
}

const init = async () => {
  if (props.uuid) {
    const res = await findDynamicForm({uuid:props.uuid})
    option.value = formCreate.parseJson(res.data.formData.option)
    rule.value = formCreate.parseJson(res.data.formData.rule)
  }
}

init()

const emits = defineEmits(["submit"])

const onSubmit = (data) => {
  emits('submit', data)
}


</script>
