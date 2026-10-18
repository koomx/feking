package system

import "github.com/koomx/feking/server/global"

// FeishuAuth 用户自己的飞书群机器人
type FeishuAuth struct {
	global.GVA_MODEL
	UserID uint   `json:"userId" gorm:"column:user_id;index;comment:所属用户ID"`
	Name        string `json:"name" gorm:"column:name;comment:群名"`
	Description string `json:"description" gorm:"column:description;type:varchar(500);comment:群用途"`
	Url         string `json:"url" gorm:"column:url;comment:Webhook地址"`
	Token  string `json:"token" gorm:"column:token;comment:签名密钥"`
}

func (FeishuAuth) TableName() string {
	return "feishu_auth"
}
