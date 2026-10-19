package request

import (
	"github.com/koomx/feking/server/model/common/request"
	"time"
)

type FlowSearch struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`

	Name string `json:"name" form:"name" `
	UUID string `json:"uuid" form:"uuid" `
	request.PageInfo
}
