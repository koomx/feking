import service from '@/utils/request'
// @Tags DynamicForm
// @Summary 创建动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.DynamicForm true "创建动态表单"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /df/createDynamicForm [post]
export const createDynamicForm = (data) => {
  return service({
    url: '/df/createDynamicForm',
    method: 'post',
    data
  })
}

// @Tags DynamicForm
// @Summary 删除动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.DynamicForm true "删除动态表单"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /df/deleteDynamicForm [delete]
export const deleteDynamicForm = (params) => {
  return service({
    url: '/df/deleteDynamicForm',
    method: 'delete',
    params
  })
}

// @Tags DynamicForm
// @Summary 批量删除动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除动态表单"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /df/deleteDynamicForm [delete]
export const deleteDynamicFormByIds = (params) => {
  return service({
    url: '/df/deleteDynamicFormByIds',
    method: 'delete',
    params
  })
}

// @Tags DynamicForm
// @Summary 更新动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.DynamicForm true "更新动态表单"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /df/updateDynamicForm [put]
export const updateDynamicForm = (data) => {
  return service({
    url: '/df/updateDynamicForm',
    method: 'put',
    data
  })
}

// @Tags DynamicForm
// @Summary 用id查询动态表单
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query model.DynamicForm true "用id查询动态表单"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /df/findDynamicForm [get]
export const findDynamicForm = (params) => {
  return service({
    url: '/df/findDynamicForm',
    method: 'get',
    params
  })
}

// @Tags DynamicForm
// @Summary 分页获取动态表单列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取动态表单列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /df/getDynamicFormList [get]
export const getDynamicFormList = (params) => {
  return service({
    url: '/df/getDynamicFormList',
    method: 'get',
    params
  })
}
// @Tags DynamicForm
// @Summary 不需要鉴权的动态表单接口
// @accept application/json
// @Produce application/json
// @Param data query request.DynamicFormSearch true "分页获取动态表单列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /df/getDynamicFormPublic [get]
export const getDynamicFormPublic = () => {
  return service({
    url: '/df/getDynamicFormPublic',
    method: 'get',
  })
}
// GetFormByUUID 根据uuid获取表单json
// @Tags DynamicForm
// @Summary 根据uuid获取表单json
// @accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /df/getformbyuuid [GET]
export const getformbyuuid = () => {
  return service({
    url: '/df/getformbyuuid',
    method: 'GET'
  })
}
