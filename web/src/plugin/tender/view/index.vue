<template>
  <el-tabs>
    <el-tab-pane label="地图" lazy>
      <SiteMap />
    </el-tab-pane>
    <el-tab-pane label="查询" lazy>
      <SiteTable :manage="false" />
    </el-tab-pane>
    <el-tab-pane label="管理" lazy>
      <SiteTable :manage="true" />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup>
import SiteMap from './siteMap.vue'
import SiteTable from './siteTable.vue'

defineOptions({ name: 'TenderSite' })
</script>
