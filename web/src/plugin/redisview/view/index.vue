<template>
  <div>
    <div class="gva-form-box">
      <div class="mb-3 text-sm">{{ info.addr }} / db {{ info.db }}</div>
      <div class="flex gap-2">
        <el-input v-model="match" placeholder="填写键名，支持 *" @keyup.enter="search" />
        <el-button type="primary" @click="search">查询</el-button>
      </div>
    </div>
    <div class="gva-table-box">
      <el-table :data="keys" empty-text="没有键">
        <el-table-column label="键" prop="key" min-width="160" show-overflow-tooltip />
        <el-table-column label="类型" prop="type" width="90" />
        <el-table-column label="TTL" width="100">
          <template #default="{ row }">{{ ttlText(row.ttl) }}</template>
        </el-table-column>
        <el-table-column label="值" min-width="280">
          <template #default="{ row }">
            <pre class="whitespace-pre-wrap break-all text-sm">{{ showValue(row.value) }}</pre>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-button :disabled="cursor === 0" @click="more">下一批</el-button>
      </div>
    </div>
    <div class="gva-form-box">
      <div class="mb-2 text-sm">Redis 命令</div>
      <el-input v-model="command" type="textarea" :rows="3" placeholder="SET foo bar" />
      <el-button class="mt-3" type="primary" @click="runCommand">执行</el-button>
      <pre v-if="commandResult !== ''" class="mt-3 whitespace-pre-wrap break-all text-sm">{{ commandResult }}</pre>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { redisCommand, redisInfo, redisKeys } from '@/plugin/redisview/api/redis'

defineOptions({ name: 'RedisView' })

const info = ref({ addr: '', db: 0 })
const match = ref('')
const cursor = ref(0)
const keys = ref([])
const command = ref('')
const commandResult = ref('')

const ttlText = (ttl) => {
  if (ttl === -1) return '不过期'
  if (ttl === -2) return '不存在'
  return `${ttl} 秒`
}

const showValue = (value) => {
  if (value === undefined || value === null) return ''
  if (typeof value === 'string') return value
  return JSON.stringify(value, null, 2)
}

const loadInfo = async () => {
  const res = await redisInfo()
  if (res.code === 0) info.value = res.data
}

const search = async () => {
  if (!match.value.trim()) {
    ElMessage.warning('请填写键名')
    return
  }
  cursor.value = 0
  keys.value = []
  await more()
}

const runCommand = async () => {
  if (!command.value.trim()) {
    ElMessage.warning('请填写命令')
    return
  }
  const res = await redisCommand({ command: command.value })
  if (res.code === 0) {
    commandResult.value = res.data.result ?? ''
  }
}

const more = async () => {
  const res = await redisKeys({ match: match.value, cursor: cursor.value, count: 50 })
  if (res.code !== 0) return
  const batch = res.data.keys || []
  keys.value = cursor.value === 0 ? batch : keys.value.concat(batch)
  cursor.value = Number(res.data.cursor || 0)
}

onMounted(loadInfo)
</script>
