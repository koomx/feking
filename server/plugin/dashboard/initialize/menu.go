package initialize

import (
	"context"

	"github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	utils.RegisterMenus(menuEntities()...)
	utils.GrantMenusToAdmin("dashboardCenter", "visualDashboard", "dashboardConfig", "visualDashboardView", "visualDashboardEdit")
	utils.GrantMenuButtons("visualDashboard", dashboardMenuButtons())
	utils.GrantMenuButtons("visualDashboardView", dashboardMenuButtons())
	utils.GrantMenuButtons("visualDashboardEdit", dashboardMenuButtons())
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{
			ParentId: 0, Path: "dashboardCenter", Name: "dashboardCenter", Component: "view/routerHolder.vue", Sort: 89,
			Meta: system.Meta{Title: "看板", Icon: "odometer"},
		},
		{
			Path: "visualDashboard", Name: "visualDashboard", Component: "plugin/dashboard/view/index.vue", Sort: 3,
			Meta: system.Meta{Title: "数据看板", Icon: "odometer"}, MenuBtn: dashboardMenuButtons(),
		},
		{
			Path: "dashboardConfig", Name: "dashboardConfig", Component: "plugin/dashboard/view/config.vue", Sort: 30,
			Meta: system.Meta{Title: "看板配置", Icon: "config-gva"},
		},
		{
			Path: "visualDashboardView/:id", Name: "visualDashboardView", Hidden: true,
			Component: "plugin/dashboard/view/index.vue", Sort: 31,
			Meta: system.Meta{Title: "查看看板", ActiveName: "visualDashboard"},
		},
		{
			Path: "visualDashboardEdit/:id", Name: "visualDashboardEdit", Hidden: true,
			Component: "plugin/dashboard/view/index.vue", Sort: 32,
			Meta: system.Meta{Title: "编辑看板", ActiveName: "visualDashboard"},
		},
	}
}

func dashboardMenuButtons() []system.SysBaseMenuBtn {
	return []system.SysBaseMenuBtn{
		{Name: "dashboardCreate", Desc: "新建看板"},
		{Name: "dashboardEdit", Desc: "编辑看板与图表"},
		{Name: "dashboardManage", Desc: "删除看板与管理授权"},
	}
}
