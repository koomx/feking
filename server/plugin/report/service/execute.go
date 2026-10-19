package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	datasetReq "github.com/koomx/feking/server/plugin/dataset/model/request"
	datasetService "github.com/koomx/feking/server/plugin/dataset/service"
	reportReq "github.com/koomx/feking/server/plugin/report/model/request"
	reportRes "github.com/koomx/feking/server/plugin/report/model/response"
	"github.com/koomx/feking/server/plugin/report/plugin"
	"github.com/koomx/feking/server/utils/logger"
)

const maxPreviewConcurrency = 4

func (s ReportService) Preview(ctx context.Context, input reportReq.PreviewReport) (reportRes.PreviewResult, error) {
	if input.Definition != nil {
		return s.previewDefinition(ctx, *input.Definition, input.Parameters)
	}
	if input.ReportID == 0 {
		return reportRes.PreviewResult{}, validationError("报表 ID 不合法")
	}

	started := time.Now()
	detail, err := s.Get(ctx, input.ReportID, input.Draft)
	if err != nil {
		return reportRes.PreviewResult{}, err
	}
	if detail.Revision == nil && detail.Report.CanEdit {
		detail, err = s.Get(ctx, input.ReportID, true)
		if err != nil {
			return reportRes.PreviewResult{}, err
		}
	}
	if detail.Revision == nil {
		return reportRes.PreviewResult{}, validationError("报表尚未发布")
	}
	if !input.Draft && detail.Report.Status != "enabled" {
		return reportRes.PreviewResult{}, validationError("报表已停用")
	}
	if input.Draft && !detail.Report.CanEdit {
		return reportRes.PreviewResult{}, ErrReportForbidden
	}
	return executeReportDefinition(ctx, input.ReportID, detail.Revision.ID, detail.Definition, input.Parameters, started)
}

func (s ReportService) previewDefinition(ctx context.Context, definition reportReq.Definition, parameters map[string]any) (reportRes.PreviewResult, error) {
	input := reportReq.SaveReport{
		Name:       "内容块预览",
		Code:       "block_preview",
		Definition: definition,
	}
	if err := normalizeAndValidate(&input); err != nil {
		return reportRes.PreviewResult{}, err
	}
	if err := validateContracts(ctx, &input.Definition); err != nil {
		return reportRes.PreviewResult{}, err
	}
	return executeReportDefinition(ctx, 0, 0, input.Definition, parameters, time.Now())
}

func executeReportDefinition(
	ctx context.Context,
	reportID uint,
	revisionID uint,
	definition reportReq.Definition,
	parameters map[string]any,
	started time.Time,
) (reportRes.PreviewResult, error) {
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(plugin.GetConfig().ExportTimeout)*time.Second)
	defer cancel()
	blocks := definition.Blocks
	results := make([]reportRes.BlockResult, len(blocks))
	jobs := make(chan int)
	workers := maxPreviewConcurrency
	if workers > len(blocks) {
		workers = len(blocks)
	}
	var wait sync.WaitGroup
	for i := 0; i < workers; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := range jobs {
				block := blocks[index]
				result := reportRes.BlockResult{Key: block.Key, Type: block.Type, Title: block.Title, Chart: block.Chart}
				if block.Type != "text" && block.Type != "image" {
					query, bindErr := bindBlockQuery(block, definition.Parameters, parameters)
					if bindErr == nil {
						query.Page, query.PageSize = 1, plugin.GetConfig().PreviewRows
						result.Result, bindErr = datasetService.Service.Dataset.Execute(runCtx, query)
						if bindErr == nil && block.Type == "pivot" {
							result.Result, bindErr = pivotDatasetResult(block, result.Result)
						}
					}
					if bindErr != nil {
						result.Error = safeBlockError(bindErr)
					}
				}
				results[index] = result
			}
		}()
	}
	for index := range blocks {
		select {
		case jobs <- index:
		case <-runCtx.Done():
			for remaining := index; remaining < len(blocks); remaining++ {
				results[remaining] = reportRes.BlockResult{Key: blocks[remaining].Key, Type: blocks[remaining].Type, Title: blocks[remaining].Title, Error: safeBlockError(runCtx.Err())}
			}
			close(jobs)
			wait.Wait()
			logReportExecution(ctx, reportID, revisionID, results, time.Since(started), runCtx.Err())
			return reportRes.PreviewResult{ReportID: reportID, RevisionID: revisionID, Blocks: results}, nil
		}
	}
	close(jobs)
	wait.Wait()
	logReportExecution(ctx, reportID, revisionID, results, time.Since(started), nil)
	return reportRes.PreviewResult{ReportID: reportID, RevisionID: revisionID, Blocks: results}, nil
}

func bindBlockQuery(block reportReq.BlockConfig, parameters []reportReq.ParameterConfig, values map[string]any) (query datasetReq.ExecuteDataset, err error) {
	query = block.Query
	query.DatasetCode, query.Revision = block.DatasetCode, block.Revision
	if query.Parameters == nil {
		query.Parameters = make(map[string]any)
	}
	for _, parameter := range parameters {
		value, supplied := values[parameter.Name]
		if !supplied {
			value, supplied = parameter.DefaultValue, !emptyValue(parameter.DefaultValue)
		}
		if parameter.Required && (!supplied || emptyValue(value)) {
			return query, validationError(fmt.Sprintf("缺少必填报表参数 %s", parameter.Label))
		}
		if !supplied || emptyValue(value) {
			continue
		}
		for _, binding := range parameter.Bindings {
			if binding.BlockKey == block.Key {
				query.Parameters[binding.Parameter] = value
			}
		}
	}
	return query, nil
}

func safeBlockError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return "报表查询超时"
	case errors.Is(err, context.Canceled):
		return "报表查询已取消"
	case errors.Is(err, datasetService.ErrDatasetForbidden):
		return "无数据集执行权限"
	case errors.Is(err, datasetService.ErrDatasetNotFound):
		return "数据集不存在"
	case errors.Is(err, datasetService.ErrDatasetDisabled):
		return "数据集已停用"
	case errors.Is(err, datasetService.ErrDatasetNotPublished):
		return "数据集版本不可用"
	}
	var validation *ValidationError
	if errors.As(err, &validation) {
		return validation.Message
	}
	return "报表查询失败"
}

func logReportExecution(ctx context.Context, reportID, revisionID uint, results []reportRes.BlockResult, duration time.Duration, runErr error) {
	failed, rows := 0, 0
	for _, result := range results {
		rows += len(result.Result.Rows)
		if result.Error != "" {
			failed++
		}
	}
	entry := logger.WithCtx(ctx).Mod("report").Field("report_id", reportID).Field("revision_id", revisionID).
		Field("block_count", len(results)).Field("failed_blocks", failed).Field("rows", rows).Field("duration_ms", duration.Milliseconds())
	if runErr != nil {
		entry.Err(runErr).Error("报表执行完成")
		return
	}
	entry.Info("报表执行完成")
}
