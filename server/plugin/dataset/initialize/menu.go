package initialize

import (
	"context"

	"github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

const datasetAdminAuthorityID = "888"
const legacyDataCenterMenuName = "dataCenter"

func Menu(ctx context.Context) {
	utils.RegisterMenus(menuEntities()...)
	utils.GrantMenusToAdmin("datasetCenter", "dataset", "datasetGuide", "datasetEditor")
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{
			ParentId: 0, Path: "datasetCenter", Name: "datasetCenter", Component: "view/routerHolder.vue", Sort: 88,
			Meta: system.Meta{Title: "数据集", Icon: "connection"},
		},
		{
			Path: "dataset", Name: "dataset", Component: "plugin/dataset/view/index.vue", Sort: 1,
			Meta: system.Meta{Title: "数据集", Icon: "connection"},
		},
		{
			Path: "datasetGuide", Name: "datasetGuide", Component: "plugin/dataset/view/guide.vue", Sort: 2,
			Meta: system.Meta{Title: "使用说明", Icon: "file-code-2-gva"},
		},
		{
			Path: "datasetEditor", Name: "datasetEditor", Hidden: true, Component: "plugin/dataset/form/editor.vue", Sort: 3,
			Meta: system.Meta{Title: "数据集编辑", ActiveName: "dataset"},
		},
	}
}
