package request

import (
	"github.com/koomx/feking/server/model/common/request"
	"github.com/koomx/feking/server/model/system"
)

type SysApiTokenSearch struct {
	system.SysApiToken
	request.PageInfo
	Status *bool `json:"status" form:"status"`
}
