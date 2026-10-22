package service

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func dispatchDue(ctx context.Context) {
	db, err := Client()
	if err != nil {
		return
	}
	c, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	now := time.Now().Unix()
	ids, err := db.ZRangeByScore(c, keyDue, &redis.ZRangeBy{Min: "-inf", Max: strconv.FormatInt(now, 10)}).Result()
	if err != nil {
		return
	}
	for _, taskID := range ids {
		if ctx.Err() != nil {
			return
		}
		fields, err := db.HGetAll(c, taskKey(taskID)).Result()
		if err != nil {
			continue
		}
		siteID, _ := strconv.ParseUint(fields["siteId"], 10, 64)
		mapID, _ := strconv.ParseUint(fields["mapId"], 10, 64)
		if err = db.ZRem(c, keyDue, taskID).Err(); err != nil {
			continue
		}
		if siteID == 0 {
			continue
		}
		if err = db.RPush(c, keyWait, taskID).Err(); err != nil {
			zap.L().Warn("放入等待下载失败", zap.String("task", taskID), zap.Error(err))
			continue
		}
		_ = db.HSet(c, nodeKey(uint(siteID), uint(mapID)), "waiting", taskID).Err()
		score := now + int64(nodeIntervalMin(uint(siteID), uint(mapID)))*60
		if _, err = StartSchedule(uint(siteID), uint(mapID), score); err != nil {
			zap.L().Warn("排下一次调度失败", zap.String("task", taskID), zap.Error(err))
		}
	}
}

func nodeIntervalMin(siteID, mapID uint) int {
	cfg, ok, err := LoadNodeConfig(siteID, mapID)
	if err == nil && ok && cfg.IntervalMin > 0 {
		return cfg.IntervalMin
	}
	general, _, err := Load()
	if err == nil && general.IntervalMin > 0 {
		return general.IntervalMin
	}
	return 60
}
