package initialize

import (
	"context"
	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	entities := []model.SysBaseMenu{
		{ParentId: 0, Path: "formdesignMenu", Name: "formdesignMenu", Hidden: false, Component: "view/routerHolder.vue", Sort: 0, Meta: model.Meta{Title: "表单管理", Icon: "school"}},
		{ParentId: 0, Path: "df", Name: "df", Hidden: false, Component: "plugin/formdesign/view/dynamicform.vue", Sort: 0, Meta: model.Meta{Title: "动态表单", Icon: ""}},
		{ParentId: 0, Path: "formGenerator/:uuid", Name: "formGenerator", Hidden: false, Component: "plugin/formdesign/view/design.vue", Sort: 0, Meta: model.Meta{Title: "表单设计", Icon: ""}},
		{ParentId: 0, Path: "formView/:uuid", Name: "formView", Hidden: false, Component: "plugin/formdesign/view/view.vue", Sort: 0, Meta: model.Meta{Title: "表单展示", Icon: ""}},
	}
	utils.RegisterMenus(entities...)
	utils.GrantMenusToAdmin("formdesignMenu", "df", "formGenerator", "formView")
}
