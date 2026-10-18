package system

import "github.com/koomx/feking/server/global"

// EmailReceiver 用户自己的收件邮箱
type EmailReceiver struct {
	global.GVA_MODEL
	UserID      uint   `json:"userId" gorm:"column:user_id;index;comment:所属用户ID"`
	Name        string `json:"name" gorm:"column:name;comment:名称"`
	Description string `json:"description" gorm:"column:description;type:varchar(500);comment:用途"`
	Address     string `json:"address" gorm:"column:address;comment:收件邮箱"`
}

func (EmailReceiver) TableName() string {
	return "email_receiver"
}
