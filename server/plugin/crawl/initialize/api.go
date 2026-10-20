package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/crawl/task", Description: "查询抓取配置", ApiGroup: "抓取", Method: "GET"},
		{Path: "/crawl/task", Description: "保存抓取配置", ApiGroup: "抓取", Method: "PUT"},
		{Path: "/crawl/run", Description: "立即抓取", ApiGroup: "抓取", Method: "POST"},
		{Path: "/crawl/page", Description: "查询抓取结果", ApiGroup: "抓取", Method: "GET"},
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
