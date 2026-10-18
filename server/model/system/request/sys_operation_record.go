package request

import (
	"github.com/koomx/feking/server/model/common/request"
	"github.com/koomx/feking/server/model/system"
)

type SysOperationRecordSearch struct {
	system.SysOperationRecord
	request.PageInfo
}
