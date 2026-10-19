<template>
  <div>
    <div class="gva-search-box">
      <el-form ref="elSearchFormRef" :inline="true" :model="searchInfo" class="demo-form-inline" :rules="searchRule" @keyup.enter="onSubmit">
        <el-form-item label="创建日期" prop="createdAt">
          <template #label>
            <span>
              创建日期
              <el-tooltip content="搜索范围是开始日期（包含）至结束日期（不包含）">
                <el-icon><QuestionFilled /></el-icon>
              </el-tooltip>
            </span>
          </template>
          <el-date-picker v-model="searchInfo.startCreatedAt" type="datetime" placeholder="开始日期" :disabled-date="time=> searchInfo.endCreatedAt ? time.getTime() > searchInfo.endCreatedAt.getTime() : false" />
          —
          <el-date-picker v-model="searchInfo.endCreatedAt" type="datetime" placeholder="结束日期" :disabled-date="time=> searchInfo.startCreatedAt ? time.getTime() < searchInfo.startCreatedAt.getTime() : false" />
        </el-form-item>

        <el-form-item label="流程名称" prop="name">
          <el-input v-model="searchInfo.name" placeholder="搜索条件" />
        </el-form-item>
        <el-form-item label="uuid" prop="uuid">
          <el-input v-model="searchInfo.uuid" placeholder="搜索条件" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">
            查询
          </el-button>
          <el-button icon="refresh" @click="onReset">
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="openDialog">
          新增
        </el-button>
        <el-button icon="delete" style="margin-left: 10px;" :disabled="!multipleSelection.length" @click="onDelete">
          删除
        </el-button>
      </div>
      <el-table
        ref="multipleTable"
        style="width: 100%"
        tooltip-effect="dark"
        :data="tableData"
        row-key="ID"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />

        <el-table-column align="left" label="日期" prop="createdAt" width="180">
          <template #default="scope">
            {{ formatDate(scope.row.CreatedAt) }}
          </template>
        </el-table-column>

        <el-table-column align="left" label="流程名称" prop="name" show-overflow-tooltip width="200" />
        <el-table-column align="left" label="流程介绍" prop="desc" show-overflow-tooltip min-width="120" />
        <el-table-column align="left" label="操作" fixed="right" min-width="240">
          <template #default="scope">
            <el-button type="primary" link icon="edit" class="table-button" @click="toSetting(scope.row)">
              配置
            </el-button>
            <el-button type="primary" link icon="edit" class="table-button" @click="updateFlowFunc(scope.row)">
              变更
            </el-button>
            <el-button type="primary" link icon="edit" class="table-button" @click="openFlow(scope.row)">
              开始流程
            </el-button>
            <el-button type="primary" link icon="delete" @click="deleteRow(scope.row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination
          layout="total, sizes, prev, pager, next, jumper"
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]"
          :total="total"
          @current-change="handleCurrentChange"
          @size-change="handleSizeChange"
        />
      </div>
    </div>
    <el-drawer v-model="dialogFormVisible" destroy-on-close size="800" :show-close="false" :before-close="closeDialog">
      <template #header>
        <div class="flex justify-between items-center">
          <span class="text-lg">{{ type==='create'?'添加':'修改' }}</span>
          <div>
            <el-button type="primary" @click="enterDialog">
              确 定
            </el-button>
            <el-button @click="closeDialog">
              取 消
            </el-button>
          </div>
        </div>
      </template>

      <el-form ref="elFormRef" :model="formData" label-position="top" :rules="rule" label-width="80px">
        <el-form-item label="流程名称:" prop="name">
          <el-input v-model="formData.name" :clearable="true" placeholder="请输入流程名称" />
        </el-form-item>
        <el-form-item label="流程介绍:" prop="desc">
          <el-input v-model="formData.desc" :clearable="true" placeholder="请输入流程介绍" />
        </el-form-item>
      </el-form>
    </el-drawer>

    <el-dialog v-model="startDialogVisible" title="发起流程" width="720px" destroy-on-close>
      <el-form label-position="top">
        <el-form-item label="工作类型">
          <el-input v-model="startForm.workType" placeholder="例如 leave / purchase / contract" />
        </el-form-item>
        <el-form-item label="流程属性(JSON)">
          <el-input
            v-model="startForm.attrText"
            type="textarea"
            :rows="4"
            placeholder='例如：{"title":"请假申请"}'
          />
        </el-form-item>
      </el-form>

      <el-divider content-position="left">发起时指定办理人节点</el-divider>
      <el-empty v-if="startNodeOperators.length === 0" description="当前流程图中没有“发起时指定”的业务节点" />
      <el-table v-else :data="startNodeOperators" border size="small">
        <el-table-column label="节点" min-width="260">
          <template #default="scope">
            {{ scope.row.nodeTitle }} ({{ scope.row.nodeID }})
          </template>
        </el-table-column>
        <el-table-column label="办理人(必填)" min-width="320">
          <template #default="scope">
            <el-select v-model="scope.row.assignee" multiple filterable clearable style="width:100%">
              <el-option
                v-for="item in startUserOptions"
                :key="item.ID"
                :label="`${item.nickName || item.userName}(${item.ID})`"
                :value="item.ID"
              />
            </el-select>
          </template>
        </el-table-column>
      </el-table>

      <template #footer>
        <span class="dialog-footer">
          <el-button @click="startDialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="startingFlow" @click="submitStartFlow">发起</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  createFlow,
  deleteFlow,
  deleteFlowByIds,
  updateFlow,
  findFlow,
  getFlowList,
  findGraph
} from '@/plugin/flow/api/flow'

