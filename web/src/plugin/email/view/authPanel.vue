<template>
  <div class="gva-form-box">
    <div class="mb-3 text-sm">{{ title }}</div>
    <div class="flex gap-2 flex-wrap">
      <el-button :type="mode === 'query' ? 'primary' : 'default'" @click="switchMode('query')">查询</el-button>
      <el-button :type="mode === 'create' ? 'primary' : 'default'" @click="switchMode('create')">新增</el-button>
      <el-button :type="mode === 'update' ? 'primary' : 'default'" @click="switchMode('update')">修改</el-button>
      <el-button :type="mode === 'delete' ? 'danger' : 'default'" @click="switchMode('delete')">删除</el-button>
    </div>

    <el-select
      v-if="mode && mode !== 'create'"
      v-model="pickedID"
      class="mt-4 w-full"
      placeholder="选择名称"
      @change="onPick"
    >
      <el-option v-for="row in list" :key="row.ID" :label="row.name" :value="row.ID" />
    </el-select>

    <el-form v-if="mode && mode !== 'delete'" class="mt-4" label-width="90px">
      <el-form-item v-for="field in fields" :key="field.key" :label="field.label">
        <el-input
          v-if="field.textarea"
          v-model="form[field.key]"
          type="textarea"
          :rows="2"
          :disabled="mode === 'query'"
        />
        <el-input-number v-else-if="field.number" v-model="form[field.key]" :disabled="mode === 'query'" class="w-full" />
        <el-switch v-else-if="field.switch" v-model="form[field.key]" :disabled="mode === 'query'" />
        <el-input v-else v-model="form[field.key]" :show-password="field.password" :disabled="mode === 'query'" />
      </el-form-item>
      <el-form-item v-if="mode !== 'query'">
        <el-button type="primary" @click="save">保存</el-button>
        <el-button @click="clearForm">清空</el-button>
      </el-form-item>
    </el-form>

    <el-button v-if="mode === 'delete'" class="mt-4" type="danger" @click="removePicked">删除</el-button>
  </div>
</template>

<script setup>
  import { reactive, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'

  const props = defineProps({
    title: { type: String, required: true },
    list: { type: Array, default: () => [] },
    fields: { type: Array, default: () => [] },
    create: { type: Function, required: true },
    update: { type: Function, required: true },
    remove: { type: Function, required: true }
  })
  const emit = defineEmits(['reload'])

  const mode = ref('')
  const pickedID = ref()
  const form = reactive({})

  const clearForm = () => {
    pickedID.value = undefined
    props.fields.forEach((field) => {
      if (field.switch) form[field.key] = false
      else if (field.number) form[field.key] = 465
      else form[field.key] = ''
    })
    form.ID = 0
  }

  const switchMode = (next) => {
    mode.value = next
    clearForm()
  }

  const onPick = (id) => {
    const row = props.list.find((item) => item.ID === id)
    if (!row) return
    form.ID = row.ID
    props.fields.forEach((field) => {
      form[field.key] = row[field.key]
    })
  }

  const save = async () => {
    if (mode.value === 'update' && !form.ID) {
      ElMessage.warning('请先选择')
      return
    }
    if (mode.value === 'update') {
      try {
        await ElMessageBox.confirm(`确认修改「${form.name}」？`, '提示', { type: 'warning' })
      } catch {
        return
      }
    }
    const payload = { ID: form.ID }
    props.fields.forEach((field) => {
      payload[field.key] = form[field.key]
    })
    const res = mode.value === 'update' ? await props.update(payload) : await props.create(payload)
    if (res.code === 0) {
      ElMessage.success(mode.value === 'update' ? '修改成功' : '新增成功')
      clearForm()
      emit('reload')
    }
  }

  const removePicked = async () => {
    if (!pickedID.value) {
      ElMessage.warning('请先选择')
      return
    }
    const row = props.list.find((item) => item.ID === pickedID.value)
    try {
      await ElMessageBox.confirm(`删除「${row?.name || ''}」？`, '提示', { type: 'warning' })
    } catch {
      return
    }
    const res = await props.remove({ ID: pickedID.value })
    if (res.code === 0) {
      ElMessage.success('删除成功')
      clearForm()
      emit('reload')
    }
  }
</script>
