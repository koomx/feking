package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	utils.RegisterApis(
		model.SysApi{Path: "/wechat/private/config", Description: "获取微信配置", ApiGroup: "微信配置", Method: "GET"},
		model.SysApi{Path: "/wechat/private/config", Description: "修改微信配置", ApiGroup: "微信配置", Method: "PUT"},
		model.SysApi{Path: "/wechat/private/token", Description: "获取微信令牌", ApiGroup: "微信配置", Method: "GET"},
		model.SysApi{Path: "/wechat/public/jsapi", Description: "获取微信JS接口权限", ApiGroup: "微信配置", Method: "GET"},
		model.SysApi{Path: "/wechat/public/userInfo", Description: "获取微信用户信息", ApiGroup: "微信配置", Method: "GET"},
	)
}
