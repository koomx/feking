<template>
  <div>
    <div class="box-border w-20 h-14 rounded-xl border-2 border-solid border-cyan-700 bg-cyan-600 flex items-center justify-center text-white">
      HTTP
    </div>
    <div class="w-20 text-sm text-center mt-2">
      {{ data.title }}
    </div>
  </div>
</template>

<script setup>
import { ref, inject, onMounted } from 'vue'

defineOptions({
  name: 'HttpNode',
})

const data = ref({})
const getNode = inject('getNode')

onMounted(() => {
  const node = getNode()
  data.value = node.getData()
})
</script>

