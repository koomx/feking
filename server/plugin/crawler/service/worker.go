package service

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/koomx/feking/server/config"
	"github.com/koomx/feking/server/global"
	discoverysvc "github.com/koomx/feking/server/plugin/discovery/service"
	"go.uber.org/zap"
)

const leaderKey = "crawl:sched:leader"

type role struct {
	name string
	app  func(config.Crawler) string
	on   func(config.Crawler) bool
	loop func(context.Context, string)
}

var roles = []role{
	{name: "scheduler", app: func(c config.Crawler) string { return c.SchedulerApp }, on: func(c config.Crawler) bool { return c.StartScheduler }, loop: schedulerLoop},
	{name: "monitor", app: func(c config.Crawler) string { return c.MonitorApp }, on: func(c config.Crawler) bool { return c.StartMonitor }, loop: monitorOnce},
	{name: "downloader", app: func(c config.Crawler) string { return c.DownloaderApp }, on: func(c config.Crawler) bool { return c.StartDownloader }, loop: downloaderLoop},
}

var (
	roleMu sync.Mutex
	stops  = map[string]context.CancelFunc{}
)

func InstanceID() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "localhost"
	}
	port := global.GVA_CONFIG.System.Addr
	if port == 0 {
		port = 8888
	}
	return host + ":" + strconv.Itoa(port)
}

func fileCrawler() config.Crawler {
	return global.GVA_CONFIG.Crawler
}

func EnsureApps() {
	cfg := fileCrawler()
	names := []string{cfg.SchedulerApp, cfg.MonitorApp, cfg.DownloaderApp}
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if err := discoverysvc.RegisterApp(name); err != nil && err.Error() != "应用已存在" {
			zap.L().Warn("注册服务发现应用失败", zap.String("app", name), zap.Error(err))
		}
	}
}

func ApplyRuntime() {
	cfg := fileCrawler()
	for _, item := range roles {
		if item.on(cfg) {
			startRole(item, cfg)
		} else {
			stopRole(item.name, item.app(cfg))
		}
	}
}

func startRole(item role, cfg config.Crawler) {
	roleMu.Lock()
	if _, running := stops[item.name]; running {
		roleMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	stops[item.name] = cancel
	roleMu.Unlock()
	id := InstanceID()
	if err := discoverysvc.RegisterInstance(discoverysvc.InstanceInput{
		AppName: item.app(cfg), Hostname: id, Addrs: id, Env: cfg.Env, Region: cfg.Region, Status: 1,
	}); err != nil {
		zap.L().Warn("注册实例失败", zap.String("role", item.name), zap.Error(err))
		roleMu.Lock()
		delete(stops, item.name)
		roleMu.Unlock()
		cancel()
		return
	}
	go renewLoop(ctx, item.app(cfg), id)
	if item.loop != nil {
		go item.loop(ctx, id)
	}
}

func stopRole(name, app string) {
	roleMu.Lock()
	cancel := stops[name]
	delete(stops, name)
	roleMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if app != "" {
		_ = discoverysvc.CancelInstance(app, InstanceID())
	}
}

func renewLoop(ctx context.Context, app, id string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = discoverysvc.RenewInstance(app, id)
		}
	}
}

func schedulerLoop(ctx context.Context, id string) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			holdLeader(ctx, id)
			if LeaderID() == id {
				dispatchDue(ctx)
			}
		}
	}
}

func holdLeader(ctx context.Context, id string) {
	db, err := Client()
	if err != nil {
		return
	}
	c, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cur, err := db.Get(c, leaderKey).Result()
	if err == nil && cur == id {
		_ = db.PExpire(c, leaderKey, 15*time.Second).Err()
		return
	}
	_ = db.SetNX(c, leaderKey, id, 15*time.Second).Err()
}

func LeaderID() string {
	db, err := Client()
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	id, _ := db.Get(ctx, leaderKey).Result()
	return id
}
