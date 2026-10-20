<template>
  <div class="flex items-start">
    <div class="w-80 shrink-0 pr-4">
      <el-table :data="list" :empty-text="emptyText" highlight-current-row @row-click="openRow">
        <el-table-column label="编号" prop="ID" width="80" />
        <el-table-column label="名称" prop="name" />
      </el-table>
    </div>
    <div class="flex-1 min-w-0 pl-4 border-l border-gray-200">
      <el-button type="primary" @click="createNew">新增</el-button>
      <el-form v-if="active" class="mt-4" label-width="60px" :model="form">
        <el-form-item v-if="form.ID" label="编号">
          <el-input :model-value="form.ID" disabled />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" :disabled="locked" />
        </el-form-item>
        <el-form-item>
          <el-button v-if="locked" type="primary" @click="editing = true">修改</el-button>
          <el-button v-else type="primary" @click="save">保存</el-button>
          <el-button v-if="form.ID" type="danger" @click="remove">删除</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'

const props = defineProps({
  emptyText: { type: String, required: true },
  removeText: { type: String, required: true },
  listApi: { type: Function, required: true },
  createApi: { type: Function, required: true },
  updateApi: { type: Function, required: true },
  deleteApi: { type: Function, required: true }
})

const list = ref([])
const active = ref(false)
const creating = ref(false)
const editing = ref(false)
const locked = computed(() => !creating.value && !editing.value)
const form = reactive({ ID: 0, name: '' })

const load = async () => {
  const res = await props.listApi()
  if (res.code === 0) list.value = res.data.list || []
}

const openRow = (row) => {
  form.ID = row.ID
  form.name = row.name
  creating.value = false
  editing.value = false
  active.value = true
}

const createNew = () => {
  form.ID = 0
  form.name = ''
  creating.value = true
  editing.value = true
  active.value = true
}

const save = async () => {
  if (!form.name.trim()) {
    ElMessage.warning('名称不能为空')
    return
  }
  const res = form.ID ? await props.updateApi({ ID: form.ID, name: form.name }) : await props.createApi({ name: form.name })
  if (res.code !== 0) return
  ElMessage.success('已保存')
  creating.value = false
  editing.value = false
  active.value = false
  await load()
}

const remove = async () => {
  try {
    await ElMessageBox.confirm(props.removeText, '删除', { type: 'warning' })
  } catch {
    return
  }
  const res = await props.deleteApi({ ID: form.ID })
  if (res.code !== 0) return
  active.value = false
  await load()
}

onMounted(load)
</script>
