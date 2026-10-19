package api

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	commonRes "github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/report/model"
	reportReq "github.com/koomx/feking/server/plugin/report/model/request"
	reportRes "github.com/koomx/feking/server/plugin/report/model/response"
	reportSvc "github.com/koomx/feking/server/plugin/report/service"
	"github.com/koomx/feking/server/utils/logger"
	"github.com/gin-gonic/gin"
)

type reportAPI struct{}

// CreateReport
// @Tags Report
// @Summary 创建报表草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.SaveReport true "报表配置"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/createReport [post]
func (a *reportAPI) CreateReport(c *gin.Context) {
	var input reportReq.SaveReport
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	detail, err := reportService.Create(c.Request.Context(), input)
	if err != nil {
		fail(c, "创建报表失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// UpdateReport
// @Tags Report
// @Summary 更新报表草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.SaveReport true "报表配置"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/updateReport [put]
func (a *reportAPI) UpdateReport(c *gin.Context) {
	var input reportReq.SaveReport
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	detail, err := reportService.Update(c.Request.Context(), input)
	if err != nil {
		fail(c, "更新报表失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// DeleteReport
// @Tags Report
// @Summary 删除报表
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "报表 ID"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /report/deleteReport [delete]
func (a *reportAPI) DeleteReport(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	if err = reportService.Delete(c.Request.Context(), id); err != nil {
		fail(c, "删除报表失败", err)
		return
	}
	commonRes.OkWithMessage("删除成功", c)
}

// GetReportList
// @Tags Report
// @Summary 分页获取报表列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query reportReq.ReportSearch true "筛选和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]model.Report},msg=string}
// @Router /report/getReportList [get]
func (a *reportAPI) GetReportList(c *gin.Context) {
	var input reportReq.ReportSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage("查询参数不合法", c)
		return
	}
	input.NormalizePagination()
	list, total, err := reportService.List(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取报表列表失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// FindReport
// @Tags Report
// @Summary 获取报表详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "报表 ID"
// @Param draft query bool false "是否读取草稿版本"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/findReport [get]
func (a *reportAPI) FindReport(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	draft, _ := strconv.ParseBool(c.DefaultQuery("draft", "false"))
	detail, err := reportService.Get(c.Request.Context(), id, draft)
	if err != nil {
		fail(c, "获取报表失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// PublishReport
// @Tags Report
// @Summary 发布报表版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.PublishReport true "报表版本"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/publishReport [post]
func (a *reportAPI) PublishReport(c *gin.Context) {
	var input reportReq.PublishReport
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	detail, err := reportService.Publish(c.Request.Context(), input.ReportID, input.Version)
	if err != nil {
		fail(c, "发布报表失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// SetReportEnabled
// @Tags Report
// @Summary 启停报表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.SetReportEnabled true "报表状态"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/setReportEnabled [put]
func (a *reportAPI) SetReportEnabled(c *gin.Context) {
	var input reportReq.SetReportEnabled
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	detail, err := reportService.SetEnabled(c.Request.Context(), input.ReportID, input.Version, input.Enabled)
	if err != nil {
		fail(c, "更新报表状态失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// RollbackReport
// @Tags Report
// @Summary 回滚报表版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.RollbackReport true "回滚版本"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/rollbackReport [post]
func (a *reportAPI) RollbackReport(c *gin.Context) {
	var input reportReq.RollbackReport
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	detail, err := reportService.Rollback(c.Request.Context(), input.ReportID, input.Revision, input.Version)
	if err != nil {
		fail(c, "回滚报表失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// PreviewReport
// @Tags Report
// @Summary 预览报表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.PreviewReport true "预览参数"
// @Success 200 {object} commonRes.Response{data=reportRes.PreviewResult,msg=string}
// @Router /report/previewReport [post]
func (a *reportAPI) PreviewReport(c *gin.Context) {
	var input reportReq.PreviewReport
	if err := c.ShouldBindJSON(&input); err != nil || (input.ReportID == 0 && input.Definition == nil) {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	result, err := reportService.Preview(c.Request.Context(), input)
	if err != nil {
		fail(c, "预览报表失败", err)
		return
	}
	commonRes.OkWithData(result, c)
}

// CreateExport
// @Tags Report
// @Summary 创建报表导出任务
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.CreateExport true "导出参数"
// @Success 200 {object} commonRes.Response{data=model.Run,msg=string}
// @Router /report/createExport [post]
func (a *reportAPI) CreateExport(c *gin.Context) {
	var input reportReq.CreateExport
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	run, err := reportService.CreateExport(c.Request.Context(), input)
	if err != nil {
		fail(c, "创建导出任务失败", err)
		return
	}
	commonRes.OkWithData(run, c)
}

// GetRunList
// @Tags Report
// @Summary 分页获取导出任务
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query reportReq.RunSearch true "筛选和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]model.Run},msg=string}
// @Router /report/getRunList [get]
func (a *reportAPI) GetRunList(c *gin.Context) {
	var input reportReq.RunSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage("查询参数不合法", c)
		return
	}
	input.NormalizePagination()
	list, total, err := reportService.ListRuns(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取导出任务失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// FindRun
// @Tags Report
// @Summary 获取导出任务详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "任务 ID"
// @Success 200 {object} commonRes.Response{data=model.Run,msg=string}
// @Router /report/findRun [get]
func (a *reportAPI) FindRun(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	run, err := reportService.GetRun(c.Request.Context(), id)
	if err != nil {
		fail(c, "获取导出任务失败", err)
		return
	}
	commonRes.OkWithData(run, c)
}

// CancelRun
// @Tags Report
// @Summary 取消导出任务
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "任务 ID"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /report/cancelRun [post]
func (a *reportAPI) CancelRun(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	if err = reportService.CancelRun(c.Request.Context(), id); err != nil {
		fail(c, "取消导出任务失败", err)
		return
	}
	commonRes.OkWithMessage("取消请求已提交", c)
}

// DownloadArtifact
// @Tags Report
// @Summary 下载报表文件
// @Security ApiKeyAuth
// @Produce application/octet-stream
// @Param runID query int true "导出任务 ID"
// @Success 200 {file} file "报表文件"
// @Router /report/downloadArtifact [get]
func (a *reportAPI) DownloadArtifact(c *gin.Context) {
	id, err := parseID(c.Query("runID"))
	if err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	run, err := reportService.GetRun(c.Request.Context(), id)
	if err != nil {
		fail(c, "下载报表失败", err)
		return
	}
	if run.Status != "success" || run.Artifact == nil {
		commonRes.FailWithMessage("报表文件尚未生成", c)
		return
	}
	if run.Artifact.ExpiresAt != nil && run.Artifact.ExpiresAt.Before(time.Now()) {
		commonRes.FailWithMessage("报表文件已过期", c)
		return
	}
	reader, err := reportSvc.OpenFile(c.Request.Context(), *run.Artifact)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("report").Err(err).Field("run_id", run.ID).Error("download report artifact failed")
		commonRes.FailWithMessage("报表文件读取失败", c)
		return
	}
	defer reader.Close()
	contentType := run.Artifact.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	contentLength := run.Artifact.Size
	responseReader := io.Reader(reader)
	if run.Artifact.Size > 0 {
		responseReader = io.LimitReader(reader, run.Artifact.Size)
	}
	c.DataFromReader(http.StatusOK, contentLength, contentType, responseReader, map[string]string{
		"Content-Disposition":    mime.FormatMediaType("attachment", map[string]string{"filename": run.Artifact.FileName}),
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	})
}

// SaveSchedule
// @Tags Report
// @Summary 保存报表调度
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.SaveSchedule true "调度配置"
// @Success 200 {object} commonRes.Response{data=model.Schedule,msg=string}
// @Router /report/saveSchedule [post]
func (a *reportAPI) SaveSchedule(c *gin.Context) {
	var input reportReq.SaveSchedule
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	schedule, err := reportService.SaveSchedule(c.Request.Context(), input)
	if err != nil {
		fail(c, "保存报表调度失败", err)
		return
	}
	commonRes.OkWithData(schedule, c)
}

// DeleteSchedule
// @Tags Report
// @Summary 删除报表调度
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "调度 ID"
// @Success 200 {object} commonRes.Response{msg=string}
// @Router /report/deleteSchedule [delete]
func (a *reportAPI) DeleteSchedule(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		commonRes.FailWithMessage(err.Error(), c)
		return
	}
	if err = reportService.DeleteSchedule(c.Request.Context(), id); err != nil {
		fail(c, "删除报表调度失败", err)
		return
	}
	commonRes.OkWithMessage("删除成功", c)
}

// GetScheduleList
// @Tags Report
// @Summary 分页获取报表调度
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query reportReq.ScheduleSearch true "筛选和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]model.Schedule},msg=string}
// @Router /report/getScheduleList [get]
func (a *reportAPI) GetScheduleList(c *gin.Context) {
	var input reportReq.ScheduleSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		commonRes.FailWithMessage("查询参数不合法", c)
		return
	}
	input.NormalizePagination()
	list, total, err := reportService.ListSchedules(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取报表调度失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// CopyReport
// @Tags Report
// @Summary 复制报表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.CopyReport true "复制配置"
// @Success 200 {object} commonRes.Response{data=reportRes.ReportDetail,msg=string}
// @Router /report/copyReport [post]
func (a *reportAPI) CopyReport(c *gin.Context) {
	var input reportReq.CopyReport
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	detail, err := reportService.Copy(c.Request.Context(), input)
	if err != nil {
		fail(c, "复制报表失败", err)
		return
	}
	commonRes.OkWithData(detail, c)
}

// GetRevisionList
// @Tags Report
// @Summary 分页获取报表版本
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query reportReq.RevisionSearch true "报表 ID 和分页"
// @Success 200 {object} commonRes.Response{data=commonRes.PageResult{list=[]reportRes.RevisionSummary},msg=string}
// @Router /report/getRevisionList [get]
func (a *reportAPI) GetRevisionList(c *gin.Context) {
	var input reportReq.RevisionSearch
	if err := c.ShouldBindQuery(&input); err != nil || input.ReportID == 0 {
		commonRes.FailWithMessage("查询参数不合法", c)
		return
	}
	input.NormalizePagination()
	list, total, err := reportService.ListRevisions(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取报表版本失败", err)
		return
	}
	commonRes.OkWithDetailed(commonRes.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// GetReportConfig
// @Tags Report
// @Summary 获取报表运行配置
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} commonRes.Response{data=model.ReportConfig,msg=string}
// @Router /report/getReportConfig [get]
func (a *reportAPI) GetReportConfig(c *gin.Context) {
	value, err := configService.Get(c.Request.Context())
	if err != nil {
		fail(c, "获取报表配置失败", err)
		return
	}
	commonRes.OkWithData(value, c)
}

// UpdateReportConfig
// @Tags Report
// @Summary 更新报表运行配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body reportReq.UpdateReportConfig true "报表运行配置"
// @Success 200 {object} commonRes.Response{data=model.ReportConfig,msg=string}
// @Router /report/updateReportConfig [put]
func (a *reportAPI) UpdateReportConfig(c *gin.Context) {
	var input reportReq.UpdateReportConfig
	if err := c.ShouldBindJSON(&input); err != nil {
		commonRes.FailWithMessage("请求参数不合法", c)
		return
	}
	value, err := configService.Update(c.Request.Context(), input)
	if err != nil {
		fail(c, "更新报表配置失败", err)
		return
	}
	commonRes.OkWithData(value, c)
}

func parseID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("ID 不合法")
	}
	return uint(id), nil
}

func fail(c *gin.Context, message string, err error) {
	logger.WithCtx(c.Request.Context()).Mod("report").Err(err).Error(message)
	switch {
	case errors.Is(err, reportSvc.ErrReportForbidden):
		commonRes.FailWithDetailed(gin.H{"reason": "forbidden"}, "无报表访问权限", c)
	case errors.Is(err, reportSvc.ErrReportNotFound), errors.Is(err, reportSvc.ErrRunNotFound):
		commonRes.FailWithDetailed(gin.H{"reason": "not_found"}, err.Error(), c)
	case errors.Is(err, reportSvc.ErrReportConflict), errors.Is(err, reportSvc.ErrReportConfigConflict):
		commonRes.FailWithDetailed(gin.H{"reason": "conflict"}, err.Error(), c)
	case errors.Is(err, reportSvc.ErrReportLimit):
		commonRes.FailWithDetailed(gin.H{"reason": "limit"}, err.Error(), c)
	case errors.Is(err, reportSvc.ErrReportBusy):
		commonRes.FailWithDetailed(gin.H{"reason": "busy"}, err.Error(), c)
	default:
		var validation *reportSvc.ValidationError
		if errors.As(err, &validation) {
			commonRes.FailWithDetailed(gin.H{"reason": "validation"}, validation.Error(), c)
			return
		}
		traceID := logger.FromCtx(c.Request.Context()).GetTraceID()
		commonRes.FailWithDetailed(gin.H{"reason": "internal", "traceID": traceID}, message+"，请联系管理员", c)
	}
}

var (
	_ = model.Report{}
	_ = reportRes.ReportDetail{}
)
