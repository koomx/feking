<template>
  <div class="gva-form-box">
    <el-form label-width="80px">
      <el-form-item label="文字">
        <el-input v-model="content" type="textarea" />
      </el-form-item>
      <el-form-item label="艾特全体">
        <el-switch v-model="isAtAll" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="send">发送文字消息</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
  import { ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { sendTextMessage } from '@/plugin/notify/api/notify'

  defineOptions({
    name: 'Dingding'
  })

  const content = ref('')
  const isAtAll = ref(false)

  const send = async () => {
    const res = await sendTextMessage({
      content: content.value,
      atMobiles: [],
      isAtAll: isAtAll.value
    })
    if (res.code === 0) {
      ElMessage.success('发送成功')
    }
  }
</script>
