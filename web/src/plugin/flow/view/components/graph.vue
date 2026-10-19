<template>
  <div class="h-full flex flex-col">
    <div class="flex justify-between mb-2">
      <div class="gva-flow-tool-bar">
        <span @click="copy">复制(ctrl+c)</span>
        <span @click="cut">剪切(ctrl+x)</span>
        <span @click="paste">粘贴(ctrl+v)</span>
        <span @click="undo">撤销(ctrl+z)</span>
        <span @click="redo">重做(ctrl+shift+z)</span>
        <span @click="del">删除(delete)</span>
        <span @click="selectAll">全选(ctrl+a)</span>
        <span @click="exportSVG">导出SVG</span>
        <span @click="exportPNG">导出PNG</span>
        <span @click="exportJPG">导出JPG</span>
      </div>
      <el-button type="primary" @click="save">
        保存
      </el-button>
    </div>
    <div class="h-full flex gap-2">
      <div ref="stencilRef" class="w-52 h-full relative bg-white border border-solid border-gray-200" />
      <div ref="graphContainerRef" class="flex-1 h-full bg-white border border-solid border-gray-200" />
      <el-drawer
          :title="drawerType === 'edge' ? '连线属性' : '节点属性'"
          v-model="drawerVisible"
          direction="rtl"
          size="40%"
          :close-on-press-escape="false"
          :show-close="false"
      >
        <el-form v-if="drawerType === 'node'" label-position="top">
          <el-form-item label="节点ID">
            {{nodeData.nodeId}}
          </el-form-item>
          <el-form-item label="节点类型">
            {{nodeData.shape}}
          </el-form-item>
          <el-form-item label="节点名称">
            <el-input v-model="nodeData.title" />
          </el-form-item>
          <el-form-item label="节点描述">
            <el-input v-model="nodeData.description" />
          </el-form-item>
          <template v-if="nodeData.shape === 'decision-node'">
            <el-form-item label="一键生成分支">
              <div class="flex gap-2">
                <el-button size="small" type="primary" plain @click="createDecisionBranchNodes('approve')">生成审批分支节点</el-button>
                <el-button size="small" type="primary" plain @click="createDecisionBranchNodes('bool')">生成布尔分支节点</el-button>
                <el-button size="small" type="primary" plain @click="createDecisionBranchNodes('condition')">生成条件分支节点</el-button>
              </div>
            </el-form-item>
            <el-form-item label="分支模板">
              <div class="flex gap-2">
                <el-button size="small" plain @click="applyDecisionTemplate('approve')">审批模板(同意/拒绝)</el-button>
                <el-button size="small" plain @click="applyDecisionTemplate('bool')">布尔模板(true/false)</el-button>
                <el-button size="small" plain @click="applyDecisionTemplate('condition')">条件模板(金额>=1000)</el-button>
              </div>
            </el-form-item>
            <el-form-item>
              <el-text type="info">决策分支配置在连线上，双击连线可编辑“分支名称/逻辑值/条件表达式”。</el-text>
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'event-node'">
            <el-form-item label="办理人模式">
              <el-select v-model="nodeData.assigneeMode" style="width:100%">
                <el-option label="发起时指定" value="start" />
                <el-option label="固定办理人" value="fixed" />
                <el-option label="发起人办理" value="initiator" />
              </el-select>
            </el-form-item>
            <el-form-item
              v-if="nodeData.assigneeMode !== 'initiator'"
              :label="nodeData.assigneeMode === 'start' ? '发起时默认办理人(可选)' : '默认办理人'"
            >
              <el-select v-model="nodeData.assignee" multiple filterable clearable style="width:100%">
                <el-option
                  v-for="item in userOptions"
                  :key="item.ID"
                  :label="`${item.nickName || item.userName}(${item.ID})`"
                  :value="item.ID"
                />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-text type="info">
                {{
                  nodeData.assigneeMode === 'start'
                    ? '发起流程时可为该节点指定办理人；未指定时会回退到默认办理人，再回退到发起人。'
                    : (nodeData.assigneeMode === 'fixed'
                      ? '固定办理人默认使用本节点配置，也可在发起流程时通过节点办理人参数覆盖。'
                      : '发起人办理：该节点直接由流程发起人处理。')
                }}
              </el-text>
            </el-form-item>
            <el-form-item label="允许回退">
              <el-switch v-model="nodeData.allowRollback" />
            </el-form-item>
            <el-form-item label="节点表单配置">
              <el-radio-group v-model="nodeData.formSchemaMode">
                <el-radio-button label="designer">可视化配置</el-radio-button>
                <el-radio-button label="json">JSON高级模式</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <template v-if="nodeData.formSchemaMode === 'designer'">
              <div class="mb-2 flex gap-2">
                <el-button type="primary" plain size="small" @click="addFormField">新增字段</el-button>
                <el-button size="small" @click="clearFormFields">清空字段</el-button>
              </div>
              <el-empty v-if="nodeData.formFields.length === 0" description="未配置字段，点击“新增字段”开始" :image-size="80" />
              <el-table v-else :data="nodeData.formFields" size="small" border>
                <el-table-column label="字段键" min-width="120">
                  <template #default="scope">
                    <el-input v-model="scope.row.key" placeholder="如 reason" />
                  </template>
                </el-table-column>
                <el-table-column label="字段名" min-width="120">
                  <template #default="scope">
                    <el-input v-model="scope.row.label" placeholder="如 请假原因" />
                  </template>
                </el-table-column>
                <el-table-column label="类型" min-width="120">
                  <template #default="scope">
                    <el-select v-model="scope.row.type" style="width:100%">
                      <el-option
                        v-for="item in fieldTypeOptions"
                        :key="item.value"
                        :label="item.label"
                        :value="item.value"
                      />
                    </el-select>
                  </template>
                </el-table-column>
                <el-table-column label="必填" width="70" align="center">
                  <template #default="scope">
                    <el-switch v-model="scope.row.required" />
                  </template>
                </el-table-column>
                <el-table-column label="占位提示" min-width="140">
                  <template #default="scope">
                    <el-input v-model="scope.row.placeholder" placeholder="placeholder" />
                  </template>
                </el-table-column>
                <el-table-column label="默认值" min-width="120">
                  <template #default="scope">
                    <el-input v-model="scope.row.defaultValue" placeholder="默认值" />
                  </template>
                </el-table-column>
                <el-table-column label="选项(逗号分隔)" min-width="160">
                  <template #default="scope">
                    <el-input
                      v-model="scope.row.optionsText"
                      :disabled="!needOptions(scope.row.type)"
                      placeholder="如 同意,拒绝"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="70" align="center" fixed="right">
                  <template #default="scope">
                    <el-button link type="danger" @click="removeFormField(scope.$index)">删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </template>
            <el-form-item v-else label="节点表单(JSON)">
              <el-input
                v-model="nodeData.formSchemaText"
                type="textarea"
                :rows="10"
                placeholder='例如：{"fields":[{"key":"reason","label":"请假原因","type":"text","required":true}]}'
              />
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'http-node'">
            <el-form-item label="请求方法">
              <el-select v-model="nodeData.httpMethod" style="width:100%">
                <el-option label="GET" value="GET" />
                <el-option label="POST" value="POST" />
                <el-option label="PUT" value="PUT" />
                <el-option label="PATCH" value="PATCH" />
                <el-option label="DELETE" value="DELETE" />
              </el-select>
            </el-form-item>
            <el-form-item label="请求URL">
              <el-input v-model="nodeData.httpURL" placeholder="如 https://api.example.com/user/{{userId}}" />
            </el-form-item>
            <el-form-item label="超时(ms)">
              <el-input-number v-model="nodeData.httpTimeoutMs" :min="1000" :step="1000" />
            </el-form-item>
            <el-form-item label="Headers(JSON对象)">
              <el-input v-model="nodeData.httpHeadersText" type="textarea" :rows="4" placeholder='如 {"Authorization":"Bearer {{token}}"}' />
            </el-form-item>
            <el-form-item label="Query参数(JSON对象)">
              <el-input v-model="nodeData.httpQueryText" type="textarea" :rows="4" placeholder='如 {"uid":"{{userId}}"}' />
            </el-form-item>
            <el-form-item label="Body类型">
              <el-select v-model="nodeData.httpBodyType" style="width:100%">
                <el-option label="无" value="none" />
                <el-option label="JSON" value="json" />
                <el-option label="文本" value="text" />
              </el-select>
            </el-form-item>
            <el-form-item v-if="nodeData.httpBodyType !== 'none'" label="Body内容">
              <el-input
                v-model="nodeData.httpBodyText"
                type="textarea"
                :rows="6"
                :placeholder="httpBodyPlaceholder"
              />
            </el-form-item>
            <el-form-item label="结果提取路径(resultPath)">
              <el-input v-model="nodeData.httpResultPath" placeholder="如 body.data.token (留空默认返回body)" />
            </el-form-item>
            <el-form-item label="结果存储键(resultKey)">
              <el-input v-model="nodeData.httpResultKey" placeholder="如 httpResult" />
            </el-form-item>
            <el-form-item>
              <el-text type="info">支持模板变量: `&#123;&#123;field&#125;&#125;`、`&#123;&#123;nested.field&#125;&#125;`，提取路径支持 `body.data.0.id`。</el-text>
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'script-node'">
            <el-form-item label="执行器">
              <el-select v-model="nodeData.scriptRunner" style="width:100%">
                <el-option label="auto(自动)" value="auto" />
                <el-option label="powershell" value="powershell" />
                <el-option label="pwsh" value="pwsh" />
                <el-option label="cmd" value="cmd" />
                <el-option label="bash" value="bash" />
                <el-option label="sh" value="sh" />
              </el-select>
            </el-form-item>
            <el-form-item label="超时(ms)">
              <el-input-number v-model="nodeData.scriptTimeoutMs" :min="1000" :step="1000" />
            </el-form-item>
            <el-form-item label="输出格式">
              <el-select v-model="nodeData.scriptOutputType" style="width:100%">
                <el-option label="auto" value="auto" />
                <el-option label="json" value="json" />
                <el-option label="text" value="text" />
              </el-select>
            </el-form-item>
            <el-form-item label="脚本内容">
              <el-input v-model="nodeData.scriptContent" type="textarea" :rows="8" placeholder='如 echo "{\"ok\":true,\"name\":\"{{userName}}\"}"' />
            </el-form-item>
            <el-form-item label="环境变量(JSON对象)">
              <el-input v-model="nodeData.scriptEnvText" type="textarea" :rows="4" placeholder='如 {"TOKEN":"{{token}}"}' />
            </el-form-item>
            <el-form-item label="工作目录(可选)">
              <el-input v-model="nodeData.scriptWorkDir" placeholder="如 /app/workdir 或 C:\\workdir" />
            </el-form-item>
            <el-form-item label="结果提取路径(resultPath)">
              <el-input v-model="nodeData.scriptResultPath" placeholder="如 data.value (留空返回完整输出)" />
            </el-form-item>
            <el-form-item label="结果存储键(resultKey)">
              <el-input v-model="nodeData.scriptResultKey" placeholder="如 scriptResult" />
            </el-form-item>
            <el-form-item>
              <el-text type="info">脚本可读取环境变量 `FLOW_INPUT_JSON`，也支持 `&#123;&#123;field&#125;&#125;` 模板替换。</el-text>
            </el-form-item>
          </template>
        </el-form>
        <el-form v-else label-position="top">
          <el-form-item label="连线ID">
            {{ edgeData.edgeId }}
          </el-form-item>
          <el-form-item label="来源节点">
            {{ edgeData.sourceTitle || edgeData.sourceId }} ({{ edgeData.sourceId }})
          </el-form-item>
          <el-form-item label="目标节点">
            {{ edgeData.targetId }}
          </el-form-item>
          <el-form-item label="分支名称(可选)">
            <el-input v-model="edgeData.title" placeholder="如 同意分支" />
          </el-form-item>
          <el-form-item label="分支逻辑值">
            <el-input v-model="edgeData.logic" placeholder="如 approve / reject / true / false" />
          </el-form-item>
          <el-form-item label="条件表达式(可选)">
            <el-input v-model="edgeData.expression" placeholder="如 (amount >= 1000 AND days > 3) OR urgent == true" />
            <el-text type="info">支持 AND/OR、括号与比较符: `== != > >= < <=`，表达式用于自动分支匹配。</el-text>
          </el-form-item>
          <el-form-item v-if="edgeData.sourceShape === 'decision-node'">
            <div class="flex gap-2">
              <el-button size="small" plain @click="quickSetEdgeLogic('approve', '同意')">同意</el-button>
              <el-button size="small" plain @click="quickSetEdgeLogic('reject', '拒绝')">拒绝</el-button>
              <el-button size="small" plain @click="quickSetEdgeLogic('true', '是')">是</el-button>
              <el-button size="small" plain @click="quickSetEdgeLogic('false', '否')">否</el-button>
              <el-button size="small" plain @click="quickSetEdgeExpression('(amount >= 1000 AND days > 3) OR urgent == true', '复杂条件')">条件示例</el-button>
            </div>
          </el-form-item>
          <el-form-item label="描述">
            <el-input v-model="edgeData.description" type="textarea" :rows="3" />
          </el-form-item>
        </el-form>

        <template #header>
          <div class="flex justify-between items-center">
            <span class="text-lg">{{ drawerType === 'edge' ? '连线属性' : '节点属性' }}</span>
            <div>
              <el-button @click="closeDialog">取 消</el-button>
              <el-button
                  type="primary"
                  @click="enterDialog"
              >确 定</el-button>
            </div>
          </div>
        </template>


      </el-drawer>
    </div>
  </div>

