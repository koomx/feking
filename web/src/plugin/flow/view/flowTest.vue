<template>
  <div class="gva-table-box">
    <el-row :gutter="16">
      <el-col :span="12">
        <el-card shadow="never" class="h-full">
          <template #header>
            <div class="flex justify-between items-center">
              <span>流程轨迹</span>
              <el-button link type="primary" @click="getStep">刷新</el-button>
            </div>
          </template>

          <el-timeline>
            <el-timeline-item
              v-for="step in steps"
              :key="step.ID"
              :timestamp="step.CreatedAt"
              placement="top"
            >
              <el-card>
                <div>节点：{{ step.nodeTitle || step.nodeID }} ({{ step.nodeShape }})</div>
                <div>状态：{{ step.status }}</div>
                <div>动作：{{ step.action || '-' }}</div>
                <div>办理人：{{ formatOperator(step.operator) }}</div>
                <div class="break-all">数据：{{ renderJSON(step.attr) }}</div>
                <div v-if="step.comment">备注：{{ step.comment }}</div>
              </el-card>
            </el-timeline-item>
          </el-timeline>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card shadow="never" class="h-full">
          <template #header>
            <span>节点办理</span>
          </template>

          <el-empty v-if="activeSteps.length === 0" description="当前没有可办理节点" />
          <template v-else>
            <el-form label-position="top">
              <el-form-item label="选择活动节点">
                <el-select v-model="activeStepID" style="width:100%">
                  <el-option
                    v-for="step in activeSteps"
                    :key="step.ID"
                    :label="`${step.nodeTitle || step.nodeID}(${step.nodeID})`"
                    :value="step.ID"
                  />
                </el-select>
              </el-form-item>

              <el-form-item v-if="runtimeFormFields.length === 0" label="节点表单">
                <el-alert type="info" :closable="false" title="该节点未配置表单字段，可直接提交" />
              </el-form-item>
              <template v-else>
                <el-form-item
                  v-for="field in runtimeFormFields"
                  :key="field.key"
                  :label="buildFieldLabel(field)"
                >
                  <el-input
                    v-if="field.type === 'text'"
                    v-model="runtimeFormModel[field.key]"
                    :placeholder="getFieldPlaceholder(field)"
                  />

                  <el-input
                    v-else-if="field.type === 'textarea'"
                    v-model="runtimeFormModel[field.key]"
                    type="textarea"
                    :rows="3"
                    :placeholder="getFieldPlaceholder(field)"
                  />

                  <el-input-number
                    v-else-if="field.type === 'number'"
                    v-model="runtimeFormModel[field.key]"
                    style="width:100%"
                    :placeholder="getFieldPlaceholder(field)"
                  />

                  <el-select
                    v-else-if="field.type === 'select'"
                    v-model="runtimeFormModel[field.key]"
                    style="width:100%"
                    :placeholder="getFieldPlaceholder(field)"
                  >
                    <el-option
                      v-for="item in field.options"
                      :key="`${field.key}-${item.value}`"
                      :label="item.label"
                      :value="item.value"
                    />
                  </el-select>

                  <el-radio-group v-else-if="field.type === 'radio'" v-model="runtimeFormModel[field.key]">
                    <el-radio
                      v-for="item in field.options"
                      :key="`${field.key}-${item.value}`"
                      :label="item.value"
                    >
                      {{ item.label }}
                    </el-radio>
                  </el-radio-group>

                  <el-checkbox-group v-else-if="field.type === 'checkbox'" v-model="runtimeFormModel[field.key]">
                    <el-checkbox
                      v-for="item in field.options"
                      :key="`${field.key}-${item.value}`"
                      :label="item.value"
                    >
                      {{ item.label }}
                    </el-checkbox>
                  </el-checkbox-group>

                  <el-switch v-else-if="field.type === 'switch'" v-model="runtimeFormModel[field.key]" />

                  <el-date-picker
                    v-else-if="field.type === 'date'"
                    v-model="runtimeFormModel[field.key]"
                    type="date"
                    style="width:100%"
                    value-format="YYYY-MM-DD"
                    :placeholder="getFieldPlaceholder(field)"
                  />

                  <el-input
                    v-else
                    v-model="runtimeFormModel[field.key]"
                    :placeholder="getFieldPlaceholder(field)"
                  />
                </el-form-item>
              </template>

              <template v-if="branchControlType === 'logic'">
                <el-form-item label="决策分支">
                  <el-select v-model="decisionLogicValue" style="width:100%" placeholder="请选择分支">
                    <el-option
                      v-for="item in decisionOptions"
                      :key="`${item.value}-${item.label}`"
                      :label="item.label"
                      :value="item.value"
                    />
                  </el-select>
                </el-form-item>
              </template>

              <template v-else-if="branchControlType === 'expression'">
                <el-form-item label="条件分支参数">
                  <el-alert type="info" :closable="false" title="后续为数据对比分支，请填写下列条件键对应的数值" />
                </el-form-item>

                <el-form-item
                  v-for="key in expressionInputKeys"
                  :key="key"
                  :label="`${key}:`"
                >
                  <el-input-number
                    v-model="expressionInputModel[key]"
                    style="width:100%"
                    :controls="true"
                    :placeholder="`请输入 ${key} 的数值`"
                  />
                </el-form-item>

                <el-form-item v-if="expressionInputKeys.length === 0">
                  <el-alert
                    type="warning"
                    :closable="false"
                    title="检测到条件表达式分支，但未解析出可填写的键，请检查分支表达式"
                  />
                </el-form-item>
              </template>

              <el-form-item label="备注">
                <el-input v-model="comment" placeholder="审批意见/回退原因" />
              </el-form-item>

              <el-form-item>
                <div class="flex gap-2">
                  <el-button
                    v-if="branchControlType === 'logic'"
                    type="primary"
                    :loading="submitting"
                    @click="submitDecision"
                  >
                    按分支流转
                  </el-button>
                  <el-button v-else type="primary" :loading="submitting" @click="next('approve')">提交</el-button>
                  <el-button type="warning" :loading="submitting" @click="next('reject')">驳回并结束</el-button>
                </div>
              </el-form-item>

              <el-form-item label="回退到历史节点">
                <el-select v-model="rollbackTargetStepID" clearable style="width:100%" placeholder="不选默认回退到最近历史节点">
                  <el-option
                    v-for="item in rollbackCandidates"
                    :key="item.ID"
                    :label="`${item.nodeTitle || item.nodeID}(${item.ID})`"
                    :value="item.ID"
                  />
                </el-select>
              </el-form-item>

              <el-form-item>
                <el-button
                  type="danger"
                  plain
                  :loading="rollingBack"
                  :disabled="!selectedStep || selectedStep.allowRollback === false"
                  @click="rollback"
                >
                  回退
                </el-button>
              </el-form-item>
            </el-form>
          </template>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { findGraph } from '@/plugin/flow/api/flow'
