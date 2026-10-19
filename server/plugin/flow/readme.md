# GVA 流程管理插件（flow）

## 1. 插件简介

`flow` 是一个基于 `plugin/v2` 的流程编排插件，支持：

- 流程定义：流程基本信息 + X6 流程图（节点/连线）
- 节点类型：开始、结束、业务节点、决策、并行、合并、HTTP、脚本
- 运行时：发起流程、节点办理、驳回结束、回退到历史节点
- 分支能力：逻辑值分支 + 条件表达式分支
- 办理人策略：发起时指定 / 固定办理人 / 发起人办理
- 节点表单：可视化字段配置或 JSON 高级配置

## 2. 启用方式

本仓库默认已经接入该插件。

如果在其他项目手动接入，请确认：

1. 在 `server/plugin/register.go` 空导入插件：

```go
import (
    _ "github.com/flipped-aurora/gin-vue-admin/server/plugin/flow"
)
```

2. 在 `server/initialize/plugin_biz_v2.go` 执行：

```go
PluginInitV2(engine, plugin.Registered()...)
```

插件启动后会自动执行：

- 自动迁移表结构（Flow/Graph/Transition）
- 注册路由
- 注册菜单
- 注册 API 权限点

说明：

- 所有接口都挂在 `private` 路由（JWT + Casbin）
- 注册后请到“角色管理”给对应角色分配菜单和 API 权限

## 3. 菜单与页面

插件会自动注册以下菜单：

- 流程管理分组：`flowGroup`
- 流程列表：`plugin/flow/view/flow.vue`
- 流程设计：`plugin/flow/view/flowSetting.vue`（隐藏路由）
- 流转列表：`plugin/flow/view/flowTestList.vue`
- 流转详情：`plugin/flow/view/flowTest.vue`（隐藏路由）

## 4. 数据模型与表

核心模型：

- `model.Flow`：流程元信息
- `model.Graph` / `model.Node` / `model.Edge`：流程图定义
- `model.NodeData` / `model.EdgeData`：节点/连线业务属性
- `model.TransitionExample`：流程实例
- `model.TransitionExampleStep`：实例步骤轨迹

主要表名：

- `gva_flow`
- `gva_flow_graph`
- `gva_flow_graph_node`
- `gva_flow_graph_node_data`
- `gva_flow_graph_edge`
- `gva_flow_graph_edge_data`
- `gva_flow_graph_edge_source`
- `gva_flow_graph_edge_target`
- `gva_flow_transition_example`
- `gva_flow_transition_example_step`

## 5. 节点能力说明

### 5.1 节点类型

- `start-node`：开始节点（流程入口）
- `event-node`：业务节点（人工办理）
- `decision-node`：决策节点（按逻辑值或表达式分支）
- `parallel-node`：并行分发
- `merge-node`：并行汇聚
- `http-node`：发起 HTTP 请求并回填结果
- `script-node`：执行脚本并回填结果
- `end-node` / `end-success-node`：成功结束
- `end-fail-node`：失败结束

### 5.2 办理人模式（event-node）

- `start`：发起时指定（未指定时回退到默认办理人，再回退发起人）
- `fixed`：固定办理人（也允许发起时覆盖）
- `initiator`：发起人办理

### 5.3 决策分支

支持两类分支条件：

- `logic`：显式传入分支值（如 `approve/reject`）
- `expression`：条件表达式自动匹配（支持 `AND/OR`、括号、`== != > >= < <=`）

表达式示例：

```text
(amount >= 1000 AND days > 3) OR urgent == true
```

### 5.4 节点表单（event-node）

支持字段类型：

- `text`
- `textarea`
- `number`
- `select`
- `radio`
- `checkbox`
- `switch`
- `date`

### 5.5 HTTP 节点配置示例

