package initialize

import (
	"context"
	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := []model.SysApi{
		{Path: "/df/createDynamicForm", Description: "新增动态表单", ApiGroup: "动态表单", Method: "POST"},
		{Path: "/df/deleteDynamicForm", Description: "删除动态表单", ApiGroup: "动态表单", Method: "DELETE"},
		{Path: "/df/deleteDynamicFormByIds", Description: "批量删除动态表单", ApiGroup: "动态表单", Method: "DELETE"},
		{Path: "/df/updateDynamicForm", Description: "更新动态表单", ApiGroup: "动态表单", Method: "PUT"},
		{Path: "/df/findDynamicForm", Description: "根据ID获取动态表单", ApiGroup: "动态表单", Method: "GET"},
		{Path: "/df/getDynamicFormList", Description: "获取动态表单列表", ApiGroup: "动态表单", Method: "GET"}}
	utils.RegisterApis(entities...)
	utils.GrantApisToAdmin(entities)
}
