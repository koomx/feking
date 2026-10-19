package service

import (
	"context"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/dataset/model"
	datasetReq "github.com/koomx/feking/server/plugin/dataset/model/request"
)

func (s DatasetService) ListQueryLogs(ctx context.Context, info datasetReq.QueryLogSearch) (list []model.DatasetQueryLog, total int64, err error) {
	limit, offset := info.LimitOffset()
	db := global.GVA_DB.WithContext(ctx).Model(&model.DatasetQueryLog{})
	if code := strings.TrimSpace(info.DatasetCode); code != "" {
		db = db.Where("dataset_code = ?", code)
	}
	if info.Success != nil {
		db = db.Where("success = ?", *info.Success)
	}
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Order("id DESC").Find(&list).Error
	return list, total, err
}