import { getUserList } from '@/api/user'
import {
  getTransitionExampleNext,
  getTransitionExampleStep,
  rollbackTransitionExample
} from '@/plugin/flow/api/transition'

defineOptions({
  name: 'FlowTest'
})

const route = useRoute()
const steps = ref([])
const activeStepID = ref(0)
const runtimeFormModel = ref({})
const expressionInputModel = ref({})
const decisionLogicValue = ref('')
const comment = ref('')
const rollbackTargetStepID = ref()
const submitting = ref(false)
const rollingBack = ref(false)
const graphInfo = ref(null)
const graphUUID = ref('')
const userOptions = ref([])

const activeSteps = computed(() => steps.value.filter(item => item.status === 'active'))
const selectedStep = computed(() => activeSteps.value.find(item => item.ID === activeStepID.value))
const rollbackCandidates = computed(() => steps.value.filter(item => item.status !== 'active' && item.ID !== activeStepID.value))
const userNicknameMap = computed(() => {
  const map = {}
  userOptions.value.forEach((item) => {
    const id = item?.ID
    if (id === undefined || id === null) {
      return
    }
    map[`${id}`] = `${item.nickName || item.userName || id}`
  })
  return map
})

const formatOperator = (operator) => {
  const key = `${operator ?? ''}`.trim()
  if (!key || key === '0') {
    return '-'
  }
  return userNicknameMap.value[key] || key
}

