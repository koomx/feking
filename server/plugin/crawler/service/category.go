package service

import (
	"errors"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"gorm.io/gorm"
)

func ListCategory() ([]model.CrawlCategory, error) {
	var list []model.CrawlCategory
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	if list == nil {
		list = []model.CrawlCategory{}
	}
	return list, err
}

func CreateCategory(row model.CrawlCategory) error {
	row.Name = strings.TrimSpace(row.Name)
	if row.Name == "" {
		return errors.New("名称不能为空")
	}
	err := global.GVA_DB.Create(&row).Error
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return errors.New("类型名称已存在")
	}
	return err
}

func UpdateCategory(row model.CrawlCategory) error {
	row.Name = strings.TrimSpace(row.Name)
	if row.ID == 0 || row.Name == "" {
		return errors.New("名称不能为空")
	}
	err := global.GVA_DB.Model(&model.CrawlCategory{}).Where("id = ?", row.ID).Update("name", row.Name).Error
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return errors.New("类型名称已存在")
	}
	return err
}

func DeleteCategory(id uint) error {
	if id == 0 {
		return errors.New("缺少记录")
	}
	return global.GVA_DB.Delete(&model.CrawlCategory{}, id).Error
}

func CategoryExists(id uint) error {
	var row model.CrawlCategory
	err := global.GVA_DB.First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("类型不存在")
	}
	return err
}
