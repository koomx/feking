package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(_ context.Context) {
	utils.RegisterMenus(
		model.SysBaseMenu{
			Path: "discovery", Name: "discovery", Hidden: false,
			Component: "plugin/discovery/view/index.vue", Sort: 86,
			Meta: model.Meta{Title: "服务发现", Icon: "connection"},
		},
	)
	utils.GrantMenusToAdmin("discovery")
}
