package model

import "github.com/koomx/feking/server/global"

type Env struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(64);uniqueIndex"`
}

func (Env) TableName() string { return "discovery_env" }

type Region struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(64);uniqueIndex"`
}

func (Region) TableName() string { return "discovery_region" }