const renderJSON = (value) => {
  if (value === null || value === undefined || value === '') {
    return '-'
  }
  if (typeof value === 'string') {
    return value
  }
  try {
    return JSON.stringify(value)
  } catch (e) {
    return '-'
  }
}

const normalizeObject = (value, fallback = {}) => {
  if (value === null || value === undefined || value === '') {
    return fallback
  }
  if (typeof value === 'string') {
    try {
      const parsed = JSON.parse(value)
      if (parsed && typeof parsed === 'object') {
        return parsed
      }
    } catch (e) {
      return fallback
    }
    return fallback
  }
  if (typeof value === 'object') {
    return value
  }
  return fallback
}

const normalizeGraphUUID = (flowUUID) => `${flowUUID ?? ''}`.trim()

const buildGraphIndex = () => {
  const nodes = graphInfo.value?.nodes || []
  const edges = graphInfo.value?.edges || []
  const nodeMap = {}
  const outgoingMap = {}
  nodes.forEach(node => {
    nodeMap[node.id] = node
  })
  edges.forEach(edge => {
    const sourceID = edge?.source?.cell
    if (!sourceID) {
      return
    }
    if (!outgoingMap[sourceID]) {
      outgoingMap[sourceID] = []
    }
    outgoingMap[sourceID].push(edge)
  })
  return {
    nodeMap,
    outgoingMap
  }
}

const mapDecisionEdgeOptions = (edges = []) => {
  return edges
    .map((edge, index) => ({
      label: edge?.data?.title || edge?.data?.logic || `分支${index + 1}`,
      value: `${edge?.data?.logic ?? ''}`.trim()
    }))
    .filter(item => item.value !== '')
}

const getDecisionEdgesByNode = (nodeID) => {
  if (!graphInfo.value) {
    return []
  }
  const { nodeMap, outgoingMap } = buildGraphIndex()
  const visited = new Set()
  let currentNodeID = nodeID
  const maxHop = 20

  for (let i = 0; i < maxHop; i++) {
    if (!currentNodeID || visited.has(currentNodeID)) {
      return []
    }
    visited.add(currentNodeID)

    const currentNode = nodeMap[currentNodeID]
    const edges = outgoingMap[currentNodeID] || []
    if (!currentNode || edges.length === 0) {
      return []
    }
    if (currentNode.shape === 'decision-node') {
      return edges
    }
    if (edges.length > 1) {
      return []
    }

    const nextNodeID = edges[0]?.target?.cell
    const nextNode = nodeMap[nextNodeID]
    if (!nextNode) {
      return []
    }
    if (nextNode.shape === 'decision-node') {
      return outgoingMap[nextNodeID] || []
    }
    if (['event-node', 'end-node', 'end-success-node', 'end-fail-node', 'merge-node', 'parallel-node'].includes(nextNode.shape)) {
      return []
    }
    currentNodeID = nextNodeID
  }
  return []
}

const normalizeFieldType = (type) => {
  const value = `${type ?? ''}`.trim().toLowerCase()
  const supported = ['text', 'textarea', 'number', 'select', 'radio', 'checkbox', 'switch', 'date']
  return supported.includes(value) ? value : 'text'
}

const normalizeFieldOptions = (options) => {
  if (!Array.isArray(options)) {
    return []
  }
  return options
    .map((item) => {
      if (item && typeof item === 'object') {
        const value = item.value ?? item.label
        return {
          label: `${item.label ?? value ?? ''}`,
          value: value
        }
      }
      return {
        label: `${item ?? ''}`,
        value: item
      }
    })
    .filter(item => `${item.label}`.trim() !== '')
}

