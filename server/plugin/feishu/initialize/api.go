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
		{Path: "/feishu/auth", Description: "新增飞书配置", ApiGroup: "飞书", Method: "POST"},
		{Path: "/feishu/auth", Description: "修改飞书配置", ApiGroup: "飞书", Method: "PUT"},
		{Path: "/feishu/auth", Description: "查询飞书配置", ApiGroup: "飞书", Method: "GET"},
		{Path: "/feishu/auth", Description: "删除飞书配置", ApiGroup: "飞书", Method: "DELETE"},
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