// 全量引入格式化工具 请按需保留
import { formatDate } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'
import {useRouter} from "vue-router"
import { getUserList } from '@/api/user'

import {
  startTransitionExample,
} from '@/plugin/flow/api/transition'


defineOptions({
    name: 'Flow'
})

const router = useRouter()

// 自动化生成的字典（可能为空）以及字段
const formData = ref({
        name: '',
        desc: '',
        })

// 验证规则
const rule = reactive({
               name : [{
                   required: true,
                   message: '',
                   trigger: ['input','blur'],
               },
               {
                   whitespace: true,
                   message: '不能只输入空格',
                   trigger: ['input', 'blur'],
              }
              ],
})

const startDialogVisible = ref(false)
const startingFlow = ref(false)
const startUserOptions = ref([])
const startFlowRow = ref(null)
const startNodeOperators = ref([])
const startForm = ref({
  workType: 'flow',
  attrText: '{}'
})

const parseAssigneeList = (value) => {
  if (Array.isArray(value)) {
    return value
  }
  if (typeof value === 'string' && value.trim()) {
    try {
      const parsed = JSON.parse(value)
      if (Array.isArray(parsed)) {
        return parsed
      }
    } catch (e) {
      return []
    }
  }
  return []
}

const normalizeAssigneeMode = (value) => `${value ?? ''}`.trim().toLowerCase() || 'fixed'

const loadStartUserOptions = async () => {
  if (startUserOptions.value.length > 0) {
    return
  }
  const res = await getUserList({
    page: 1,
    pageSize: 999
  })
  if (res.code === 0) {
    startUserOptions.value = res.data.list || []
  }
}

const loadStartNodeOperators = async (flowUUID) => {
  const res = await findGraph({ uuid: flowUUID })
  if (res.code !== 0 || !res.data.reflow?.nodes) {
    startNodeOperators.value = []
    return
  }
  const nodes = res.data.reflow.nodes || []
  startNodeOperators.value = nodes
    .filter(item => item.shape === 'event-node')
    .filter(item => ['start', 'runtime'].includes(normalizeAssigneeMode(item.data?.assigneeMode)))
    .map(item => ({
      nodeID: item.id,
      nodeTitle: item.data?.title || item.data?.name || item.id,
      assignee: parseAssigneeList(item.data?.assignee)
    }))
}

const openFlow = async (row) => {
  startFlowRow.value = row
  startForm.value = {
    workType: 'flow',
    attrText: '{}'
  }
  startDialogVisible.value = true
  await Promise.all([
    loadStartUserOptions(),
    loadStartNodeOperators(row.uuid)
  ])
}

const submitStartFlow = async () => {
  if (!startFlowRow.value) {
    return
  }
  let attr = {}
  const attrText = startForm.value.attrText?.trim()
  if (attrText) {
    try {
      attr = JSON.parse(attrText)
    } catch (e) {
      ElMessage({
        type: 'error',
        message: '流程属性JSON格式不正确'
      })
      return
    }
  }

  const missingAssigneeNode = startNodeOperators.value.find(item => !Array.isArray(item.assignee) || item.assignee.length === 0)
  if (missingAssigneeNode) {
    ElMessage({
      type: 'warning',
      message: `请先为节点“${missingAssigneeNode.nodeTitle}”指定办理人`
    })
    return
  }

  const nodeOperators = {}
  startNodeOperators.value.forEach(item => {
    if (Array.isArray(item.assignee) && item.assignee.length > 0) {
      nodeOperators[item.nodeID] = item.assignee
    }
  })

  startingFlow.value = true
  const res = await startTransitionExample({
    flowUUID: startFlowRow.value.uuid,
    workType: startForm.value.workType || 'flow',
    attr,
    nodeOperators
  })
  startingFlow.value = false

  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: '流程开始成功'
    })
    startDialogVisible.value = false
    router.push({
      name: 'flowTest',
      params: {
        workUUID: res.data.workUUID
      }
    })
  }
}