const normalizeSchemaField = (field, index) => {
  const key = `${field?.key ?? ''}`.trim()
  const fallbackKey = key || `field_${index + 1}`
  return {
    key: fallbackKey,
    label: `${field?.label ?? fallbackKey}`.trim() || fallbackKey,
    type: normalizeFieldType(field?.type),
    required: !!field?.required,
    placeholder: `${field?.placeholder ?? ''}`,
    defaultValue: field?.defaultValue,
    options: normalizeFieldOptions(field?.options)
  }
}

const getStepAttrObject = (step) => {
  const raw = normalizeObject(step?.attr, {})
  return raw && typeof raw === 'object' ? raw : {}
}

const normalizePath = (path) => `${path ?? ''}`.trim().replace(/^attr\./, '')

const getValueByPath = (root, path) => {
  const normalizedPath = normalizePath(path)
  if (!normalizedPath) {
    return undefined
  }
  const parts = normalizedPath.split('.').filter(Boolean)
  let current = root

  for (let i = 0; i < parts.length; i++) {
    const part = parts[i]
    if (Array.isArray(current)) {
      const index = Number(part)
      if (!Number.isInteger(index) || index < 0 || index >= current.length) {
        return undefined
      }
      current = current[index]
      continue
    }
    if (!current || typeof current !== 'object' || !(part in current)) {
      return undefined
    }
    current = current[part]
  }
  return current
}

const setValueByPath = (target, path, value) => {
  const normalizedPath = normalizePath(path)
  if (!normalizedPath) {
    return
  }
  const parts = normalizedPath.split('.').filter(Boolean)
  if (parts.length === 0) {
    return
  }

  let current = target
  for (let i = 0; i < parts.length; i++) {
    const part = parts[i]
    const isLast = i === parts.length - 1
    if (isLast) {
      current[part] = value
      return
    }
    if (!current[part] || typeof current[part] !== 'object' || Array.isArray(current[part])) {
      current[part] = {}
    }
    current = current[part]
  }
}

const normalizeNumberValue = (value) => {
  if (value === null || value === undefined || value === '') {
    return undefined
  }
  const num = Number(value)
  if (!Number.isFinite(num)) {
    return undefined
  }
  return num
}

const normalizeBooleanValue = (value) => {
  if (typeof value === 'boolean') {
    return value
  }
  const text = `${value ?? ''}`.trim().toLowerCase()
  if (text === 'true' || text === '1') {
    return true
  }
  if (text === 'false' || text === '0' || text === '') {
    return false
  }
  return !!value
}

const normalizeCheckboxValue = (value) => {
  if (Array.isArray(value)) {
    return value
  }
  if (value === null || value === undefined || value === '') {
    return []
  }
  if (typeof value === 'string') {
    const trimmed = value.trim()
    if (!trimmed) {
      return []
    }
    try {
      const parsed = JSON.parse(trimmed)
      if (Array.isArray(parsed)) {
        return parsed
      }
    } catch (e) {
      // ignore json parse error and fallback to comma split
    }
    return trimmed.split(',').map(item => item.trim()).filter(Boolean)
  }
  return [value]
}

const normalizeFieldValueByType = (value, field) => {
  switch (field.type) {
    case 'number':
      return normalizeNumberValue(value)
    case 'switch':
      return normalizeBooleanValue(value)
    case 'checkbox':
      return normalizeCheckboxValue(value)
    case 'date':
      return value === null || value === undefined ? '' : `${value}`
    default:
      return value === null || value === undefined ? '' : value
  }
}

const runtimeFormFields = computed(() => {
  if (!selectedStep.value) {
    return []
  }
  const schema = normalizeObject(selectedStep.value.formSchema, {})
  if (!schema || typeof schema !== 'object' || !Array.isArray(schema.fields)) {
    return []
  }
  return schema.fields.map((field, index) => normalizeSchemaField(field, index))
})

const decisionEdges = computed(() => {
  if (!selectedStep.value) {
    return []
  }
  return getDecisionEdgesByNode(selectedStep.value.nodeID)
})

const decisionOptions = computed(() => mapDecisionEdgeOptions(decisionEdges.value))

