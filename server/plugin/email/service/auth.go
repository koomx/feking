package service

import (
	"errors"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/system"
	emailutil "github.com/koomx/feking/server/plugin/email/utils"
	"gorm.io/gorm"
)

func (e *EmailService) CreateSender(userID uint, row system.EmailSender) error {
	row.ID = 0
	row.UserID = userID
	return global.GVA_DB.Create(&row).Error
}

func (e *EmailService) UpdateSender(userID uint, row system.EmailSender) error {
	var existing system.EmailSender
	err := global.GVA_DB.Where("id = ? AND user_id = ?", row.ID, userID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("记录不存在")
	}
	if err != nil {
		return err
	}
	return global.GVA_DB.Model(&existing).Updates(map[string]interface{}{
		"name":          row.Name,
		"description":   row.Description,
		"from":          row.From,
		"host":          row.Host,
		"port":          row.Port,
		"secret":        row.Secret,
		"nickname":      row.Nickname,
		"is_ssl":        row.IsSSL,
		"is_login_auth": row.IsLoginAuth,
	}).Error
}

func (e *EmailService) ListSender(userID uint) (list []system.EmailSender, err error) {
	list = make([]system.EmailSender, 0)
	err = global.GVA_DB.Where("user_id = ?", userID).Order("id desc").Find(&list).Error
	return
}

func (e *EmailService) DeleteSender(userID, id uint) error {
	result := global.GVA_DB.Where("id = ? AND user_id = ?", id, userID).Delete(&system.EmailSender{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("记录不存在")
	}
	return nil
}

func (e *EmailService) CreateReceiver(userID uint, row system.EmailReceiver) error {
	row.ID = 0
	row.UserID = userID
	return global.GVA_DB.Create(&row).Error
}

func (e *EmailService) UpdateReceiver(userID uint, row system.EmailReceiver) error {
	var existing system.EmailReceiver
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
		"address":     row.Address,
	}).Error
}

func (e *EmailService) ListReceiver(userID uint) (list []system.EmailReceiver, err error) {
	list = make([]system.EmailReceiver, 0)
	err = global.GVA_DB.Where("user_id = ?", userID).Order("id desc").Find(&list).Error
	return
}

func (e *EmailService) DeleteReceiver(userID, id uint) error {
	result := global.GVA_DB.Where("id = ? AND user_id = ?", id, userID).Delete(&system.EmailReceiver{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("记录不存在")
	}
	return nil
}

func (e *EmailService) SendWithSender(userID, senderID uint, receiverIDs []uint, subject, body string) error {
	if senderID == 0 {
		return errors.New("请选择发件邮箱")
	}
	if len(receiverIDs) == 0 {
		return errors.New("请选择收件邮箱")
	}
	var sender system.EmailSender
	if err := global.GVA_DB.Where("id = ? AND user_id = ?", senderID, userID).First(&sender).Error; err != nil {
		return errors.New("发件邮箱不存在")
	}
	var receivers []system.EmailReceiver
	if err := global.GVA_DB.Where("user_id = ? AND id IN ?", userID, receiverIDs).Find(&receivers).Error; err != nil {
		return err
	}
	if len(receivers) == 0 {
		return errors.New("收件邮箱不存在")
	}
	to := make([]string, 0, len(receivers))
	for _, row := range receivers {
		if row.Address != "" {
			to = append(to, row.Address)
		}
	}
	if len(to) == 0 {
		return errors.New("收件邮箱不存在")
	}
	return emailutil.SendWithAccount(sender.From, sender.Nickname, sender.Secret, sender.Host, sender.Port, sender.IsSSL, sender.IsLoginAuth, to, subject, body)
}
