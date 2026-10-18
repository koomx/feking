<template>
  <div class="flex gap-4 items-start">
    <div class="flex-1 min-w-0">
      <div class="gva-form-box">
        <div class="mb-2 text-sm">给选中的群发送消息</div>
        <el-input v-model="content" type="textarea" :rows="4" placeholder="消息内容" />
        <el-button class="mt-3" type="primary" @click="send">发送</el-button>
      </div>
      <div class="gva-table-box">
        <el-table :data="list" empty-text="还没有飞书群" @selection-change="onSelect">
          <el-table-column type="selection" width="48" />
          <el-table-column prop="name" label="群名" min-width="120" />
          <el-table-column prop="description" label="描述" min-width="180" show-overflow-tooltip />
        </el-table>
      </div>
    </div>

    <div class="w-[420px] shrink-0">
      <div class="gva-form-box">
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
          placeholder="选择群名"
          @change="onPick"
        >
          <el-option v-for="row in list" :key="row.ID" :label="row.name" :value="row.ID" />
        </el-select>

        <el-form v-if="mode && mode !== 'delete'" class="mt-4" label-width="90px" :model="form">
          <el-form-item label="群名">
            <el-input v-model="form.name" :disabled="mode === 'query'" />
          </el-form-item>
          <el-form-item label="描述">
            <el-input v-model="form.description" type="textarea" :rows="2" :disabled="mode === 'query'" placeholder="这个群用来做什么" />
          </el-form-item>
          <el-form-item label="Webhook">
            <el-input v-model="form.url" :disabled="mode === 'query'" />
          </el-form-item>
          <el-form-item label="签名密钥">
            <el-input v-model="form.token" show-password :disabled="mode === 'query'" />
          </el-form-item>
          <el-form-item v-if="mode !== 'query'">
            <el-button type="primary" @click="save">保存</el-button>
            <el-button @click="reset">清空</el-button>
          </el-form-item>
        </el-form>

        <el-button v-if="mode === 'delete'" class="mt-4" type="danger" @click="removePicked">删除</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
  import { onMounted, reactive, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import {
    createAuth,
    deleteAuth,
    listAuth,
    sendTextMessage,
    updateAuth
  } from '@/plugin/feishu/api/feishu'

  defineOptions({
    name: 'Feishu'
  })

  const list = ref([])
  const selected = ref([])
  const content = ref('')
  const mode = ref('')
  const pickedID = ref()
  const form = reactive({ ID: 0, name: '', description: '', url: '', token: '' })

  const load = async () => {
    const res = await listAuth()
    if (res.code === 0) {
      list.value = res.data || []
    }
  }

  const onSelect = (rows) => {
    selected.value = rows
  }

  const reset = () => {
    form.ID = 0
    form.name = ''
    form.description = ''
    form.url = ''
    form.token = ''
    pickedID.value = undefined
  }

  const fill = (row) => {
    form.ID = row.ID
    form.name = row.name
    form.description = row.description
    form.url = row.url
    form.token = row.token
  }

  const switchMode = (next) => {
    mode.value = next
    reset()
  }

  const onPick = (id) => {
    const row = list.value.find((item) => item.ID === id)
    if (row) fill(row)
  }

  const save = async () => {
    if (mode.value === 'update' && !form.ID) {
      ElMessage.warning('请先选择群')
      return
    }
    if (mode.value === 'update') {
      try {
        await ElMessageBox.confirm(`确认修改「${form.name}」？`, '提示', { type: 'warning' })
      } catch {
        return
      }
    }
    const payload = {
      ID: form.ID,
      name: form.name,
      description: form.description,
      url: form.url,
      token: form.token
    }
    const res = mode.value === 'update' ? await updateAuth(payload) : await createAuth(payload)
    if (res.code === 0) {
      ElMessage.success(mode.value === 'update' ? '修改成功' : '新增成功')
      reset()
      load()
    }
  }

  const removePicked = async () => {
    if (!pickedID.value) {
      ElMessage.warning('请先选择群')
      return
    }
    const row = list.value.find((item) => item.ID === pickedID.value)
    try {
      await ElMessageBox.confirm(`删除「${row?.name || ''}」？`, '提示', { type: 'warning' })
    } catch {
      return
    }
    const res = await deleteAuth({ ID: pickedID.value })
    if (res.code === 0) {
      ElMessage.success('删除成功')
      reset()
      load()
    }
  }

  const send = async () => {
    if (!selected.value.length) {
      ElMessage.warning('请先勾选要发送的群')
      return
    }
    const res = await sendTextMessage({
      IDs: selected.value.map((row) => row.ID),
      content: content.value
    })
    if (res.code === 0) {
      ElMessage.success('发送成功')
      content.value = ''
    }
  }

  onMounted(load)
</script>
