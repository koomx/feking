package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/wechat/private/config", Description: "获取微信配置", ApiGroup: "微信配置", Method: "GET"},
		{Path: "/wechat/private/config", Description: "修改微信配置", ApiGroup: "微信配置", Method: "PUT"},
		{Path: "/wechat/private/token", Description: "获取微信令牌", ApiGroup: "微信配置", Method: "GET"},
		{Path: "/wechat/public/jsapi", Description: "获取微信JS接口权限", ApiGroup: "微信配置", Method: "GET"},
		{Path: "/wechat/public/userInfo", Description: "获取微信用户信息", ApiGroup: "微信配置", Method: "GET"},
	}
	utils.RegisterApis(apis...)
	if e := casbinutil.GetCasbin(); e != nil {
		for _, item := range apis {
			_, _ = e.AddPolicy("888", item.Path, item.Method)
		}
	}
}
