package initialize

import (
	"context"

	"github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	utils.RegisterMenus(menuEntities()...)
	utils.GrantMenusToAdmin("reportCenter", "customReport", "reportConfig", "customReportView", "customReportEdit")
	utils.GrantMenuButtons("customReport", reportMenuButtons())
	utils.GrantMenuButtons("customReportView", reportMenuButtons())
	utils.GrantMenuButtons("customReportEdit", reportMenuButtons())
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{ParentId: 0, Path: "reportCenter", Name: "reportCenter", Component: "view/routerHolder.vue", Sort: 90, Meta: system.Meta{Title: "报表", Icon: "data-analysis"}},
		{Path: "customReport", Name: "customReport", Component: "plugin/report/view/index.vue", Sort: 4, Meta: system.Meta{Title: "自定义报表", Icon: "data-analysis"}, MenuBtn: reportMenuButtons()},
		{Path: "reportConfig", Name: "reportConfig", Component: "plugin/report/view/config.vue", Sort: 40, Meta: system.Meta{Title: "报表配置", Icon: "config-gva"}},
		{Path: "customReportView/:id", Name: "customReportView", Hidden: true, Component: "plugin/report/view/index.vue", Sort: 41, Meta: system.Meta{Title: "查看报表", ActiveName: "customReport"}},
		{Path: "customReportEdit/:id", Name: "customReportEdit", Hidden: true, Component: "plugin/report/view/index.vue", Sort: 42, Meta: system.Meta{Title: "编辑报表", ActiveName: "customReport"}},
	}
}

func reportMenuButtons() []system.SysBaseMenuBtn {
	return []system.SysBaseMenuBtn{
		{Name: "reportCreate", Desc: "新建报表"},
		{Name: "reportEdit", Desc: "编辑报表"},
		{Name: "reportManage", Desc: "发布、删除和授权"},
		{Name: "reportExport", Desc: "导出报表"},
		{Name: "reportSchedule", Desc: "调度报表"},
	}
}
