package service

import (
	"errors"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/system"
	"gorm.io/gorm"
)

func (e *FeishuService) CreateAuth(userID uint, row system.FeishuAuth) error {
	row.ID = 0
	row.UserID = userID
	return global.GVA_DB.Create(&row).Error
}

func (e *FeishuService) UpdateAuth(userID uint, row system.FeishuAuth) error {
	var existing system.FeishuAuth
	err := global.GVA_DB.Where("id = ? AND user_id = ?", row.ID, userID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("记录不存在")
	}
	if err != nil {
		return err
	}
	return global.GVA_DB.Model(&existing).Updates(map[string]interface{}{
		"name":        row.Name,
		"description": row.Description,
		"url":         row.Url,
		"token": row.Token,
	}).Error
}

func (e *FeishuService) ListAuth(userID uint) (list []system.FeishuAuth, err error) {
	list = make([]system.FeishuAuth, 0)
	err = global.GVA_DB.Where("user_id = ?", userID).Order("id desc").Find(&list).Error
	return
}

func (e *FeishuService) DeleteAuth(userID, id uint) error {
	result := global.GVA_DB.Where("id = ? AND user_id = ?", id, userID).Delete(&system.FeishuAuth{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("记录不存在")
	}
	return nil
}
