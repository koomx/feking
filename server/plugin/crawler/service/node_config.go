package service

import (
	"errors"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"gorm.io/gorm"
)

func nodeExists(siteID, mapID uint) error {
	var site model.CrawlSite
	if err := global.GVA_DB.First(&site, siteID).Error; err != nil {
		return errors.New("站点不存在")
	}
	if mapID == 0 {
		return nil
	}
	var node model.CrawlMap
	if err := global.GVA_DB.Where("id = ? AND site_id = ?", mapID, siteID).First(&node).Error; err != nil {
		return errors.New("节点不存在")
	}
	return nil
}

func LoadNodeConfig(siteID, mapID uint) (model.NodeSetting, bool, error) {
	if err := nodeExists(siteID, mapID); err != nil {
		return model.NodeSetting{}, false, err
	}
	var row model.CrawlNodeConfig
	err := global.GVA_DB.Where("site_id = ? AND map_id = ?", siteID, mapID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cfg, _, loadErr := Load()
		return model.NodeSetting{Config: cfg}, false, loadErr
	}
	if err != nil {
		return model.NodeSetting{}, false, err
	}
	return model.NodeSetting{
		Config: normalize(model.Config{
			Level:       row.Level,
			IntervalMin: row.IntervalMin,
			DelayMs:     row.DelayMs,
			Parallelism: row.Parallelism,
			TimeoutSec:  row.TimeoutSec,
			UserAgent:   row.UserAgent,
			Enabled:     row.Enabled,
		}),
		Whitelist: row.Whitelist,
		Blacklist: row.Blacklist,
	}, true, nil
}

func SaveNodeConfig(siteID, mapID uint, cfg model.NodeSetting) error {
	if err := nodeExists(siteID, mapID); err != nil {
		return err
	}
	cfg.Config = normalize(cfg.Config)
	cfg.Whitelist = strings.TrimSpace(cfg.Whitelist)
	cfg.Blacklist = strings.TrimSpace(cfg.Blacklist)
	var row model.CrawlNodeConfig
	err := global.GVA_DB.Where("site_id = ? AND map_id = ?", siteID, mapID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = model.CrawlNodeConfig{SiteID: siteID, MapID: mapID}
		err = nil
	}
	if err != nil {
		return err
	}
	row.Level = cfg.Level
	row.IntervalMin = cfg.IntervalMin
	row.DelayMs = cfg.DelayMs
	row.Parallelism = cfg.Parallelism
	row.TimeoutSec = cfg.TimeoutSec
	row.UserAgent = cfg.UserAgent
	row.Enabled = cfg.Enabled
	row.Whitelist = cfg.Whitelist
	row.Blacklist = cfg.Blacklist
	if row.ID == 0 {
		return global.GVA_DB.Create(&row).Error
	}
	return global.GVA_DB.Save(&row).Error
}

func DeleteNodeConfig(siteID, mapID uint) error {
	if err := nodeExists(siteID, mapID); err != nil {
		return err
	}
	return global.GVA_DB.Where("site_id = ? AND map_id = ?", siteID, mapID).Delete(&model.CrawlNodeConfig{}).Error
}
