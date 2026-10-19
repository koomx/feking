package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	entities := []model.SysBaseMenu{
		{
			Path:      "flowGroup",
			Name:      "flowGroup",
			Hidden:    false,
			Component: "view/routerHolder.vue",
			Sort:      1000,
			Meta: model.Meta{
				Title: "流程管理",
				Icon:  "school",
			},
		},
		{
			Path:      "flow",
			Name:      "flow",
			Hidden:    false,
			Component: "plugin/flow/view/flow.vue",
			Sort:      0,
			Meta: model.Meta{
				Title: "流程列表",
				Icon:  "school",
			},
		},
		{
			Path:      "flowSetting/:uuid",
			Name:      "flowSetting",
			Hidden:    true,
			Component: "plugin/flow/view/flowSetting.vue",
			Sort:      1,
			Meta: model.Meta{
				ActiveName: "flow",
				Title:      "流程设计",
				Icon:       "school",
			},
		},
		{
			Path:      "flowTest/:workUUID",
			Name:      "flowTest",
			Hidden:    true,
			Component: "plugin/flow/view/flowTest.vue",
			Sort:      2,
			Meta: model.Meta{
				ActiveName: "flowTestList",
				Title:      "流转详情",
				Icon:       "finished",
			},
		},
		{
			Path:      "flowTestList",
			Name:      "flowTestList",
			Hidden:    false,
			Component: "plugin/flow/view/flowTestList.vue",
			Sort:      3,
			Meta: model.Meta{
				Title: "流转列表",
				Icon:  "list",
			},
		},
	}
	utils.RegisterMenus(entities...)
	utils.GrantMenusToAdmin("flowGroup", "flow", "flowSetting", "flowTest", "flowTestList")
}
