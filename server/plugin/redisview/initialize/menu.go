package initialize

import (
	"context"

	"github.com/koomx/feking/server/global"
	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	utils.RegisterMenus(model.SysBaseMenu{
		ParentId:  pluginParentID(),
		Path:      "redisview",
		Name:      "redisview",
		Hidden:    false,
		Component: "plugin/redisview/view/index.vue",
		Sort:      13,
		Meta:      model.Meta{Title: "Redis", Icon: "coin"},
	})
	utils.GrantMenusToAdmin("redisview")
}

func pluginParentID() uint {
	if global.GVA_DB == nil {
		return 0
	}
	var menu model.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", "plugin").First(&menu).Error; err != nil {
		return 0
	}
	return menu.ID
}