</template>

<script setup>

import {RegisterNodes} from "@/plugin/flow/view/components/node";

defineOptions({
  name: 'FlowGraph'
})


const props = defineProps({
  flowUUID: {
    type: String,
    required: true
  }
})

import {computed, onMounted, ref} from "vue";
import {Graph, Shape} from "@antv/x6";
import {Selection} from "@antv/x6-plugin-selection";
import {Snapline} from "@antv/x6-plugin-snapline";
import {Keyboard} from "@antv/x6-plugin-keyboard";
import {Clipboard} from "@antv/x6-plugin-clipboard";
import {History} from "@antv/x6-plugin-history";
import {Stencil} from "@antv/x6-plugin-stencil";
import { Export } from '@antv/x6-plugin-export'
import {RegisterEvent} from "@/plugin/flow/view/components/event";
import {findGraph, saveGraph} from "@/plugin/flow/api/flow";
import {ElMessage} from "element-plus";
import {getUserList} from "@/api/user";

const graphContainerRef = ref()

const graphRef = ref()

const stencilRef = ref()

const drawerVisible = ref(false)
const userOptions = ref([])

const fieldTypeOptions = [
  { label: '单行文本', value: 'text' },
  { label: '多行文本', value: 'textarea' },
  { label: '数字', value: 'number' },
  { label: '下拉选择', value: 'select' },
  { label: '单选', value: 'radio' },
  { label: '多选', value: 'checkbox' },
  { label: '开关', value: 'switch' },
  { label: '日期', value: 'date' }
]

