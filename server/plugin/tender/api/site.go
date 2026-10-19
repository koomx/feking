package api

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/tender/model"
	"github.com/koomx/feking/server/plugin/tender/service"
	"go.uber.org/zap"
)

type TenderApi struct{}

var tenderService = new(service.TenderService)

func (a *TenderApi) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	list, total, err := tenderService.List(c.Query("regionCode"), c.Query("keyword"), page, pageSize)
	if err != nil {
		global.GVA_LOG.Error("查询招标网址失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, "查询成功", c)
}

func (a *TenderApi) Stats(c *gin.Context) {
	total, list, err := tenderService.Stats(c.Query("regionCode"))
	if err != nil {
		global.GVA_LOG.Error("统计招标网址失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"total": total, "list": list}, c)
}

func (a *TenderApi) Get(c *gin.Context) {
	row, err := tenderService.GetByCode(c.Query("code"))
	if err != nil {
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(row, c)
}

func (a *TenderApi) ByRegion(c *gin.Context) {
	list, err := tenderService.ByRegion(c.Query("regionCode"))
	if err != nil {
		global.GVA_LOG.Error("按地域查询招标网址失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *TenderApi) Create(c *gin.Context) {
	var row model.TenderSite
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	if err := tenderService.Create(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("添加成功", c)
}

func (a *TenderApi) Update(c *gin.Context) {
	var row model.TenderSite
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	if err := tenderService.Update(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("修改成功", c)
}

func (a *TenderApi) Export(c *gin.Context) {
	format := c.DefaultQuery("format", "xlsx")
	body, name, err := tenderService.Export(c.Query("regionCode"), c.Query("keyword"), format)
	if err != nil {
		response.FailWithMessage("导出失败", c)
		return
	}
	writeFile(c, name, body)
}

func (a *TenderApi) Template(c *gin.Context) {
	format := c.DefaultQuery("format", "xlsx")
	body, name, err := tenderService.Template(format)
	if err != nil {
		response.FailWithMessage("导出失败", c)
		return
	}
	writeFile(c, name, body)
}

func (a *TenderApi) Import(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.FailWithMessage("请选择文件", c)
		return
	}
	src, err := file.Open()
	if err != nil {
		response.FailWithMessage("读取文件失败", c)
		return
	}
	defer src.Close()
	result, err := tenderService.Import(file.Filename, src)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

func writeFile(c *gin.Context, name string, body []byte) {
	contentType := "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	if strings.HasSuffix(name, ".csv") {
		contentType = "text/csv; charset=utf-8"
	}
	c.Header("Content-Disposition", "attachment; filename="+name)
	c.Data(200, contentType, body)
}

func (a *TenderApi) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if id <= 0 {
		response.FailWithMessage("缺少记录", c)
		return
	}
	if err := tenderService.Delete(uint(id)); err != nil {
		response.FailWithMessage("删除失败", c)
		return
	}
	response.OkWithMessage("删除成功", c)
}
