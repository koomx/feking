package model

import (
	"github.com/koomx/feking/server/global"
	"github.com/gofrs/uuid/v5"
	"gorm.io/datatypes"
)

const (
	WorkStatusRunning   = "running"
	WorkStatusCompleted = "completed"
	WorkStatusRejected  = "rejected"
	WorkStatusCanceled  = "canceled"
)

const (
	StepStatusActive     = "active"
	StepStatusDone       = "done"
	StepStatusRejected   = "rejected"
	StepStatusRolledBack = "rolled_back"
	StepStatusSkipped    = "skipped"
)

const (
	StepActionStart    = "start"
	StepActionSubmit   = "submit"
	StepActionApprove  = "approve"
	StepActionReject   = "reject"
	StepActionRollback = "rollback"
	StepActionSystem   = "system"
)

type TransitionExample struct {
	global.GVA_MODEL
	FlowUUID       uuid.UUID      `json:"flowUUID" form:"flowUUID" gorm:"column:flow_uuid;comment:流程uuid;"`       //流程uuid
	WorkUUID       uuid.UUID      `json:"workUUID" form:"workUUID" gorm:"column:work_uuid;comment:工作uuid;"`       //工作uuid
	WorkType       string         `json:"workType" form:"workType" gorm:"column:work_type;comment:工作类型;"`         //工作类型
	Operator       uint           `json:"operator" form:"operator" gorm:"column:operator;comment:最后操作人;"`         //最后操作人
	Starter        uint           `json:"starter" form:"starter" gorm:"column:starter;comment:发起人;"`              //发起人
	Status         string         `json:"status" form:"status" gorm:"column:status;comment:实例状态;default:running"` //实例状态
	Round          int            `json:"round" form:"round" gorm:"column:round;comment:当前轮次;default:1"`          //当前轮次
	NodeOperators  datatypes.JSON `json:"nodeOperators" form:"nodeOperators" gorm:"column:node_operators;comment:节点办理人配置;type:text;" swaggertype:"object"`
	CurrentNodeIDs datatypes.JSON `json:"currentNodeIDs" form:"currentNodeIDs" gorm:"column:current_node_ids;comment:当前活动节点;type:text;" swaggertype:"array,string"`
	Attr           datatypes.JSON `json:"attr" form:"attr" gorm:"column:attr;comment:流程属性;type:text;"swaggertype:"object"` //属性
}

// 流转示例 结构体  TransitionExample
type TransitionExampleStep struct {
	global.GVA_MODEL
	FlowUUID      uuid.UUID      `json:"flowUUID" form:"flowUUID" gorm:"column:flow_uuid;comment:流程uuid;"`        //流程uuid
	WorkUUID      uuid.UUID      `json:"workUUID" form:"workUUID" gorm:"column:work_uuid;comment:工作uuid;"`        //工作uuid
	WorkType      string         `json:"workType" form:"workType" gorm:"column:work_type;comment:工作类型;"`          //工作类型
	NodeID        string         `json:"nodeID" form:"nodeID" gorm:"column:node_id;comment:节点ID;"`                //节点ID
	NodeTitle     string         `json:"nodeTitle" form:"nodeTitle" gorm:"column:node_title;comment:节点标题;"`       //节点标题
	NodeShape     string         `json:"nodeShape" form:"nodeShape" gorm:"column:node_shape;comment:节点类型;"`       //节点类型
	FromStepID    uint           `json:"fromStepID" form:"fromStepID" gorm:"column:from_step_id;comment:来源步骤ID;"` //来源步骤ID
	Round         int            `json:"round" form:"round" gorm:"column:round;comment:轮次;default:1"`             //轮次
	Operator      uint           `json:"operator" form:"operator" gorm:"column:operator;comment:操作人;"`            //操作人
	Assignee      datatypes.JSON `json:"assignee" form:"assignee" gorm:"column:assignee;comment:办理人ID列表;type:text;" swaggertype:"array,number"`
	AllowRollback bool           `json:"allowRollback" form:"allowRollback" gorm:"column:allow_rollback;comment:是否允许回退;type:bool;default:true"`
	FormSchema    datatypes.JSON `json:"formSchema" form:"formSchema" gorm:"column:form_schema;comment:节点表单定义;type:text;" swaggertype:"object"`
	Attr          datatypes.JSON `json:"attr" form:"attr" gorm:"column:attr;comment:表单数据;type:text;"swaggertype:"object"`        //属性
	Logic         string         `json:"logic" form:"logic" gorm:"column:logic;comment:逻辑;"`                                     //逻辑
	Action        string         `json:"action" form:"action" gorm:"column:action;comment:动作;"`                                  //动作
	Comment       string         `json:"comment" form:"comment" gorm:"column:comment;comment:备注;"`                               //备注
	Status        string         `json:"status" form:"status" gorm:"column:status;comment:状态:active,done,rejected,rolled_back;"` //状态
}

type NextFlow struct {
	PID    uint       `gorm:"primarykey" json:"PID"`                                     // 主键ID
	NodeID string     `json:"source" form:"source" gorm:"column:source;comment:目标节点;"`   // 目标节点
	Node   Node       `json:"node" form:"node" gorm:"column->;"`                         // 节点
	EdgeID string     `json:"edgeID" form:"edgeID" gorm:"column:edge_id;comment:过程边ID;"` // 边ID
	Edge   Edge       `json:"edge" form:"edge" gorm:"column->;"`                         // 边
	Next   []NextFlow `json:"next" form:"next" gorm:"column:next;comment:下一步;"`          // 下一步节点
}

// TableName 流转示例 TransitionExample自定义表名 gva_flow_transition_example
func (TransitionExample) TableName() string {
	return "gva_flow_transition_example"
}

// TableName 流转示例 TransitionExample自定义表名 gva_flow_transition_example
func (TransitionExampleStep) TableName() string {
	return "gva_flow_transition_example_step"
}
