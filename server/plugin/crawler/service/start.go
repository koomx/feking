package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"github.com/redis/go-redis/v9"
)

const statusWaitSchedule = "等待调度"

// StartSchedule 放进 ZSET，节点 hash 写成等待调度，并记一行历史。score 为 0 时用当前时间。
func StartSchedule(siteID, mapID uint, score int64) (string, error) {
	if err := nodeExists(siteID, mapID); err != nil {
		return "", err
	}
	db, err := Client()
	if err != nil {
		return "", err
	}
	now := time.Now().Unix()
	if score == 0 {
		score = now
	}
	taskID := fmt.Sprintf("%d-%d-%d", siteID, mapID, time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.ZAdd(ctx, keyDue, redis.Z{Score: float64(score), Member: taskID}).Err(); err != nil {
		return "", errRedis
	}
	_, err = db.HSet(ctx, nodeKey(siteID, mapID),
		"status", statusWaitSchedule,
		"taskId", taskID,
		"at", strconv.FormatInt(now, 10),
	).Result()
	if err != nil {
		return "", errRedis
	}
	_, err = db.HSet(ctx, taskKey(taskID),
		"status", statusWaitSchedule,
		"siteId", strconv.FormatUint(uint64(siteID), 10),
		"mapId", strconv.FormatUint(uint64(mapID), 10),
		"at", strconv.FormatInt(now, 10),
	).Result()
	if err != nil {
		return "", errRedis
	}
	row := model.CrawlSchedule{SiteID: siteID, MapID: mapID, TaskID: taskID, At: now}
	if err = global.GVA_DB.Create(&row).Error; err != nil {
		return "", err
	}
	return taskID, nil
}
