package request

import (
	"github.com/koomx/feking/server/model/common/request"
	"github.com/koomx/feking/server/model/system"
)

type SysLoginLogSearch struct {
	system.SysLoginLog
	request.PageInfo
}
