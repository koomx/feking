package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/region/list", Description: "分页查询行政区划", ApiGroup: "行政区域", Method: "GET"},
		{Path: "/region/children", Description: "查询下级行政区划", ApiGroup: "行政区域", Method: "GET"},
		{Path: "/region/get", Description: "按编码查询行政区划", ApiGroup: "行政区域", Method: "GET"},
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
