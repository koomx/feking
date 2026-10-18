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
		Path:      "wechatConfigManager",
		Name:      "wechatConfigManager",
		Hidden:    false,
		Component: "plugin/wechat/view/index.vue",
		Sort:      6,
		Meta:      model.Meta{Title: "微信模块", Icon: "chat-dot-round"},
	})
	grantMenuToAdmin("wechatConfigManager")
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

func grantMenuToAdmin(name string) {
	if global.GVA_DB == nil {
		return
	}
	var menu model.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", name).First(&menu).Error; err != nil {
		return
	}
	var authority model.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return
	}
	_ = global.GVA_DB.Model(&authority).Association("SysBaseMenus").Append(&menu)
}
