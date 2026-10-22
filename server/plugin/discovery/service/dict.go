package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/discovery/model"
)

const (
	envKey    = "discovery:envs"
	regionKey = "discovery:regions"
)

func ListEnvs() ([]model.Env, error) {
	if _, err := open(); err != nil {
		return nil, err
	}
	var list []model.Env
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	if list == nil {
		list = []model.Env{}
	}
	return list, err
}

func CreateEnv(name string) error {
	return createName(name, envKey, "环境已存在", func(name string) (uint, error) {
		row := model.Env{Name: name}
		err := global.GVA_DB.Create(&row).Error
		return row.ID, err
	}, func(id uint) {
		_ = global.GVA_DB.Unscoped().Delete(&model.Env{}, id).Error
	})
}

func DeleteEnv(name string) error {
	name = strings.TrimSpace(name)
	db, err := open()
	if err != nil {
		return err
	}
	var row model.Env
	if err = global.GVA_DB.Where("name = ?", name).First(&row).Error; err != nil {
		return errors.New("环境不存在")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HDel(ctx, envKey, name).Err(); err != nil {
		return errDown
	}
	return global.GVA_DB.Unscoped().Delete(&model.Env{}, row.ID).Error
}

func ListRegions() ([]model.Region, error) {
	if _, err := open(); err != nil {
		return nil, err
	}
	var list []model.Region
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	if list == nil {
		list = []model.Region{}
	}
	return list, err
}

func CreateRegion(name string) error {
	return createName(name, regionKey, "地域已存在", func(name string) (uint, error) {
		row := model.Region{Name: name}
		err := global.GVA_DB.Create(&row).Error
		return row.ID, err
	}, func(id uint) {
		_ = global.GVA_DB.Unscoped().Delete(&model.Region{}, id).Error
	})
}

func DeleteRegion(name string) error {
	name = strings.TrimSpace(name)
	db, err := open()
	if err != nil {
		return err
	}
	var row model.Region
	if err = global.GVA_DB.Where("name = ?", name).First(&row).Error; err != nil {
		return errors.New("地域不存在")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HDel(ctx, regionKey, name).Err(); err != nil {
		return errDown
	}
	return global.GVA_DB.Unscoped().Delete(&model.Region{}, row.ID).Error
}

func createName(name, key, dup string, insert func(string) (uint, error), rollback func(uint)) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("名称不能为空")
	}
	db, err := open()
	if err != nil {
		return err
	}
	id, err := insert(name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return errors.New(dup)
		}
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HSet(ctx, key, name, "1").Err(); err != nil {
		rollback(id)
		return errDown
	}
	return nil
}

func knownEnv(name string) error {
	var n int64
	if err := global.GVA_DB.Model(&model.Env{}).Where("name = ?", name).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return errors.New("环境未定义")
	}
	return nil
}

func knownRegion(name string) error {
	var n int64
	if err := global.GVA_DB.Model(&model.Region{}).Where("name = ?", name).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return errors.New("地域未定义")
	}
	return nil
}
