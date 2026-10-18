package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	utils.RegisterApis(
		model.SysApi{Path: "/notify/sendTextMessage", Description: "发送钉钉文字消息", ApiGroup: "钉钉", Method: "POST"},
		model.SysApi{Path: "/notify/sendLinkMessage", Description: "发送钉钉图文消息", ApiGroup: "钉钉", Method: "POST"},
		model.SysApi{Path: "/notify/sendMarkdownMessage", Description: "发送钉钉Markdown消息", ApiGroup: "钉钉", Method: "POST"},
	)
}
