<template>
  <div class="gva-table-box">
    <FormView v-model="model" :uuid="route.params.uuid" @submit="onSubmit"/>
  </div>
</template>

<script setup>
import FormView from "@/plugin/formdesign/components/view.vue";
import {useRoute} from "vue-router";
import {ref} from "vue";

const route = useRoute()

const model = ref({})

defineOptions({
  name: 'FormView'
})

 const onSubmit = (data) => {
   // 此处可以获取到表单内的内容,也可以直接使用model.value获取
   console.log("获取到当前表单数据为，用户可以自行根据业务存储结构进行处理 具体业务如何设计 本插件不做限制",data)
   // data为json结构 可以自行根据业务存储结构进行处理 具体业务如何设计 本插件不做限制
 }

</script>
