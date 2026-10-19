package service

import (
	"encoding/json"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/region/data"
	"github.com/koomx/feking/server/plugin/region/model"
	"gorm.io/gorm"
)

type RegionService struct{}

func (s *RegionService) Seed() error {
	if global.GVA_DB == nil {
		return nil
	}
	var count int64
	if err := global.GVA_DB.Model(&model.Region{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return s.ensureNational()
	}
	var rows []model.Region
	if err := json.Unmarshal(data.JSON, &rows); err != nil {
		return err
	}
	for i := range rows {
		rows[i].Enabled = 1
	}
	if err := global.GVA_DB.CreateInBatches(rows, 200).Error; err != nil {
		return err
	}
	return s.ensureNational()
}

func (s *RegionService) ensureNational() error {
	var count int64
	if err := global.GVA_DB.Model(&model.Region{}).Where("code = ?", "000000000000").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return global.GVA_DB.Create(&model.Region{
		Code:    "000000000000",
		Name:    "全国",
		Level:   0,
		Enabled: 1,
	}).Error
}

func (s *RegionService) Children(parentCode string) ([]model.RegionView, error) {
	db := s.baseQuery().Where("sys_region.enabled = ?", 1)
	if parentCode == "" {
		db = db.Where("sys_region.level = ?", 1)
	} else {
		db = db.Where("sys_region.parent_code = ?", parentCode)
	}
	var list []model.RegionView
	err := db.Order("sys_region.code").Find(&list).Error
	if list == nil {
		list = make([]model.RegionView, 0)
	}
	return list, err
}

func (s *RegionService) Get(code string) (model.RegionView, error) {
	var row model.RegionView
	err := s.baseQuery().Where("sys_region.code = ? AND sys_region.enabled = ?", code, 1).Take(&row).Error
	return row, err
}

func (s *RegionService) List(level int, parentCode, keyword string, page, pageSize int) (list []model.RegionView, total int64, err error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 500 {
		pageSize = 20
	}
	db := s.baseQuery().Where("sys_region.enabled = ?", 1)
	if level > 0 {
		db = db.Where("sys_region.level = ?", level)
	}
	if parentCode != "" {
		db = db.Where("sys_region.parent_code = ?", parentCode)
	}
	if keyword != "" {
		db = db.Where("sys_region.name LIKE ?", "%"+keyword+"%")
	}
	if err = db.Count(&total).Error; err != nil {
		return
	}
	err = db.Order("sys_region.code").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return
}

func (s *RegionService) baseQuery() *gorm.DB {
	return global.GVA_DB.Model(&model.Region{}).
		Select("sys_region.*, parent.name AS parent_name").
		Joins("LEFT JOIN sys_region AS parent ON parent.code = sys_region.parent_code")
}
