
package request
import (
	"github.com/koomx/feking/server/model/common/request"
	"time"
)
type DynamicFormSearch struct{
    StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
    EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
    Title  *string `json:"title" form:"title" `
    request.PageInfo
}