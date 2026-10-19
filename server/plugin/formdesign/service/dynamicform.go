package service

import (
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/formdesign/model"
	"github.com/koomx/feking/server/plugin/formdesign/model/request"
	"github.com/koomx/feking/server/utils"
	"github.com/gofrs/uuid/v5"
)

var DynamicForm = new(df)

type df struct{}

// CreateDynamicForm 创建动态表单记录
// Author [yourname](https://github.com/yourname)
func (s *df) CreateDynamicForm(df *model.DynamicForm) (err error) {
	u, err := uuid.NewV4()
	if err != nil {
		return err
	}
	df.UUID = utils.Pointer(u.String())
	err = global.GVA_DB.Create(df).Error
	return err
}

// DeleteDynamicForm 删除动态表单记录
// Author [yourname](https://github.com/yourname)
func (s *df) DeleteDynamicForm(ID string) (err error) {
	err = global.GVA_DB.Delete(&model.DynamicForm{}, "id = ?", ID).Error
	return err
}

// DeleteDynamicFormByIds 批量删除动态表单记录
// Author [yourname](https://github.com/yourname)
func (s *df) DeleteDynamicFormByIds(IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]model.DynamicForm{}, "id in ?", IDs).Error
	return err
}

// UpdateDynamicForm 更新动态表单记录
// Author [yourname](https://github.com/yourname)
func (s *df) UpdateDynamicForm(df model.DynamicForm) (err error) {
	err = global.GVA_DB.Model(&model.DynamicForm{}).Where("id = ?", df.ID).Updates(&df).Error
	return err
}

// GetDynamicForm 根据ID获取动态表单记录
// Author [yourname](https://github.com/yourname)
func (s *df) GetDynamicForm(uuid string) (df model.DynamicForm, err error) {
	err = global.GVA_DB.Where("uuid = ?", uuid).First(&df).Error
	return
}

// GetDynamicFormInfoList 分页获取动态表单记录
// Author [yourname](https://github.com/yourname)
func (s *df) GetDynamicFormInfoList(info request.DynamicFormSearch) (list []model.DynamicForm, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&model.DynamicForm{})
	var dfs []model.DynamicForm
	// 如果有条件搜索 下方会自动创建搜索语句
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	if info.Title != nil && *info.Title != "" {
		db = db.Where("title LIKE ?", "%"+*info.Title+"%")
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Find(&dfs).Error
	return dfs, total, err
}
