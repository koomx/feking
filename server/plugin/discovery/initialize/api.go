package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(_ context.Context) {
	apis := []model.SysApi{
		{Path: "/discovery/ready", Description: "服务发现是否可用", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/app", Description: "查询应用", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/query", Description: "过滤应用", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/app", Description: "注册应用", ApiGroup: "服务发现", Method: "POST"},
		{Path: "/discovery/app", Description: "停用或启用应用", ApiGroup: "服务发现", Method: "PUT"},
		{Path: "/discovery/app", Description: "删除应用", ApiGroup: "服务发现", Method: "DELETE"},
		{Path: "/discovery/env", Description: "查询环境", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/env", Description: "添加环境", ApiGroup: "服务发现", Method: "POST"},
		{Path: "/discovery/env", Description: "删除环境", ApiGroup: "服务发现", Method: "DELETE"},
		{Path: "/discovery/region", Description: "查询地域", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/region", Description: "添加地域", ApiGroup: "服务发现", Method: "POST"},
		{Path: "/discovery/region", Description: "删除地域", ApiGroup: "服务发现", Method: "DELETE"},
		{Path: "/discovery/instance", Description: "查询实例", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/instance", Description: "注册实例", ApiGroup: "服务发现", Method: "POST"},
		{Path: "/discovery/instance", Description: "实例续约", ApiGroup: "服务发现", Method: "PUT"},
		{Path: "/discovery/instance", Description: "实例下线", ApiGroup: "服务发现", Method: "DELETE"},
		{Path: "/discovery/simulator", Description: "查询模拟器", ApiGroup: "服务发现", Method: "GET"},
		{Path: "/discovery/simulator", Description: "启动模拟器", ApiGroup: "服务发现", Method: "POST"},
		{Path: "/discovery/simulator", Description: "停止模拟器", ApiGroup: "服务发现", Method: "DELETE"},
	}
	utils.RegisterApis(apis...)
	e := casbinutil.GetCasbin()
	if e == nil {
		return
	}
	for _, item := range apis {
		_, _ = e.AddPolicy("888", item.Path, item.Method)
	}
}
