package api

import (
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/formdesign/model"
	"github.com/koomx/feking/server/plugin/formdesign/model/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var DynamicForm = new(df)

type df struct{}

// CreateDynamicForm 创建动态表单
// @Tags DynamicForm
// @Summary 创建动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.DynamicForm true "创建动态表单"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /df/createDynamicForm [post]
func (a *df) CreateDynamicForm(c *gin.Context) {
	var info model.DynamicForm
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceDynamicForm.CreateDynamicForm(&info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)
}

// DeleteDynamicForm 删除动态表单
// @Tags DynamicForm
// @Summary 删除动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.DynamicForm true "删除动态表单"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /df/deleteDynamicForm [delete]
func (a *df) DeleteDynamicForm(c *gin.Context) {
	ID := c.Query("ID")
	err := serviceDynamicForm.DeleteDynamicForm(ID)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteDynamicFormByIds 批量删除动态表单
// @Tags DynamicForm
// @Summary 批量删除动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /df/deleteDynamicFormByIds [delete]
func (a *df) DeleteDynamicFormByIds(c *gin.Context) {
	IDs := c.QueryArray("IDs[]")
	err := serviceDynamicForm.DeleteDynamicFormByIds(IDs)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// UpdateDynamicForm 更新动态表单
// @Tags DynamicForm
// @Summary 更新动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.DynamicForm true "更新动态表单"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /df/updateDynamicForm [put]
func (a *df) UpdateDynamicForm(c *gin.Context) {
	var info model.DynamicForm
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceDynamicForm.UpdateDynamicForm(info)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// FindDynamicForm 用id查询动态表单
// @Tags DynamicForm
// @Summary 用id查询动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.DynamicForm true "用id查询动态表单"
// @Success 200 {object} response.Response{data=model.DynamicForm,msg=string} "查询成功"
// @Router /df/findDynamicForm [get]
func (a *df) FindDynamicForm(c *gin.Context) {
	ID := c.Query("uuid")
	redf, err := serviceDynamicForm.GetDynamicForm(ID)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(redf, c)
}

// GetDynamicFormList 分页获取动态表单列表
// @Tags DynamicForm
// @Summary 分页获取动态表单列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.DynamicFormSearch true "分页获取动态表单列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /df/getDynamicFormList [get]
func (a *df) GetDynamicFormList(c *gin.Context) {
	var pageInfo request.DynamicFormSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceDynamicForm.GetDynamicFormInfoList(pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}
