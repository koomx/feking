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
		Path:      "crawl",
		Name:      "crawl",
		Hidden:    false,
		Component: "plugin/crawl/view/index.vue",
		Sort:      12,
		Meta:      model.Meta{Title: "网页抓取", Icon: "link"},
	})
	if global.GVA_DB == nil {
		return
	}
	var menu model.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", "crawl").First(&menu).Error; err != nil {
		return
	}
	var authority model.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return
	}
	_ = global.GVA_DB.Model(&authority).Association("SysBaseMenus").Append(&menu)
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