const hasExpressionDecision = computed(() => {
  return decisionEdges.value.some(edge => `${edge?.data?.expression ?? ''}`.trim() !== '')
})

const extractExpressionInputKeys = (edges = []) => {
  const keySet = new Set()
  const keys = []

  edges.forEach((edge) => {
    const expression = `${edge?.data?.expression ?? ''}`.trim()
    if (!expression) {
      return
    }
    const regex = /(?:^|[\s(])([a-zA-Z_][\w.]*)\s*(?:==|!=|>=|<=|>|<)/g
    let match = regex.exec(expression)
    while (match) {
      const rawKey = `${match[1] ?? ''}`.trim()
      const key = normalizePath(rawKey)
      if (key && !keySet.has(key)) {
        keySet.add(key)
        keys.push(key)
      }
      match = regex.exec(expression)
    }
  })

  return keys
}

const expressionInputKeys = computed(() => extractExpressionInputKeys(decisionEdges.value))

const branchControlType = computed(() => {
  if (decisionEdges.value.length === 0) {
    return 'none'
  }
  if (hasExpressionDecision.value) {
    return 'expression'
  }
  if (decisionOptions.value.length > 0) {
    return 'logic'
  }
  return 'none'
})

const buildInitialRuntimeFormModel = (step) => {
  const sourceAttr = getStepAttrObject(step)
  const result = {}

  runtimeFormFields.value.forEach((field) => {
    const attrValue = getValueByPath(sourceAttr, field.key)
    const sourceValue = attrValue !== undefined ? attrValue : field.defaultValue
    result[field.key] = normalizeFieldValueByType(sourceValue, field)
  })

  return result
}

const buildInitialExpressionInputModel = (step) => {
  const sourceAttr = getStepAttrObject(step)
  const result = {}

  expressionInputKeys.value.forEach((key) => {
    const value = getValueByPath(sourceAttr, key)
    result[key] = normalizeNumberValue(value)
  })

  return result
}

const buildFieldLabel = (field) => {
  const title = `${field.label || field.key}`.trim() || field.key
  return field.required ? `${title} *` : title
}

const getFieldPlaceholder = (field) => {
  if (`${field.placeholder ?? ''}`.trim()) {
    return field.placeholder
  }
  return `请输入${field.label || field.key}`
}

const isRequiredFieldEmpty = (field, value) => {
  switch (field.type) {
    case 'number':
      return value === undefined || value === null || value === ''
    case 'checkbox':
      return !Array.isArray(value) || value.length === 0
    case 'switch':
      return value === undefined || value === null
    default:
      return `${value ?? ''}`.trim() === ''
  }
}

const validateRuntimeInput = () => {
  for (let i = 0; i < runtimeFormFields.value.length; i++) {
    const field = runtimeFormFields.value[i]
    if (!field.required) {
      continue
    }
    const value = runtimeFormModel.value[field.key]
    if (isRequiredFieldEmpty(field, value)) {
      ElMessage.warning(`${field.label || field.key}不能为空`)
      return false
    }
  }

  if (branchControlType.value === 'expression') {
    for (let i = 0; i < expressionInputKeys.value.length; i++) {
      const key = expressionInputKeys.value[i]
      const value = expressionInputModel.value[key]
      if (value === undefined || value === null || value === '') {
        ElMessage.warning(`请填写条件键 ${key} 的数值`)
        return false
      }
    }
  }

  return true
}

const buildSubmitAttr = () => {
  const payload = {}

  runtimeFormFields.value.forEach((field) => {
    const value = runtimeFormModel.value[field.key]
    if (value === undefined) {
      return
    }
    setValueByPath(payload, field.key, value)
  })

  if (branchControlType.value === 'expression') {
    expressionInputKeys.value.forEach((key) => {
      const value = expressionInputModel.value[key]
      if (value === undefined || value === null || value === '') {
        return
      }
      setValueByPath(payload, key, value)
    })
  }

  return payload
}

const loadGraphByStep = async (step) => {
  const uuid = normalizeGraphUUID(step?.flowUUID)
  if (!uuid) {
    graphInfo.value = null
    graphUUID.value = ''
    return
  }
  if (uuid === graphUUID.value && graphInfo.value) {
    return
  }
  const res = await findGraph({ uuid })
  if (res.code === 0 && res.data?.reflow?.nodes) {
    graphInfo.value = res.data.reflow
    graphUUID.value = uuid
  }
}

const loadUserOptions = async () => {
  if (userOptions.value.length > 0) {
    return
  }
  const res = await getUserList({
    page: 1,
    pageSize: 999
  })
  if (res.code === 0) {
    userOptions.value = res.data?.list || []
  }
}

const getStep = async () => {
  const res = await getTransitionExampleStep({
    workUUID: route.params.workUUID
  })
  if (res.code === 0) {
    steps.value = res.data.step || []
    if (activeSteps.value.length > 0) {
      if (!activeSteps.value.some(item => item.ID === activeStepID.value)) {
        activeStepID.value = activeSteps.value[0].ID
      }
    } else {
      activeStepID.value = 0
    }
  }
}

watch(selectedStep, async (val) => {
  if (!val) {
    runtimeFormModel.value = {}
    expressionInputModel.value = {}
    decisionLogicValue.value = ''
    comment.value = ''
    return
  }

  await loadGraphByStep(val)

  runtimeFormModel.value = buildInitialRuntimeFormModel(val)
  expressionInputModel.value = buildInitialExpressionInputModel(val)

  if (branchControlType.value !== 'logic') {
    decisionLogicValue.value = ''
  } else if (decisionOptions.value.length === 1) {
    decisionLogicValue.value = decisionOptions.value[0].value
  } else {
    const currentLogic = `${val.logic ?? ''}`.trim()
    const matched = decisionOptions.value.find(item => item.value === currentLogic)
    decisionLogicValue.value = matched ? matched.value : (decisionOptions.value[0]?.value || '')
  }
}, { immediate: true })

const next = async (action, customLogic = undefined) => {
  if (!selectedStep.value) {
    ElMessage.warning('没有可办理节点')
    return
  }

  if (!validateRuntimeInput()) {
    return
  }

  const attr = buildSubmitAttr()
  const finalLogic = customLogic !== undefined
    ? customLogic
    : (action === 'reject' ? '' : (branchControlType.value === 'logic' ? decisionLogicValue.value : ''))

  if (action !== 'reject' && branchControlType.value === 'logic' && finalLogic === '') {
    ElMessage.warning('请选择决策分支')
    return
  }

  submitting.value = true
  const res = await getTransitionExampleNext({
    stepID: selectedStep.value.ID,
    workUUID: route.params.workUUID,
    nodeID: selectedStep.value.nodeID,
    attr,
    logic: finalLogic,
    comment: comment.value,
    action
  })
  submitting.value = false

  if (res.code === 0) {
    ElMessage.success('操作成功')
    await getStep()
  }
}

const submitDecision = async () => {
  if (branchControlType.value !== 'logic') {
    await next('approve')
    return
  }
  if (decisionLogicValue.value === '') {
    ElMessage.warning('请选择决策分支')
    return
  }
  await next('approve', decisionLogicValue.value)
}

const rollback = async () => {
  if (!selectedStep.value) {
    ElMessage.warning('请选择活动节点')
    return
  }
  rollingBack.value = true
  const res = await rollbackTransitionExample({
    stepID: selectedStep.value.ID,
    workUUID: route.params.workUUID,
    targetStepID: rollbackTargetStepID.value,
    reason: comment.value
  })
  rollingBack.value = false

  if (res.code === 0) {
    ElMessage.success('回退成功')
    rollbackTargetStepID.value = undefined
    await getStep()
  }
}

const bootstrap = async () => {
  await Promise.all([
    loadUserOptions(),
    getStep()
  ])
}

bootstrap()
</script>

<style scoped>
.h-full {
  height: calc(100vh - 200px);
  overflow: auto;
}
</style>
