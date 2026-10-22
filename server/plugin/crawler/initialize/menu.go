package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	utils.RegisterMenus(
		model.SysBaseMenu{
			ParentId: 0, Path: "crawlerPlatform", Name: "crawlerPlatform", Hidden: false,
			Component: "view/routerHolder.vue", Sort: 87,
			Meta: model.Meta{Title: "爬虫平台", Icon: "link"},
		},
		model.SysBaseMenu{
			Path: "crawlerConfig", Name: "crawlerConfig", Hidden: false,
			Component: "plugin/crawler/view/config.vue", Sort: 1,
			Meta: model.Meta{Title: "配置", Icon: "setting"},
		},
		model.SysBaseMenu{
			Path: "crawlerOrigin", Name: "crawlerOrigin", Hidden: false,
			Component: "plugin/crawler/view/origin.vue", Sort: 2,
			Meta: model.Meta{Title: "源站管理", Icon: "grid"},
		},
		model.SysBaseMenu{
			Path: "crawlerStore", Name: "crawlerStore", Hidden: false,
			Component: "plugin/crawler/view/store.vue", Sort: 3,
			Meta: model.Meta{Title: "存储", Icon: "document"},
		},
		model.SysBaseMenu{
			Path: "crawlerRuntime", Name: "crawlerRuntime", Hidden: false,
			Component: "plugin/crawler/view/runtime.vue", Sort: 4,
			Meta: model.Meta{Title: "运行", Icon: "monitor"},
		},
	)
	utils.GrantMenusToAdmin("crawlerPlatform", "crawlerConfig", "crawlerOrigin", "crawlerStore", "crawlerRuntime")
}