const searchRule = reactive({
  createdAt: [
    { validator: (rule, value, callback) => {
      if (searchInfo.value.startCreatedAt && !searchInfo.value.endCreatedAt) {
        callback(new Error('请填写结束日期'))
      } else if (!searchInfo.value.startCreatedAt && searchInfo.value.endCreatedAt) {
        callback(new Error('请填写开始日期'))
      } else if (searchInfo.value.startCreatedAt && searchInfo.value.endCreatedAt && (searchInfo.value.startCreatedAt.getTime() === searchInfo.value.endCreatedAt.getTime() || searchInfo.value.startCreatedAt.getTime() > searchInfo.value.endCreatedAt.getTime())) {
        callback(new Error('开始日期应当早于结束日期'))
      } else {
        callback()
      }
    }, trigger: 'change' }
  ],
})

const elFormRef = ref()
const elSearchFormRef = ref()

// =========== 表格控制部分 ===========
const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})

// 重置
const onReset = () => {
  searchInfo.value = {}
  getTableData()
}

// 搜索
const onSubmit = () => {
  elSearchFormRef.value?.validate(async(valid) => {
    if (!valid) return
    page.value = 1
    pageSize.value = 10
    getTableData()
  })
}

// 分页
const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

// 修改页面容量
const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

// 查询
const getTableData = async() => {
  const table = await getFlowList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// ============== 表格控制部分结束 ===============

// 获取需要的字典 可能为空 按需保留
const setOptions = async () =>{
}

// 获取需要的字典 可能为空 按需保留
setOptions()


// 多选数据
const multipleSelection = ref([])
// 多选
const handleSelectionChange = (val) => {
    multipleSelection.value = val
}

// 删除行
const deleteRow = (row) => {
    ElMessageBox.confirm('确定要删除吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
            deleteFlowFunc(row)
        })
    }

// 多选删除
const onDelete = async() => {
  ElMessageBox.confirm('确定要删除吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async() => {
      const IDs = []
      if (multipleSelection.value.length === 0) {
        ElMessage({
          type: 'warning',
          message: '请选择要删除的数据'
        })
        return
      }
      multipleSelection.value &&
        multipleSelection.value.map(item => {
          IDs.push(item.ID)
        })
      const res = await deleteFlowByIds({ IDs })
      if (res.code === 0) {
        ElMessage({
          type: 'success',
          message: '删除成功'
        })
        if (tableData.value.length === IDs.length && page.value > 1) {
          page.value--
        }
        getTableData()
      }
      })
    }

// 行为控制标记（弹窗内部需要增还是改）
const type = ref('')

// 更新行
const updateFlowFunc = async(row) => {
    const res = await findFlow({ ID: row.ID })
    type.value = 'update'
    if (res.code === 0) {
        formData.value = res.data.reflow
        dialogFormVisible.value = true
    }
}


// 删除行
const deleteFlowFunc = async (row) => {
    const res = await deleteFlow({ ID: row.ID })
    if (res.code === 0) {
        ElMessage({
                type: 'success',
                message: '删除成功'
            })
            if (tableData.value.length === 1 && page.value > 1) {
            page.value--
        }
        getTableData()
    }
}

// 弹窗控制标记
const dialogFormVisible = ref(false)

// 打开弹窗
const openDialog = () => {
    type.value = 'create'
    dialogFormVisible.value = true
}

// 关闭弹窗
const closeDialog = () => {
    dialogFormVisible.value = false
    formData.value = {
        name: '',
        desc: '',
        }
}
// 弹窗确定
const enterDialog = async () => {
     elFormRef.value?.validate( async (valid) => {
             if (!valid) return
              let res
              switch (type.value) {
                case 'create':
                  res = await createFlow(formData.value)
                  break
                case 'update':
                  res = await updateFlow(formData.value)
                  break
                default:
                  res = await createFlow(formData.value)
                  break
              }
              if (res.code === 0) {
                ElMessage({
                  type: 'success',
                  message: '创建/更改成功'
                })
                closeDialog()
                getTableData()
              }
      })
}


const toSetting = (row) => {
    router.push({
        name: 'flowSetting',
        params: {
            uuid: row.uuid
        }
    })
}

</script>

<style>

</style>