const needOptions = (type) => ['select', 'radio', 'checkbox'].includes(type)

const createEmptyFormField = () => ({
  key: '',
  label: '',
  type: 'text',
  required: false,
  placeholder: '',
  defaultValue: '',
  optionsText: ''
})

const normalizeOptionText = (options) => {
  if (!Array.isArray(options)) {
    return ''
  }
  return options.map(item => {
    if (item && typeof item === 'object') {
      return `${item.label ?? item.value ?? ''}`
    }
    return `${item ?? ''}`
  }).filter(Boolean).join(',')
}

const normalizeFieldFromSchema = (field) => ({
  key: `${field?.key ?? ''}`,
  label: `${field?.label ?? ''}`,
  type: `${field?.type ?? 'text'}`,
  required: !!field?.required,
  placeholder: `${field?.placeholder ?? ''}`,
  defaultValue: field?.defaultValue ?? '',
  optionsText: normalizeOptionText(field?.options)
})

const parseOptionsText = (text) => {
  const value = `${text ?? ''}`.trim()
  if (!value) {
    return []
  }
  return value.split(',').map(item => item.trim()).filter(Boolean).map(item => ({
    label: item,
    value: item
  }))
}

const normalizeFormSchema = (rawSchema) => {
  if (!rawSchema) {
    return {}
  }
  if (typeof rawSchema === 'string') {
    try {
      return JSON.parse(rawSchema)
    } catch (e) {
      return {}
    }
  }
  return rawSchema
}

