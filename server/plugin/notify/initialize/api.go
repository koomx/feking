package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/notify/sendTextMessage", Description: "发送钉钉文字消息", ApiGroup: "钉钉", Method: "POST"},
		{Path: "/notify/sendLinkMessage", Description: "发送钉钉图文消息", ApiGroup: "钉钉", Method: "POST"},
		{Path: "/notify/sendMarkdownMessage", Description: "发送钉钉Markdown消息", ApiGroup: "钉钉", Method: "POST"},
	}
	utils.RegisterApis(apis...)
	if e := casbinutil.GetCasbin(); e != nil {
		for _, item := range apis {
			_, _ = e.AddPolicy("888", item.Path, item.Method)
		}
	}
}
