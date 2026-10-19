<template>
  <div>
    <div class="box-border w-14 h-14 rounded-full border-2 border-solid border-emerald-600 bg-emerald-500 flex items-center justify-center text-white">
      成功
    </div>
    <div class="w-16 text-sm text-center mt-2">
      {{ data.title }}
    </div>
  </div>
</template>

<script setup>
import { inject, onMounted, ref } from 'vue'

defineOptions({
  name: 'EndSuccessNode',
})

const data = ref({})
const getNode = inject('getNode')

onMounted(() => {
  const node = getNode()
  data.value = node.getData()
})
</script>