const normalizeObject = (rawValue) => {
  if (!rawValue) {
    return {}
  }
  if (typeof rawValue === 'string') {
    try {
      const parsed = JSON.parse(rawValue)
      return parsed && typeof parsed === 'object' ? parsed : {}
    } catch (e) {
      return {}
    }
  }
  return typeof rawValue === 'object' ? rawValue : {}
}

const toPrettyJSONText = (value, fallback = '{}') => {
  if (value === null || value === undefined || value === '') {
    return fallback
  }
  if (typeof value === 'string') {
    try {
      const parsed = JSON.parse(value)
      return JSON.stringify(parsed, null, 2)
    } catch (e) {
      return value
    }
  }
  try {
    return JSON.stringify(value, null, 2)
  } catch (e) {
    return fallback
  }
}

const parseObjectText = (text, label) => {
  const raw = `${text ?? ''}`.trim()
  if (!raw) {
    return { data: {} }
  }
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return { error: `${label}必须是JSON对象` }
    }
    return { data: parsed }
  } catch (e) {
    return { error: `${label}JSON格式错误` }
  }
}

const parseJSONText = (text, label) => {
  const raw = `${text ?? ''}`.trim()
  if (!raw) {
    return { data: {} }
  }
  try {
    return { data: JSON.parse(raw) }
  } catch (e) {
    return { error: `${label}JSON格式错误` }
  }
}

const schemaToFormFields = (schema) => {
  const formSchema = normalizeFormSchema(schema)
  if (!formSchema || typeof formSchema !== 'object') {
    return []
  }
  if (!Array.isArray(formSchema.fields)) {
    return []
  }
  return formSchema.fields.map(item => normalizeFieldFromSchema(item))
}

const buildSchemaFromFormFields = (fields) => {
  const cleanFields = []
  const keySet = new Set()
  for (let i = 0; i < fields.length; i++) {
    const field = fields[i]
    const key = `${field.key ?? ''}`.trim()
    const label = `${field.label ?? ''}`.trim()
    if (!key) {
      return { error: `第${i + 1}行字段键不能为空` }
    }
    if (keySet.has(key)) {
      return { error: `字段键重复: ${key}` }
    }
    keySet.add(key)
    const type = `${field.type ?? 'text'}`.trim() || 'text'
    const item = {
      key,
      label: label || key,
      type,
      required: !!field.required,
      placeholder: `${field.placeholder ?? ''}`.trim(),
      defaultValue: field.defaultValue ?? ''
    }
    if (needOptions(type)) {
      const options = parseOptionsText(field.optionsText)
      if (options.length === 0) {
        return { error: `第${i + 1}行为选项类型，必须配置选项` }
      }
      item.options = options
    }
    cleanFields.push(item)
  }
  if (cleanFields.length === 0) {
    return { schema: {} }
  }
  return {
    schema: {
      fields: cleanFields
    }
  }
}

const addFormField = () => {
  nodeData.value.formFields.push(createEmptyFormField())
}

const removeFormField = (index) => {
  nodeData.value.formFields.splice(index, 1)
}

const clearFormFields = () => {
  nodeData.value.formFields = []
}

const quickSetEdgeLogic = (logic, title) => {
  edgeData.value.logic = logic
  edgeData.value.expression = ''
  if (!edgeData.value.title) {
    edgeData.value.title = title
  }
}

const quickSetEdgeExpression = (expression, title) => {
  edgeData.value.logic = ''
  edgeData.value.expression = expression
  if (!edgeData.value.title) {
    edgeData.value.title = title
  }
}

