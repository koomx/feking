<template>
  <div>
    <div class="gva-form-box">
      <el-tabs v-model="tab">
        <el-tab-pane label="通用" name="general">
      <div class="mb-3 text-sm">{{ sourceText }}</div>
      <el-form label-width="140px" :model="form">
        <el-form-item label="层数">
          <el-input-number v-model="form.level" :min="1" :disabled="locked" />
        </el-form-item>
        <el-form-item label="间隔（分钟）">
          <el-input-number v-model="form.intervalMin" :min="1" :disabled="locked" />
        </el-form-item>
        <el-form-item label="请求间隔（毫秒）">
          <el-input-number v-model="form.delayMs" :min="0" :disabled="locked" />
        </el-form-item>
        <el-form-item label="并发">
          <el-input-number v-model="form.parallelism" :min="1" :disabled="locked" />
        </el-form-item>
        <el-form-item label="超时（秒）">
          <el-input-number v-model="form.timeoutSec" :min="1" :disabled="locked" />
        </el-form-item>
        <el-form-item label="User-Agent">
          <el-input v-model="form.userAgent" :disabled="locked" />
        </el-form-item>
        <el-form-item label="启用调度">
          <el-switch v-model="form.enabled" :disabled="locked" />
        </el-form-item>
        <el-form-item>
          <el-button v-if="locked" type="primary" @click="editing = true">修改</el-button>
          <el-button v-else type="primary" @click="save">保存</el-button>
        </el-form-item>
      </el-form>
        </el-tab-pane>
        <el-tab-pane label="网站类型" name="category">
          <NameDict
            empty-text="还没有类型"
            remove-text="删除这个网站类型？"
            :list-api="listCategory"
            :create-api="createCategory"
            :update-api="updateCategory"
            :delete-api="deleteCategory"
          />
        </el-tab-pane>
        <el-tab-pane label="网页分类" name="label">
          <NameDict
            empty-text="还没有网页分类"
            remove-text="删除这个网页分类？"
            :list-api="listLabel"
            :create-api="createLabel"
            :update-api="updateLabel"
            :delete-api="deleteLabel"
          />
        </el-tab-pane>
        <el-tab-pane label="标签" name="tag">
          <NameDict
            empty-text="还没有标签"
            remove-text="删除这个标签？"
            :list-api="listTag"
            :create-api="createTag"
            :update-api="updateTag"
            :delete-api="deleteTag"
          />
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createCategory, createLabel, createTag, crawlerConfig, deleteCategory, deleteLabel, deleteTag, listCategory, listLabel, listTag, saveCrawlerConfig, updateCategory, updateLabel, updateTag } from '@/plugin/crawler/api/crawler'
import NameDict from './nameDict.vue'

defineOptions({ name: 'CrawlerConfig' })

const tab = ref('general')
const saved = ref(false)
const editing = ref(false)
const locked = computed(() => saved.value && !editing.value)
const form = reactive({
  level: 1,
  intervalMin: 60,
  delayMs: 1000,
  parallelism: 2,
  timeoutSec: 20,
  userAgent: '',
  enabled: false
})

const sourceText = computed(() => {
  return saved.value ? '当前配置已保存' : '当前是默认配置，尚未保存'
})

const fill = (data) => {
  form.level = data.level
  form.intervalMin = data.intervalMin
  form.delayMs = data.delayMs
  form.parallelism = data.parallelism
  form.timeoutSec = data.timeoutSec
  form.userAgent = data.userAgent
  form.enabled = Boolean(data.enabled)
}

const load = async () => {
  const res = await crawlerConfig()
  if (res.code !== 0) return
  saved.value = !!res.data.exists
  editing.value = !saved.value
  fill(res.data.config)
}

const save = async () => {
  const message = saved.value ? '是否覆盖已保存的配置？' : '是否保存这份配置？'
  try {
    await ElMessageBox.confirm(message, '保存', { type: 'warning' })
  } catch {
    return
  }
  const res = await saveCrawlerConfig({ ...form })
  if (res.code === 0) {
    saved.value = true
    editing.value = false
    fill(res.data)
    ElMessage.success('已保存')
  }
}

onMounted(load)
</script>
