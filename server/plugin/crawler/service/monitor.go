package service

import (
	"context"
	"fmt"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func monitorOnce(ctx context.Context, _ string) {
	nodes, err := monitorNodes()
	if err != nil {
		zap.L().Warn("监控器读取节点失败", zap.Error(err))
		return
	}
	db, err := Client()
	if err != nil {
		zap.L().Warn("监控器读取节点失败", zap.Error(err))
		return
	}
	for _, item := range nodes {
		if ctx.Err() != nil {
			return
		}
		c, cancel := context.WithTimeout(ctx, 2*time.Second)
		need := waitTaskNeedsStart(c, db, item[0], item[1])
		cancel()
		if !need {
			continue
		}
		if _, err = StartSchedule(item[0], item[1], 0); err != nil {
			zap.L().Warn("监控器启动调度失败", zap.Uint("site", item[0]), zap.Uint("map", item[1]), zap.Error(err))
		}
	}
}

func waitTaskNeedsStart(ctx context.Context, db redis.UniversalClient, siteID, mapID uint) bool {
	taskID, err := db.HGet(ctx, nodeKey(siteID, mapID), "taskId").Result()
	if err != nil || taskID == "" {
		return true
	}
	n, err := db.Exists(ctx, taskKey(taskID)).Result()
	if err != nil || n == 0 {
		return true
	}
	_, err = db.ZScore(ctx, keyDue, taskID).Result()
	return err != nil
}

func monitorNodes() ([][2]uint, error) {
	cfg, ok, err := Load()
	if err != nil {
		return nil, err
	}
	general := ok && cfg.Enabled
	var sites []model.CrawlSite
	var maps []model.CrawlMap
	var configs []model.CrawlNodeConfig
	if err = global.GVA_DB.Find(&sites).Error; err != nil {
		return nil, err
	}
	if err = global.GVA_DB.Find(&maps).Error; err != nil {
		return nil, err
	}
	if err = global.GVA_DB.Find(&configs).Error; err != nil {
		return nil, err
	}
	own := map[string]bool{}
	has := map[string]bool{}
	for _, row := range configs {
		key := fmt.Sprintf("%d:%d", row.SiteID, row.MapID)
		has[key] = true
		own[key] = row.Enabled
	}
	bySite := map[uint][]uint{}
	for _, row := range maps {
		bySite[row.SiteID] = append(bySite[row.SiteID], row.ID)
	}
	var list [][2]uint
	add := func(siteID, mapID uint) {
		key := fmt.Sprintf("%d:%d", siteID, mapID)
		if has[key] {
			if own[key] {
				list = append(list, [2]uint{siteID, mapID})
			}
			return
		}
		if general {
			list = append(list, [2]uint{siteID, mapID})
		}
	}
	for _, site := range sites {
		add(site.ID, 0)
		for _, mapID := range bySite[site.ID] {
			add(site.ID, mapID)
		}
	}
	return list, nil
}