const getDecisionTemplateMap = (template) => {
  if (template === 'condition') {
    return [
      { logic: '', title: '复杂条件', expression: '(amount >= 1000 AND days > 3) OR urgent == true' },
      { logic: '', title: '其他', expression: '' }
    ]
  }
  if (template === 'bool') {
    return [
      { logic: 'true', title: '是', expression: '' },
      { logic: 'false', title: '否', expression: '' }
    ]
  }
  return [
    { logic: 'approve', title: '同意', expression: '' },
    { logic: 'reject', title: '拒绝', expression: '' }
  ]
}

const createEventNodeData = (name, title) => ({
  name,
  title,
  description: '',
  assigneeMode: 'start',
  assignee: [],
  allowRollback: true,
  formSchema: {}
})

const getPortIdByGroup = (node, group) => {
  if (!node || typeof node.getPorts !== 'function') {
    return ''
  }
  const ports = node.getPorts() || []
  if (ports.length === 0) {
    return ''
  }
  const target = ports.find(item => item.group === group)
  return target?.id || ports[0]?.id || ''
}

const buildDefaultEdgeData = (patch = {}) => ({
  name: 'edge',
  edgeId: '',
  title: '',
  description: '',
  logic: '',
  expression: '',
  ...patch
})

const buildDefaultEdgeStyle = () => ({
  router: 'manhattan',
  connector: {
    name: 'rounded',
    args: {
      radius: 8,
    },
  },
  attrs: {
    line: {
      stroke: '#1890ff',
      strokeDasharray: 5,
      targetMarker: {
        name: 'classic',
        size: 8,
      },
      style: {
        animation: 'ant-line 45s infinite linear',
      },
    },
  },
  zIndex: 0,
})

const createDecisionBranchNodes = (template) => {
  const decisionNodeID = nodeData.value.nodeId
  if (!decisionNodeID) {
    return
  }
  const decisionNode = graphRef.value.getCellById(decisionNodeID)
  if (!decisionNode) {
    return
  }
  const outgoingEdges = graphRef.value.getOutgoingEdges(decisionNodeID) || []
  if (outgoingEdges.length > 0) {
    ElMessage.warning('该决策节点已有外连线，请先清理后再一键生成')
    return
  }
  const templateMap = getDecisionTemplateMap(template)
  const position = decisionNode.getPosition()
  const size = decisionNode.getSize()
  const baseX = position.x + (size?.width || 56) + 140
  const startY = position.y - ((templateMap.length - 1) * 160) / 2
  const suffix = Date.now()
  const createdNodes = templateMap.map((item, index) => {
    const title = `${item.title}节点`
    const eventNode = graphRef.value.createNode({
      shape: 'event-node',
      x: baseX,
      y: startY + index * 160,
      label: title,
      data: createEventNodeData(`event_${template}_${suffix}_${index + 1}`, title)
    })
    graphRef.value.addNode(eventNode)
    return eventNode
  })
  createdNodes.forEach((targetNode, index) => {
    const branch = templateMap[index]
    const sourcePort = getPortIdByGroup(decisionNode, 'right')
    const targetPort = getPortIdByGroup(targetNode, 'left')
    graphRef.value.addEdge({
      shape: 'edge',
      ...buildDefaultEdgeStyle(),
      source: sourcePort ? { cell: decisionNodeID, port: sourcePort } : { cell: decisionNodeID },
      target: targetPort ? { cell: targetNode.id, port: targetPort } : { cell: targetNode.id },
      data: buildDefaultEdgeData({
        title: branch.title,
        logic: branch.logic,
        expression: branch.expression || ''
      })
    })
  })
  graphRef.value.cleanSelection()
  graphRef.value.select(createdNodes)
  ElMessage.success('已生成分支节点和连线')
}

const applyDecisionTemplate = (template) => {
  const decisionNodeID = nodeData.value.nodeId
  if (!decisionNodeID) {
    return
  }
  const edges = graphRef.value.getOutgoingEdges(decisionNodeID) || []
  if (edges.length !== 2) {
    ElMessage.warning('模板需要决策节点恰好有两条外连线')
    return
  }
  const sortedEdges = [...edges].sort((a, b) => `${a.id}`.localeCompare(`${b.id}`))
  const templateMap = getDecisionTemplateMap(template)
  sortedEdges.forEach((edge, index) => {
    const source = edge.getData() || {}
    edge.setData({
      ...source,
      logic: templateMap[index].logic,
      title: templateMap[index].title,
      expression: templateMap[index].expression || ''
    })
  })
  ElMessage.success('分支模板应用成功')
}


const save = async () => {
  const graphJSON = graphRef.value.toJSON();  // 获取node属性
  const req = {}
  req.flowUUID = props.flowUUID
  const nodes = []
  const edges = []
  graphJSON.cells.forEach((item) => {
      if (item.shape === 'edge') {
        edges.push(item)
      }else{
        nodes.push(item)
      }
  })
  req.nodes = nodes
  req.edges = edges
  const res = await saveGraph(req)
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: '保存成功'
    })
  }
}

