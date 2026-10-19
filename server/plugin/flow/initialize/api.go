package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := []model.SysApi{
		{
			Path:        "/flow/createFlow",
			Description: "创建流程",
			ApiGroup:    "流程管理",
			Method:      "POST",
		},
		{
			Path:        "/flow/deleteFlow",
			Description: "删除流程",
			ApiGroup:    "流程管理",
			Method:      "DELETE",
		},
		{
			Path:        "/flow/deleteFlowByIds",
			Description: "批量删除流程",
			ApiGroup:    "流程管理",
			Method:      "DELETE",
		},
		{
			Path:        "/flow/updateFlow",
			Description: "更新流程",
			ApiGroup:    "流程管理",
			Method:      "PUT",
		},
		{
			Path:        "/flow/findFlow",
			Description: "查询流程",
			ApiGroup:    "流程管理",
			Method:      "GET",
		},
		{
			Path:        "/flow/getFlowList",
			Description: "获取流程列表",
			ApiGroup:    "流程管理",
			Method:      "GET",
		},
		{
			Path:        "/flow/findGraph",
			Description: "查询流程图",
			ApiGroup:    "流程管理",
			Method:      "GET",
		},
		{
			Path:        "/flow/saveGraph",
			Description: "保存流程图",
			ApiGroup:    "流程管理",
			Method:      "POST",
		},
		{
			Path:        "/flow/startTransitionExample",
			Description: "启动流转示例",
			ApiGroup:    "流程管理",
			Method:      "POST",
		},
		{
			Path:        "/flow/getTransitionExampleStep",
			Description: "获取流转示例当前步骤",
			ApiGroup:    "流程管理",
			Method:      "GET",
		},
		{
			Path:        "/flow/getTransitionExampleList",
			Description: "获取流转示例列表",
			ApiGroup:    "流程管理",
			Method:      "GET",
		},
		{
			Path:        "/flow/transitionExampleNext",
			Description: "流转示例推进下一步",
			ApiGroup:    "流程管理",
			Method:      "POST",
		},
		{
			Path:        "/flow/transitionExampleRollback",
			Description: "流转示例回滚",
			ApiGroup:    "流程管理",
			Method:      "POST",
		},
	}
	utils.RegisterApis(entities...)
	utils.GrantApisToAdmin(entities)
}
