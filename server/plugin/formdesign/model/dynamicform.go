package model

import (
	"github.com/koomx/feking/server/global"
	"gorm.io/datatypes"
)

// DynamicForm 动态表单 结构体
type DynamicForm struct {
	global.GVA_MODEL
	Title       *string        `json:"title" form:"title" gorm:"column:title;comment:;" binding:"required"`  //标题
	Description *string        `json:"description" form:"description" gorm:"column:description;comment:;"`   //介绍
	FormData    datatypes.JSON `json:"formData" form:"formData" gorm:"column:form_data;comment:;type:text;"` //表单数据
	UUID        *string        `json:"uuid" form:"uuid" gorm:"column:uuid;comment:UUID;"`                    //UUID
}

// TableName 动态表单 DynamicForm自定义表名 dynamic_form
func (DynamicForm) TableName() string {
	return "gva_dynamic_form"
}
