package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/crawler/redis", Description: "检查爬虫 Redis", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/config", Description: "读取爬虫配置", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/config/default", Description: "爬虫默认配置", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/config", Description: "保存爬虫配置", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/site/source", Description: "爬虫站点来源", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/site", Description: "查询爬虫站点", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/site/import", Description: "导入爬虫站点", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/site", Description: "修改爬虫站点", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/category", Description: "查询网站类型", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/category", Description: "新增网站类型", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/category", Description: "修改网站类型", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/category", Description: "删除网站类型", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/tag", Description: "查询网站标签", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/tag", Description: "新增网站标签", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/tag", Description: "修改网站标签", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/tag", Description: "删除网站标签", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/page", Description: "查询下载网页", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/page/detail", Description: "下载网页详情", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/page/process", Description: "处理下载网页", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/page", Description: "删除下载网页", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/page/stat", Description: "网页下载状态", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/page/site", Description: "下载页可选源站", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/page", Description: "新增下载网页", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/label", Description: "查询网页类型", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/label", Description: "新增网页类型", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/label", Description: "修改网页类型", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/label", Description: "删除网页类型", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/atlas", Description: "查询源站", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/atlas", Description: "新增源站", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/atlas", Description: "修改源站", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/atlas", Description: "删除源站", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/map", Description: "查询站点地图", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/map", Description: "新增地图节点", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/map", Description: "修改地图节点", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/map", Description: "删除地图节点", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/node-config", Description: "读取节点配置", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/node-config", Description: "保存节点配置", ApiGroup: "爬虫平台", Method: "PUT"},
		{Path: "/crawler/node-config", Description: "恢复节点通用配置", ApiGroup: "爬虫平台", Method: "DELETE"},
		{Path: "/crawler/schedule/start", Description: "启动调度", ApiGroup: "爬虫平台", Method: "POST"},
		{Path: "/crawler/runtime", Description: "爬虫组件状态", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/runtime/node", Description: "节点调度情况", ApiGroup: "爬虫平台", Method: "GET"},
		{Path: "/crawler/runtime/node/detail", Description: "节点调度详情", ApiGroup: "爬虫平台", Method: "GET"},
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
