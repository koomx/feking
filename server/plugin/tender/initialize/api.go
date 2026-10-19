package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/tenderSite/list", Description: "招标网址列表", ApiGroup: "招标网址", Method: "GET"},
		{Path: "/tenderSite/stats", Description: "招标网址分区统计", ApiGroup: "招标网址", Method: "GET"},
		{Path: "/tenderSite/get", Description: "按编号查询招标网址", ApiGroup: "招标网址", Method: "GET"},
		{Path: "/tenderSite/byRegion", Description: "按地域查询招标网址", ApiGroup: "招标网址", Method: "GET"},
		{Path: "/tenderSite", Description: "新增招标网址", ApiGroup: "招标网址", Method: "POST"},
		{Path: "/tenderSite", Description: "修改招标网址", ApiGroup: "招标网址", Method: "PUT"},
		{Path: "/tenderSite", Description: "删除招标网址", ApiGroup: "招标网址", Method: "DELETE"},
		{Path: "/tenderSite/export", Description: "导出招标网址", ApiGroup: "招标网址", Method: "GET"},
		{Path: "/tenderSite/template", Description: "下载招标网址模板", ApiGroup: "招标网址", Method: "GET"},
		{Path: "/tenderSite/import", Description: "导入招标网址", ApiGroup: "招标网址", Method: "POST"},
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
