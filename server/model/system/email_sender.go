package system

import "github.com/koomx/feking/server/global"

// EmailSender 用户自己的发信邮箱
type EmailSender struct {
	global.GVA_MODEL
	UserID      uint   `json:"userId" gorm:"column:user_id;index;comment:所属用户ID"`
	Name        string `json:"name" gorm:"column:name;comment:配置名称"`
	Description string `json:"description" gorm:"column:description;type:varchar(500);comment:用途"`
	From        string `json:"from" gorm:"column:from;comment:发件邮箱"`
	Host        string `json:"host" gorm:"column:host;comment:SMTP服务器"`
	Port        int    `json:"port" gorm:"column:port;comment:端口"`
	Secret      string `json:"secret" gorm:"column:secret;comment:授权码"`
	Nickname    string `json:"nickname" gorm:"column:nickname;comment:发件人昵称"`
	IsSSL       bool   `json:"isSSL" gorm:"column:is_ssl;comment:是否SSL"`
	IsLoginAuth bool   `json:"isLoginAuth" gorm:"column:is_login_auth;comment:是否LoginAuth"`
}

func (EmailSender) TableName() string {
	return "email_sender"
}
