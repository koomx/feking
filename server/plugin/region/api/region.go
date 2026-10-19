package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/region/model"
	"github.com/koomx/feking/server/plugin/region/service"
	"go.uber.org/zap"
)

type RegionApi struct{}

var regionService = new(service.RegionService)

func (a *RegionApi) Children(c *gin.Context) {
	list, err := regionService.Children(c.Query("parentCode"))
	if err != nil {
		global.GVA_LOG.Error("查询下级区划失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *RegionApi) Get(c *gin.Context) {
	row, err := regionService.Get(c.Query("code"))
	if err != nil {
		global.GVA_LOG.Error("查询区划失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(row, c)
}

func (a *RegionApi) List(c *gin.Context) {
	level, _ := strconv.Atoi(c.DefaultQuery("level", "1"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	list, total, err := regionService.List(level, c.Query("parentCode"), c.Query("keyword"), page, pageSize)
	if err != nil {
		global.GVA_LOG.Error("查询区划列表失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	if list == nil {
		list = make([]model.RegionView, 0)
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, "查询成功", c)
}
