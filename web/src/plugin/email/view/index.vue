<template>
  <div class="flex gap-4 items-start">
    <div class="flex-1 min-w-0">
      <div class="gva-form-box">
        <el-form label-width="80px">
          <el-form-item label="发件账号">
            <el-select v-model="senderId" class="w-full" placeholder="选择一个发件邮箱">
              <el-option v-for="row in senders" :key="row.ID" :label="row.name" :value="row.ID" />
            </el-select>
          </el-form-item>
          <el-form-item label="主题">
            <el-input v-model="subject" />
          </el-form-item>
          <el-form-item label="正文">
            <el-input v-model="body" type="textarea" :rows="4" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="send">发送</el-button>
          </el-form-item>
        </el-form>
      </div>
      <div class="gva-table-box">
        <el-table :data="receivers" empty-text="还没有收件邮箱" @selection-change="onSelect">
          <el-table-column type="selection" width="48" />
          <el-table-column prop="name" label="名称" min-width="120" />
          <el-table-column prop="description" label="描述" min-width="180" show-overflow-tooltip />
        </el-table>
      </div>
    </div>

    <div class="w-[460px] shrink-0 flex flex-col gap-4">
      <AuthPanel title="发件邮箱" :list="senders" :fields="senderFields" @reload="load" :create="createSender" :update="updateSender" :remove="deleteSender" />
      <AuthPanel title="收件邮箱" :list="receivers" :fields="receiverFields" @reload="load" :create="createReceiver" :update="updateReceiver" :remove="deleteReceiver" />
    </div>
  </div>
</template>

<script setup>
  import { onMounted, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import AuthPanel from './authPanel.vue'
  import {
    createReceiver,
    createSender,
    deleteReceiver,
    deleteSender,
    listReceiver,
    listSender,
    sendByAuth,
    updateReceiver,
    updateSender
  } from '@/plugin/email/api/email'

  defineOptions({ name: 'Email' })

  const senders = ref([])
  const receivers = ref([])
  const selected = ref([])
  const senderId = ref()
  const subject = ref('')
  const body = ref('')

  const senderFields = [
    { key: 'name', label: '名称' },
    { key: 'description', label: '描述', textarea: true },
    { key: 'from', label: '发件邮箱' },
    { key: 'host', label: 'SMTP' },
    { key: 'port', label: '端口', number: true },
    { key: 'secret', label: '授权码', password: true },
    { key: 'nickname', label: '昵称' },
    { key: 'isSSL', label: 'SSL', switch: true },
    { key: 'isLoginAuth', label: 'LoginAuth', switch: true }
  ]
  const receiverFields = [
    { key: 'name', label: '名称' },
    { key: 'description', label: '描述', textarea: true },
    { key: 'address', label: '收件邮箱' }
  ]

  const load = async () => {
    const senderRes = await listSender()
    const receiverRes = await listReceiver()
    if (senderRes.code === 0) senders.value = senderRes.data || []
    if (receiverRes.code === 0) receivers.value = receiverRes.data || []
  }

  const onSelect = (rows) => {
    selected.value = rows
  }

  const send = async () => {
    if (!senderId.value) {
      ElMessage.warning('请选择发件邮箱')
      return
    }
    if (!selected.value.length) {
      ElMessage.warning('请勾选收件邮箱')
      return
    }
    const res = await sendByAuth({
      senderId: senderId.value,
      receiverIds: selected.value.map((row) => row.ID),
      subject: subject.value,
      body: body.value
    })
    if (res.code === 0) {
      ElMessage.success('发送成功')
      subject.value = ''
      body.value = ''
    }
  }

  onMounted(load)
</script>