const repairDecisionEdgePorts = () => {
  const edges = graphRef.value.getEdges() || []
  edges.forEach((edge) => {
    const sourceId = edge.getSourceCellId?.() || ''
    const targetId = edge.getTargetCellId?.() || ''
    if (!sourceId || !targetId) {
      return
    }
    const sourceNode = graphRef.value.getCellById(sourceId)
    const targetNode = graphRef.value.getCellById(targetId)
    if (!sourceNode || !targetNode || sourceNode.shape !== 'decision-node') {
      return
    }

    const source = edge.getSource() || {}
    const target = edge.getTarget() || {}
    const nextSourcePort = source.port || getPortIdByGroup(sourceNode, 'right')
    const nextTargetPort = target.port || getPortIdByGroup(targetNode, 'left')

    if (!source.port && nextSourcePort) {
      edge.setSource({ cell: sourceId, port: nextSourcePort })
    }
    if (!target.port && nextTargetPort) {
      edge.setTarget({ cell: targetId, port: nextTargetPort })
    }
  })
}

const getGraph = async () => {
  const res = await findGraph({uuid: props.flowUUID})
    if (res.code === 0 && res.data.reflow.ID) {
      const jsonData = {
        cells:[]
      }
      const reflow = res.data.reflow
      reflow.edges.forEach((item) => {
        jsonData.cells.push(item)
      })
      reflow.nodes.forEach((item) => {
        jsonData.cells.push(item)
      })
      console.log(jsonData)
      graphRef.value.fromJSON(jsonData)
      repairDecisionEdgePorts()
    }
}


const copy= () => {
  const cells = graphRef.value.getSelectedCells()
  if (cells.length) {
    graphRef.value.copy(cells)
  }
}
const cut = () => {
  const cells = graphRef.value.getSelectedCells()
  if (cells.length) {
    graphRef.value.cut(cells)
  }
}
const paste = () => {
  if (!graphRef.value.isClipboardEmpty()) {
    const cells = graphRef.value.paste({ offset: 32 })
    graphRef.value.cleanSelection()
    graphRef.value.select(cells)
  }
}

const selectAll = () => {
  const nodes = graphRef.value.getNodes()
  if (nodes) {
    graphRef.value.select(nodes)
  }
}
const undo = () => {
  if (graphRef.value.canUndo()) {
    graphRef.value.undo()
  }
}
const redo = () => {
  if (graphRef.value.canRedo()) {
    graphRef.value.redo()
  }
}
const del = () =>{
  const cells = graphRef.value.getSelectedCells()
  if (cells.length) {
    graphRef.value.removeCells(cells)
  }
}

const buildDefaultNodeData = () => ({
  nodeId: '',
  shape: '',
  name: '',
  title: '',
  description: '',
  assigneeMode: 'start',
  assignee: [],
  allowRollback: true,
  formSchemaMode: 'designer',
  formSchemaText: '',
  formFields: [],
  httpMethod: 'GET',
  httpURL: '',
  httpTimeoutMs: 15000,
  httpHeadersText: '{}',
  httpQueryText: '{}',
  httpBodyType: 'json',
  httpBodyText: '{}',
  httpResultPath: '',
  httpResultKey: 'httpResult',
  scriptRunner: 'auto',
  scriptTimeoutMs: 15000,
  scriptOutputType: 'auto',
  scriptContent: '',
  scriptEnvText: '{}',
  scriptWorkDir: '',
  scriptResultPath: '',
  scriptResultKey: 'scriptResult'
})

const buildDefaultEdgeDialogData = () => ({
  edgeId: '',
  sourceId: '',
  targetId: '',
  sourceShape: '',
  sourceTitle: '',
  title: '',
  description: '',
  logic: '',
  expression: ''
})

const nodeData = ref(buildDefaultNodeData())
const edgeData = ref(buildDefaultEdgeDialogData())
const drawerType = ref('node')

const httpBodyPlaceholder = computed(() => {
  return nodeData.value.httpBodyType === 'json'
    ? '如 {"name":"{{userName}}"}'
    : '如 hello {{userName}}'
})

const fetchUsers = async () => {
  const res = await getUserList({
    page: 1,
    pageSize: 999
  })
  if (res.code === 0) {
    userOptions.value = res.data.list || []
  }
}

