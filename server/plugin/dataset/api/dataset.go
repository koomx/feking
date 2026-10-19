package api

import (
	"strconv"

	commonReq "github.com/koomx/feking/server/model/common/request"
	commonRes "github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/dataset/model"
	datasetReq "github.com/koomx/feking/server/plugin/dataset/model/request"
	datasetRes "github.com/koomx/feking/server/plugin/dataset/model/response"
	"github.com/koomx/feking/server/utils/logger"
	"github.com/gin-gonic/gin"
)

type datasetAPI struct{}

// CreateDataset
// @Tags Dataset
// @Summary 创建数据集草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.SaveDataset true "数据集配置"
// @Success 200 {object} commonRes.Response{data=model.Dataset,msg=string}
// @Router /dataset/createDataset [post]
func (a *datasetAPI) CreateDataset(c *gin.Context) {
	var input datasetReq.SaveDataset
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	dataset, err := datasetService.Create(c.Request.Context(), input)
	if err != nil {
		fail(c, "创建数据集失败", err)
		return
	}
	commonRes.OkWithData(dataset, c)
}

// UpdateDataset
// @Tags Dataset
// @Summary 更新数据集草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.SaveDataset true "数据集配置"
// @Success 200 {object} commonRes.Response{data=model.Dataset,msg=string}
// @Router /dataset/updateDataset [put]
func (a *datasetAPI) UpdateDataset(c *gin.Context) {
	var input datasetReq.SaveDataset
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	dataset, err := datasetService.Update(c.Request.Context(), input)
	if err != nil {
		fail(c, "更新数据集失败", err)
		return
	}
	commonRes.OkWithData(dataset, c)
}

// DeleteDataset
// @Tags Dataset
// @Summary 删除数据集
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "数据集ID"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /dataset/deleteDataset [delete]
func (a *datasetAPI) DeleteDataset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil || id == 0 {
		commonRes.FailWithMessage("数据集 ID 不合法", c)
		return
	}
	if err = datasetService.Delete(c.Request.Context(), uint(id)); err != nil {
		fail(c, "删除数据集失败", err)
		return
	}
	commonRes.OkWithMessage("删除成功", c)
}

// GetDatasetList
// @Tags Dataset
// @Summary 分页获取数据集列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query datasetReq.DatasetSearch true "筛选和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]model.Dataset},msg=string}
// @Router /dataset/getDatasetList [get]
func (a *datasetAPI) GetDatasetList(c *gin.Context) {
	var input datasetReq.DatasetSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := datasetService.List(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取数据集列表失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{
		List: list, Total: total, Page: input.Page, PageSize: input.PageSize,
	}, "获取成功", c)
}

