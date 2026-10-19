<template>
  <div>
    <!--  此代码为vue组件示例 -->
    <el-button @click="getCode">
      获取支付二维码
    </el-button>
    <VueQr
      v-if="value"
      :text="value"
      :size="size"
    />
  </div>
</template>

<script setup>

import VueQr from 'vue-qr'
import {onUnmounted, ref} from 'vue'
import {ElMessage} from 'element-plus'

import {getPayCode, getOrderById} from "@/plugin/wxpay/api/api";

const value = ref("")
const codeId = ref("")
const size = ref(200)
const maxFail = 3

let timer = null
let failCount = 0

const stopPoll = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

const getOrder = async () => {
  try {
    const res = await getOrderById({orderID: codeId.value})
    if (res?.code !== 0) {
      failCount += 1
    } else if (res.data?.TradeState === "SUCCESS") {
      stopPoll()
      value.value = ""
      codeId.value = ""
      return
    } else {
      failCount = 0
    }
  } catch {
    failCount += 1
  }
  if (failCount >= maxFail) {
    stopPoll()
    ElMessage.warning("查询支付结果连续失败，已停止。请重新点击获取二维码")
  }
}

const getCode = async () => {
  stopPoll()
  failCount = 0
  const res = await getPayCode()
  if (res?.code !== 0 || !res.data?.codeId) {
    return
  }
  value.value = res.data.codeUrl
  codeId.value = res.data.codeId
  timer = setInterval(getOrder, 1000)
}

onUnmounted(stopPoll)

// template 部分

</script>