const cellDoubleClick = async (e) => {
  const cell = e?.cell
  if (!cell) {
    return
  }

  if (cell.shape === 'edge') {
    const sourceId = cell.getSourceCellId?.() || ''
    const targetId = cell.getTargetCellId?.() || ''
    const sourceCell = sourceId ? graphRef.value.getCellById(sourceId) : null
    const sourceData = sourceCell?.getData?.() || {}
    const edge = cell.getData() || {}
    drawerType.value = 'edge'
    edgeData.value = {
      ...buildDefaultEdgeDialogData(),
      ...edge,
      edgeId: cell.id,
      sourceId,
      targetId,
      sourceShape: sourceCell?.shape || '',
      sourceTitle: sourceData?.title || sourceId
    }
    drawerVisible.value = true
    window.getSelection().removeAllRanges()
    return
  }

  const node = cell
  const data = node.getData() || {}
  let assignee = []
  if (Array.isArray(data.assignee)) {
    assignee = data.assignee
  }
  let formSchemaText = ''
  const formSchema = normalizeFormSchema(data.formSchema)
  const formFields = schemaToFormFields(formSchema)
  let formSchemaMode = 'designer'
  if (Object.keys(formSchema).length > 0 && formFields.length === 0) {
    formSchemaMode = 'json'
  }
  if (formSchema && Object.keys(formSchema).length > 0) {
    formSchemaText = JSON.stringify(formSchema, null, 2)
  }
  const httpConfig = normalizeObject(data.httpConfig)
  const scriptConfig = normalizeObject(data.scriptConfig)
  const httpBodyTypeRaw = `${httpConfig.bodyType ?? 'json'}`.toLowerCase()
  const httpBodyType = ['none', 'text', 'json'].includes(httpBodyTypeRaw) ? httpBodyTypeRaw : 'json'
  let httpBodyText = '{}'
  if (httpBodyType === 'none') {
    httpBodyText = ''
  } else if (httpBodyType === 'text') {
    httpBodyText = `${httpConfig.body ?? ''}`
  } else {
    httpBodyText = toPrettyJSONText(httpConfig.body ?? {}, '{}')
  }

  drawerType.value = 'node'
  nodeData.value = {
    ...buildDefaultNodeData(),
    ...data,
    nodeId: node.id,
    shape: node.shape,
    assigneeMode: `${data.assigneeMode ?? 'fixed'}`,
    assignee,
    formSchemaText,
    formSchemaMode,
    formFields,
    httpMethod: `${httpConfig.method ?? 'GET'}`.toUpperCase(),
    httpURL: `${httpConfig.url ?? ''}`,
    httpTimeoutMs: Number(httpConfig.timeoutMs || 15000),
    httpHeadersText: toPrettyJSONText(httpConfig.headers ?? {}, '{}'),
    httpQueryText: toPrettyJSONText(httpConfig.query ?? {}, '{}'),
    httpBodyType,
    httpBodyText,
    httpResultPath: `${httpConfig.resultPath ?? ''}`,
    httpResultKey: `${httpConfig.resultKey ?? 'httpResult'}`,
    scriptRunner: `${scriptConfig.runner ?? 'auto'}`,
    scriptTimeoutMs: Number(scriptConfig.timeoutMs || 15000),
    scriptOutputType: `${scriptConfig.outputType ?? 'auto'}`,
    scriptContent: `${scriptConfig.script ?? ''}`,
    scriptEnvText: toPrettyJSONText(scriptConfig.env ?? {}, '{}'),
    scriptWorkDir: `${scriptConfig.workDir ?? ''}`,
    scriptResultPath: `${scriptConfig.resultPath ?? ''}`,
    scriptResultKey: `${scriptConfig.resultKey ?? 'scriptResult'}`
  }
  drawerVisible.value = true
  // 清除所有的文本选择
  window.getSelection().removeAllRanges()
}

const closeDialog = () => {
  drawerVisible.value = false
  drawerType.value = 'node'
  nodeData.value = buildDefaultNodeData()
  edgeData.value = buildDefaultEdgeDialogData()
}