```json
{
  "method": "POST",
  "url": "https://api.example.com/order/{{orderId}}",
  "headers": {
    "Authorization": "Bearer {{token}}"
  },
  "query": {
    "uid": "{{userId}}"
  },
  "bodyType": "json",
  "body": {
    "amount": "{{amount}}"
  },
  "timeoutMs": 15000,
  "resultPath": "body.data",
  "resultKey": "httpResult"
}
```

### 5.6 脚本节点配置示例

```json
{
  "runner": "auto",
  "script": "echo \"{\\\"ok\\\":true,\\\"name\\\":\\\"{{userName}}\\\"}\"",
  "timeoutMs": 15000,
  "outputType": "auto",
  "env": {
    "TOKEN": "{{token}}"
  },
  "workDir": "",
  "resultPath": "ok",
  "resultKey": "scriptResult"
}
```

脚本节点默认会注入环境变量：

- `FLOW_INPUT_JSON`：当前流程属性 JSON

## 6. 流程图校验规则

保存流程图时会做强校验，主要包括：

- 必须有 `flowUUID`
- 至少一个节点
- 开始节点必须且只能有一个
- 至少一个结束节点
- 连线必须包含起点/终点且节点存在
- 结束节点不能有出口
- 决策节点至少一个出口，且逻辑值/表达式不能重复
- 多出口决策节点最多一个默认分支（logic 与 expression 都为空）
- 合并节点最多一个出口
- 非决策/非并行节点不能有多个出口

## 7. API 清单

说明：以下路径省略系统前缀 `RouterPrefix`（默认通常为 `/api`）。

### 7.1 流程定义

- `POST /flow/createFlow`：创建流程
- `DELETE /flow/deleteFlow`：删除流程
- `DELETE /flow/deleteFlowByIds`：批量删除流程
- `PUT /flow/updateFlow`：更新流程
- `GET /flow/findFlow`：查询流程（`ID` 或 `uuid`）
- `GET /flow/getFlowList`：流程分页列表
- `GET /flow/findGraph`：查询流程图
- `POST /flow/saveGraph`：保存流程图

### 7.2 流程运行

- `POST /flow/startTransitionExample`：发起流程
- `GET /flow/getTransitionExampleStep`：查看实例步骤轨迹
- `GET /flow/getTransitionExampleList`：实例分页列表
- `POST /flow/transitionExampleNext`：办理下一步
- `POST /flow/transitionExampleRollback`：回退

## 8. 运行时请求示例

### 8.1 发起流程

`POST /flow/startTransitionExample`

```json
{
  "flowUUID": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "workType": "leave",
  "attr": {
    "title": "请假申请",
    "days": 3
  },
  "nodeOperators": {
    "node-event-1": [2, 3]
  }
}
```

### 8.2 办理下一步

`POST /flow/transitionExampleNext`

```json
{
  "stepID": 101,
  "workUUID": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "nodeID": "node-event-1",
  "attr": {
    "approve": true,
    "comment": "同意"
  },
  "logic": "approve",
  "action": "approve",
  "comment": "审批通过"
}
```

`action` 支持：

- `approve`：继续流转
- `reject`：驳回（无分支逻辑时会结束为 rejected）

### 8.3 回退

`POST /flow/transitionExampleRollback`

```json
{
  "stepID": 101,
  "workUUID": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "targetStepID": 88,
  "reason": "资料不完整，回退补充"
}
```

## 9. 二开可用方法

```go
// 获取前驱节点
prevNodes, err := flowService.Prev(nodeID)

// 获取后继节点（旧递归查询能力）
nextNodes, err := flowService.Next(nodeID, logic)
```

## 10. 常见问题

### 10.1 保存流程图失败

优先检查节点出口规则、决策分支重复、开始/结束节点数量是否满足约束。

### 10.2 办理时报“当前节点指定办理人不包含用户ID”

说明当前登录用户不在该步骤 `assignee` 列表中，需要调整办理人配置或使用正确账号办理。

### 10.3 决策分支未命中

当决策节点未传 `logic` 时，会按表达式匹配；若表达式都不匹配，需保证存在且仅存在一条默认分支。
