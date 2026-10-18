package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/feishu/sendTextMessage", Description: "发送飞书文字消息", ApiGroup: "飞书", Method: "POST"},
		{Path: "/feishu/sendPostMessage", Description: "发送飞书富文本消息", ApiGroup: "飞书", Method: "POST"},
	}
	utils.RegisterApis(apis...)
	e := casbinutil.GetCasbin()
	if e == nil {
		return
	}
	for _, api := range apis {
		_, _ = e.AddPolicy("888", api.Path, api.Method)
	}
}
