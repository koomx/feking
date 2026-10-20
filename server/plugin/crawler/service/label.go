package service

import (
	"errors"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
)

func ListLabel() ([]model.CrawlLabel, error) {
	var list []model.CrawlLabel
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	if list == nil {
		list = []model.CrawlLabel{}
	}
	return list, err
}

func CreateLabel(row model.CrawlLabel) error {
	row.Name = strings.TrimSpace(row.Name)
	if row.Name == "" {
		return errors.New("名称不能为空")
	}
	err := global.GVA_DB.Create(&row).Error
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return errors.New("名称已存在")
	}
	return err
}

func UpdateLabel(row model.CrawlLabel) error {
	row.Name = strings.TrimSpace(row.Name)
	if row.ID == 0 || row.Name == "" {
		return errors.New("名称不能为空")
	}
	err := global.GVA_DB.Model(&model.CrawlLabel{}).Where("id = ?", row.ID).Update("name", row.Name).Error
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return errors.New("名称已存在")
	}
	return err
}

func DeleteLabel(id uint) error {
	if id == 0 {
		return errors.New("缺少记录")
	}
	return global.GVA_DB.Delete(&model.CrawlLabel{}, id).Error
}
