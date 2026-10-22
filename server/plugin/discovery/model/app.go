package model

import "github.com/koomx/feking/server/global"

type App struct {
	global.GVA_MODEL
	Name    string `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex"`
	Enabled bool   `json:"enabled" gorm:"column:enabled"`
}

func (App) TableName() string {
	return "discovery_app"
}

type Instance struct {
	global.GVA_MODEL
	AppName  string `json:"appName" gorm:"column:app_name;type:varchar(128);uniqueIndex:uk_discovery_instance"`
	Hostname string `json:"hostname" gorm:"column:hostname;type:varchar(255);uniqueIndex:uk_discovery_instance"`
	Addrs    string `json:"addrs" gorm:"column:addrs;type:varchar(1000)"`
	Env      string `json:"env" gorm:"column:env;type:varchar(64)"`
	Region   string `json:"region" gorm:"column:region;type:varchar(64)"`
	Zone     string `json:"zone" gorm:"column:zone;type:varchar(64)"`
	Version  string `json:"version" gorm:"column:version;type:varchar(64)"`
	Status   uint32 `json:"status" gorm:"column:status"`
	RegAt    int64  `json:"regAt" gorm:"column:reg_at"`
	RenewAt  int64  `json:"renewAt" gorm:"column:renew_at"`
	Online   bool   `json:"online" gorm:"-"`
}

func (Instance) TableName() string {
	return "discovery_instance"
}
