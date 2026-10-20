package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var errRedis = errors.New("请先配置redis")

var (
	clientMu sync.Mutex
	client   redis.UniversalClient
)

func Client() (redis.UniversalClient, error) {
	clientMu.Lock()
	defer clientMu.Unlock()
	if client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := client.Ping(ctx).Err()
		cancel()
		if err == nil {
			return client, nil
		}
		_ = client.Close()
		client = nil
	}
	cfg := global.GVA_CONFIG.Redis
	var next redis.UniversalClient
	if cfg.UseCluster {
		next = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    cfg.ClusterAddrs,
			Password: cfg.Password,
		})
	} else {
		next = redis.NewClient(&redis.Options{
			Addr:     cfg.Addr,
			Password: cfg.Password,
			DB:       cfg.DB,
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := next.Ping(ctx).Err(); err != nil {
		_ = next.Close()
		return nil, errRedis
	}
	client = next
	return client, nil
}

func RedisMeta() (map[string]any, error) {
	if _, err := Client(); err != nil {
		return nil, err
	}
	cfg := global.GVA_CONFIG.Redis
	return map[string]any{
		"addr":       cfg.Addr,
		"db":         cfg.DB,
		"useCluster": cfg.UseCluster,
	}, nil
}

func Load() (model.Config, bool, error) {
	var row model.CrawlConfig
	err := global.GVA_DB.Order("id asc").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.DefaultConfig(), false, nil
	}
	if err != nil {
		return model.Config{}, false, err
	}
	return normalize(model.Config{
		Level:       row.Level,
		IntervalMin: row.IntervalMin,
		DelayMs:     row.DelayMs,
		Parallelism: row.Parallelism,
		TimeoutSec:  row.TimeoutSec,
		UserAgent:   row.UserAgent,
		Enabled:     row.Enabled,
	}), true, nil
}

func Save(cfg model.Config) error {
	cfg = normalize(cfg)
	var row model.CrawlConfig
	err := global.GVA_DB.Order("id asc").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = model.CrawlConfig{}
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
	if row.ID == 0 {
		return global.GVA_DB.Create(&row).Error
	}
	return global.GVA_DB.Save(&row).Error
}

func normalize(cfg model.Config) model.Config {
	if cfg.Level < 1 {
		cfg.Level = 1
	}
	if cfg.IntervalMin < 1 {
		cfg.IntervalMin = 1
	}
	if cfg.DelayMs < 0 {
		cfg.DelayMs = 0
	}
	if cfg.Parallelism < 1 {
		cfg.Parallelism = 1
	}
	if cfg.TimeoutSec < 1 {
		cfg.TimeoutSec = 1
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = model.DefaultConfig().UserAgent
	}
	return cfg
}

