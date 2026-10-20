<template>
  <div class="gva-form-box">
    <el-tabs>
      <el-tab-pane label="节点管理">
        <Atlas />
      </el-tab-pane>
      <el-tab-pane label="配置">
        <Atlas mode="config" />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import Atlas from './atlas.vue'

defineOptions({ name: 'CrawlerOrigin' })
</script>
