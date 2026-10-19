package request

import (
	"github.com/koomx/feking/server/model/common/request"
	"github.com/gofrs/uuid/v5"
	"gorm.io/datatypes"
	"time"
)

type StartTransitionExample struct {
	FlowUUID      uuid.UUID      `json:"flowUUID" form:"flowUUID" binding:"required"` //流程uuid
	WorkType      string         `json:"workType" form:"workType"`                    //工作类型
	Attr          datatypes.JSON `json:"attr" form:"attr" swaggertype:"object"`       //流程属性
	NodeOperators datatypes.JSON `json:"nodeOperators" form:"nodeOperators" swaggertype:"object"`
}

type TransitionExampleNext struct {
	StepID   uint           `json:"stepID" form:"stepID"`                        //步骤ID
	NodeID   string         `json:"nodeID" form:"nodeID"`                        //节点ID
	WorkUUID uuid.UUID      `json:"workUUID" form:"workUUID" binding:"required"` //工作uuid
	Attr     datatypes.JSON `json:"attr" form:"attr" swaggertype:"object"`       //表单数据
	Logic    string         `json:"logic" form:"logic"`                          //逻辑
	Action   string         `json:"action" form:"action"`                        //动作 approve/reject
	Comment  string         `json:"comment" form:"comment"`                      //备注
}

type TransitionExampleRollback struct {
	StepID       uint      `json:"stepID" form:"stepID" binding:"required"`     //当前活动步骤ID
	WorkUUID     uuid.UUID `json:"workUUID" form:"workUUID" binding:"required"` //工作uuid
	TargetStepID uint      `json:"targetStepID" form:"targetStepID"`            //目标步骤ID
	Reason       string    `json:"reason" form:"reason"`                        //回退原因
}

type TransitionExampleSearch struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`

	request.PageInfo
}