// FindDataset
// @Tags Dataset
// @Summary 获取数据集草稿详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "数据集ID"
// @Success 200 {object} commonRes.Response{data=datasetRes.DatasetDetail,msg=string}
// @Router /dataset/findDataset [get]
func (a *datasetAPI) FindDataset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil || id == 0 {
		commonRes.FailWithMessage("数据集 ID 不合法", c)
		return
	}
	detail, err := datasetService.Get(c.Request.Context(), uint(id))
	if err != nil {
		fail(c, "获取数据集失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// PublishDataset
// @Tags Dataset
// @Summary 发布数据集草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body commonReq.GetById true "数据集ID"
// @Success 200 {object} commonRes.Response{data=model.Dataset,msg=string}
// @Router /dataset/publishDataset [post]
func (a *datasetAPI) PublishDataset(c *gin.Context) {
	var input commonReq.GetById
	if err := c.ShouldBindJSON(&input); err != nil || input.ID <= 0 {
		commonRes.FailWithMessage("数据集 ID 不合法", c)
		return
	}
	dataset, err := datasetService.Publish(c.Request.Context(), uint(input.ID))
	if err != nil {
		fail(c, "发布数据集失败", err)
		return
	}
	commonRes.OkWithData(dataset, c)
}

// TestDataset
// @Tags Dataset
// @Summary 测试数据集草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.TestDataset true "草稿测试请求"
// @Success 200 {object} commonRes.Response{data=datasetRes.DatasetResult,msg=string}
// @Router /dataset/testDataset [post]
func (a *datasetAPI) TestDataset(c *gin.Context) {
	var input datasetReq.TestDataset
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	result, err := datasetService.TestDraft(c.Request.Context(), input)
	if err != nil {
		fail(c, "测试数据集失败", err)
		return
	}
	commonRes.OkWithData(result, c)
}

// DescribeDataset
// @Tags Dataset
// @Summary 获取已发布数据集契约
// @Security ApiKeyAuth
// @Produce application/json
// @Param code query string true "Dataset Code"
// @Param revision query int false "发布版本，0为当前版本"
// @Success 200 {object} commonRes.Response{data=datasetRes.DatasetDescription,msg=string}
// @Router /dataset/describeDataset [get]
func (a *datasetAPI) DescribeDataset(c *gin.Context) {
	revision, _ := strconv.Atoi(c.DefaultQuery("revision", "0"))
	description, err := datasetService.Describe(c.Request.Context(), c.Query("code"), revision)
	if err != nil {
		fail(c, "获取数据集契约失败", err)
		return
	}
	commonRes.OkWithData(description, c)
}

// ExecuteDataset
// @Tags Dataset
// @Summary 执行已发布数据集
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.ExecuteDataset true "统一查询请求"
// @Success 200 {object} commonRes.Response{data=datasetRes.DatasetResult,msg=string}
// @Router /dataset/executeDataset [post]
func (a *datasetAPI) ExecuteDataset(c *gin.Context) {
	var input datasetReq.ExecuteDataset
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	result, err := datasetService.Execute(c.Request.Context(), input)
	if err != nil {
		fail(c, "执行数据集失败", err)
		return
	}
	commonRes.OkWithData(result, c)
}

// GetTables
// @Tags Dataset
// @Summary 获取当前 GORM 连接的数据表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query datasetReq.MetadataSearch true "连接、搜索和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]datasetRes.TableInfo},msg=string}
// @Router /dataset/getTables [get]
func (a *datasetAPI) GetTables(c *gin.Context) {
	var input datasetReq.MetadataSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := datasetService.ListTables(c.Request.Context(), input.ConnectionAlias, input.Keyword, input.Page, input.PageSize)
	if err != nil {
		fail(c, "获取数据表失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// GetColumns
// @Tags Dataset
// @Summary 获取数据表字段
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query datasetReq.ColumnSearch true "连接和数据表"
// @Success 200 {object} commonRes.Response{data=[]datasetRes.ColumnInfo,msg=string}
// @Router /dataset/getColumns [get]
func (a *datasetAPI) GetColumns(c *gin.Context) {
	var input datasetReq.ColumnSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	columns, err := datasetService.ListColumns(c.Request.Context(), input.ConnectionAlias, input.TableName)
	if err != nil {
		fail(c, "获取字段失败", err)
		return
	}
	commonRes.OkWithData(columns, c)
}

// GetConnections
// @Tags Dataset
// @Summary 获取已初始化的 GORM 连接别名
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} commonRes.Response{data=[]string,msg=string}
// @Router /dataset/getConnections [get]
func (a *datasetAPI) GetConnections(c *gin.Context) {
	commonRes.OkWithData(datasetService.ListConnections(c.Request.Context()), c)
}

// ParseSQL
// @Tags Dataset
// @Summary 解析只读 SQL 参数，可选检测数据库有效性并返回字段
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.ParseSQL true "SQL"
// @Success 200 {object} commonRes.Response{data=datasetRes.SQLParameters,msg=string}
// @Router /dataset/parseSQL [post]
func (a *datasetAPI) ParseSQL(c *gin.Context) {
	var input datasetReq.ParseSQL
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	parameters, optionalParameters, err := datasetService.ParseSQL(input.SQL)
	if err != nil {
		fail(c, "SQL 校验失败", err)
		return
	}
	var columns []datasetRes.ColumnInfo
	if input.Inspect {
		columns, err = datasetService.InspectSQL(c.Request.Context(), input.ConnectionAlias, input.SQL)
		if err != nil {
			fail(c, "SQL 检测失败", err)
			return
		}
	}
	commonRes.OkWithData(datasetRes.SQLParameters{
		Parameters:         parameters,
		OptionalParameters: optionalParameters,
		Columns:            columns,
	}, c)
}

// GetQueryLogs
// @Tags Dataset
// @Summary 分页获取数据集查询审计日志
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query datasetReq.QueryLogSearch true "筛选和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]model.DatasetQueryLog},msg=string}
// @Router /dataset/getQueryLogs [get]
func (a *datasetAPI) GetQueryLogs(c *gin.Context) {
	var input datasetReq.QueryLogSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := datasetService.ListQueryLogs(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取查询日志失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{
		List: list, Total: total, Page: input.Page, PageSize: input.PageSize,
	}, "获取成功", c)
}

// UpdateFields
// @Tags Dataset
// @Summary 更新数据集草稿字段
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.UpdateFields true "字段配置"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /dataset/updateDatasetFields [put]
func (a *datasetAPI) UpdateFields(c *gin.Context) {
	var input datasetReq.UpdateFields
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	if err := datasetService.UpdateFields(c.Request.Context(), input); err != nil {
		fail(c, "更新字段失败", err)
		return
	}
	commonRes.OkWithMessage("更新成功", c)
}

// UpdateParameters
// @Tags Dataset
// @Summary 更新数据集草稿参数
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.UpdateParameters true "参数配置"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /dataset/updateDatasetParameters [put]
func (a *datasetAPI) UpdateParameters(c *gin.Context) {
	var input datasetReq.UpdateParameters
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	if err := datasetService.UpdateParameters(c.Request.Context(), input); err != nil {
		fail(c, "更新参数失败", err)
		return
	}
	commonRes.OkWithMessage("更新成功", c)
}

// UpdateGrants
// @Tags Dataset
// @Summary 更新数据集角色授权
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body datasetReq.UpdateGrants true "授权配置"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /dataset/updateDatasetGrants [put]
func (a *datasetAPI) UpdateGrants(c *gin.Context) {
	var input datasetReq.UpdateGrants
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	if err := datasetService.UpdateGrants(c.Request.Context(), input); err != nil {
		fail(c, "更新授权失败", err)
		return
	}
	commonRes.OkWithMessage("更新成功", c)
}

func fail(c *gin.Context, message string, err error) {
	logger.WithCtx(c.Request.Context()).Mod("dataset").Err(err).Error(message)
	commonRes.FailWithMessage(message+": "+err.Error(), c)
}

var (
	_ = model.Dataset{}
	_ = datasetRes.DatasetResult{}
)