const enterDialog = () => {
  if (drawerType.value === 'edge') {
    const edge = graphRef.value.getCellById(edgeData.value.edgeId)
    if (!edge) {
      drawerVisible.value = false
      return
    }
    edge.setData({
      ...edge.getData(),
      title: edgeData.value.title,
      description: edgeData.value.description,
      logic: edgeData.value.logic,
      expression: edgeData.value.expression
    })
    drawerVisible.value = false
    return
  }

  let formSchema = {}
  let httpConfig = {}
  let scriptConfig = {}
  if (nodeData.value.shape === 'event-node') {
    if (nodeData.value.formSchemaMode === 'designer') {
      const { schema, error } = buildSchemaFromFormFields(nodeData.value.formFields || [])
      if (error) {
        ElMessage.error(error)
        return
      }
      formSchema = schema || {}
      nodeData.value.formSchemaText = JSON.stringify(formSchema, null, 2)
    } else if (nodeData.value.formSchemaText?.trim()) {
      try {
        formSchema = JSON.parse(nodeData.value.formSchemaText)
      } catch (e) {
        ElMessage.error('节点表单JSON格式错误')
        return
      }
    }
  }
  if (nodeData.value.shape === 'http-node') {
    const method = `${nodeData.value.httpMethod ?? 'GET'}`.toUpperCase().trim() || 'GET'
    const url = `${nodeData.value.httpURL ?? ''}`.trim()
    if (!url) {
      ElMessage.error('HTTP节点URL不能为空')
      return
    }
    const { data: headers, error: headersError } = parseObjectText(nodeData.value.httpHeadersText, 'HTTP Headers')
    if (headersError) {
      ElMessage.error(headersError)
      return
    }
    const { data: query, error: queryError } = parseObjectText(nodeData.value.httpQueryText, 'HTTP Query')
    if (queryError) {
      ElMessage.error(queryError)
      return
    }
    const bodyType = `${nodeData.value.httpBodyType ?? 'json'}`.toLowerCase()
    let body = null
    if (bodyType === 'text') {
      body = `${nodeData.value.httpBodyText ?? ''}`
    } else if (bodyType === 'json') {
      const { data: parsedBody, error: bodyError } = parseJSONText(nodeData.value.httpBodyText, 'HTTP Body')
      if (bodyError) {
        ElMessage.error(bodyError)
        return
      }
      body = parsedBody
    }
    const timeoutMs = Number(nodeData.value.httpTimeoutMs)
    httpConfig = {
      method,
      url,
      headers,
      query,
      bodyType,
      body,
      timeoutMs: Number.isFinite(timeoutMs) && timeoutMs > 0 ? timeoutMs : 15000,
      resultPath: `${nodeData.value.httpResultPath ?? ''}`.trim(),
      resultKey: `${nodeData.value.httpResultKey ?? 'httpResult'}`.trim() || 'httpResult'
    }
  }
  if (nodeData.value.shape === 'script-node') {
    const script = `${nodeData.value.scriptContent ?? ''}`
    if (!script.trim()) {
      ElMessage.error('脚本内容不能为空')
      return
    }
    const { data: env, error: envError } = parseObjectText(nodeData.value.scriptEnvText, '脚本环境变量')
    if (envError) {
      ElMessage.error(envError)
      return
    }
    const timeoutMs = Number(nodeData.value.scriptTimeoutMs)
    scriptConfig = {
      runner: `${nodeData.value.scriptRunner ?? 'auto'}`.trim() || 'auto',
      script,
      timeoutMs: Number.isFinite(timeoutMs) && timeoutMs > 0 ? timeoutMs : 15000,
      outputType: `${nodeData.value.scriptOutputType ?? 'auto'}`.trim() || 'auto',
      env,
      workDir: `${nodeData.value.scriptWorkDir ?? ''}`.trim(),
      resultPath: `${nodeData.value.scriptResultPath ?? ''}`.trim(),
      resultKey: `${nodeData.value.scriptResultKey ?? 'scriptResult'}`.trim() || 'scriptResult'
    }
  }
  const node = graphRef.value.getCellById(nodeData.value.nodeId)
  if (!node) {
    drawerVisible.value = false
    return
  }
  const oldData = node.getData() || {}
  node.setData({
    ...oldData,
    title: nodeData.value.title,
    description: nodeData.value.description,
    assigneeMode: nodeData.value.assigneeMode,
    assignee: nodeData.value.assignee,
    allowRollback: nodeData.value.allowRollback,
    formSchema: nodeData.value.shape === 'event-node' ? formSchema : (oldData.formSchema || {}),
    httpConfig: nodeData.value.shape === 'http-node' ? httpConfig : (oldData.httpConfig || {}),
    scriptConfig: nodeData.value.shape === 'script-node' ? scriptConfig : (oldData.scriptConfig || {})
  })
  drawerVisible.value = false
}

const exportSVG = () => {
  graphRef.value.exportSVG()
}

const exportPNG = () => {
  graphRef.value.exportPNG()
}

const exportJPG = () => {
  graphRef.value.exportJPEG()
}


onMounted(()=>{
  const graph = new Graph({
    container: graphContainerRef.value,
    grid: true,
    mousewheel: {
      enabled: true,
      zoomAtMousePosition: true,
      modifiers: 'ctrl',
      minScale: 0.5,
      maxScale: 3,
    },
    connecting: {
      router: 'manhattan',
      connector: {
        name: 'rounded',
        args: {
          radius: 8,
        },
      },
      anchor: 'center',
      connectionPoint: 'anchor',
      allowBlank: false,
      snap: {
        radius: 20,
      },
      createEdge() {
        return new Shape.Edge({
          ...buildDefaultEdgeStyle(),
          data: buildDefaultEdgeData()
        })
      },
      validateConnection({ targetMagnet }) {
        return !!targetMagnet
      },
    },
  })

  graphRef.value = graph

  const stencil = new Stencil({
    title: '节点',
    target: graph,
    stencilGraphWidth: 180,
    stencilGraphHeight: 200,
    groups: [
      {
        title: '节点',
        name: 'node',
      },
      {
        title: "逻辑控制",
        name: 'ctrl',
      }
    ],
    layoutOptions: {
      columns: 2,
      columnWidth: 80,
      rowHeight: 65,
    },
  })

  // #region 使用插件
  graph
      .use(
          new Selection({
            rubberband: true,
            showNodeSelectionBox: true,
            showEdgeSelectionBox: true,
          }),
      )
      .use(new Snapline())
      .use(new Keyboard())
      .use(new Clipboard())
      .use(new History())
      .use(new Export())
// #endregion
  stencilRef.value.appendChild(stencil.container)



  // #region 快捷键与事件
  RegisterEvent(graph,graphContainerRef,{
    'cell:dblclick':cellDoubleClick,
    'copy':copy,
    'cut':cut,
    'paste':paste,
    'selectAll':selectAll,
    'undo':undo,
    'redo':redo,
    'delete':del
  })
// #endregion

  // #region 初始化图形
  RegisterNodes(graph, stencil)

  // graph.fromJSON(obj); 给与默认属性

  fetchUsers()
  getGraph()

})

</script>

<style lang="scss">
.x6-widget-stencil-content{
  @apply bg-white;
}
.gva-flow-tool-bar{
  @apply flex gap-1;
  span{
    @apply border border-solid px-2 py-1 rounded cursor-pointer text-sm flex items-center leading-3;
  }
}

@keyframes ant-line {
  to {
    stroke-dashoffset: -1000
  }
}
</style>
