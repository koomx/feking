package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/tenderNews/list", Description: "招标新闻列表", ApiGroup: "招标新闻", Method: "GET"},
		{Path: "/tenderNews/stats", Description: "招标新闻分区统计", ApiGroup: "招标新闻", Method: "GET"},
		{Path: "/tenderNews/get", Description: "查看招标新闻", ApiGroup: "招标新闻", Method: "GET"},
		{Path: "/tenderNews", Description: "新增招标新闻", ApiGroup: "招标新闻", Method: "POST"},
		{Path: "/tenderNews", Description: "修改招标新闻", ApiGroup: "招标新闻", Method: "PUT"},
		{Path: "/tenderNews/handle", Description: "处理招标新闻", ApiGroup: "招标新闻", Method: "PUT"},
		{Path: "/tenderNews", Description: "删除招标新闻", ApiGroup: "招标新闻", Method: "DELETE"},
		{Path: "/tenderNews/notify", Description: "招标新闻通知配置", ApiGroup: "招标新闻", Method: "GET"},
		{Path: "/tenderNews/notify", Description: "保存招标新闻通知配置", ApiGroup: "招标新闻", Method: "PUT"},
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
