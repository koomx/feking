package service

import (
	"context"
	"strconv"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	discoverysvc "github.com/koomx/feking/server/plugin/discovery/service"
	"github.com/redis/go-redis/v9"
)

const (
	keyDue  = "crawl:sched:due"
	keyWait = "crawl:q:wait"
	keyRun  = "crawl:q:run"
	keyDone = "crawl:q:done"
)

func nodeKey(siteID, mapID uint) string {
	return "crawl:node:" + strconv.FormatUint(uint64(siteID), 10) + ":" + strconv.FormatUint(uint64(mapID), 10)
}

func taskKey(id string) string { return "crawl:task:" + id }

type Live struct {
	ID     string `json:"id"`
	Addrs  string `json:"addrs"`
	Env    string `json:"env"`
	Region string `json:"region"`
	Online bool   `json:"online"`
	Leader bool   `json:"leader,omitempty"`
}

type RuntimeComponents struct {
	Scheduler  []Live `json:"scheduler"`
	Monitor    []Live `json:"monitor"`
	Downloader []Live `json:"downloader"`
}

func Components() (RuntimeComponents, error) {
	cfg := global.GVA_CONFIG.Crawler
	leader := LeaderID()
	out := RuntimeComponents{
		Scheduler:  discoveryLive(cfg.SchedulerApp),
		Monitor:    discoveryLive(cfg.MonitorApp),
		Downloader: discoveryLive(cfg.DownloaderApp),
	}
	for i := range out.Scheduler {
		out.Scheduler[i].Leader = out.Scheduler[i].ID == leader && leader != ""
	}
	return out, nil
}

func discoveryLive(app string) []Live {
	list, err := discoverysvc.Nodes(app, "", "", "")
	if err != nil || len(list) == 0 {
		return []Live{}
	}
	out := make([]Live, 0, len(list))
	for _, item := range list {
		out = append(out, Live{
			ID: item.Hostname, Addrs: item.Addrs, Env: item.Env, Region: item.Region, Online: item.Online,
		})
	}
	return out
}

type NodeBrief struct {
	SiteID   uint   `json:"siteId"`
	MapID    uint   `json:"mapId"`
	SiteName string `json:"siteName"`
	NodeName string `json:"nodeName"`
	At       int64  `json:"at"`
}

func RuntimeNodes(siteID uint) ([]NodeBrief, error) {
	if _, err := Client(); err != nil {
		return nil, err
	}
	type row struct {
		SiteID uint
		MapID  uint
		At     int64
	}
	q := global.GVA_DB.Model(&model.CrawlSchedule{}).
		Select("site_id, map_id, max(at) as at").
		Group("site_id, map_id").
		Order("at desc").
		Limit(10)
	if siteID > 0 {
		q = q.Where("site_id = ?", siteID)
	}
	var rows []row
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	list := make([]NodeBrief, 0, len(rows))
	for _, item := range rows {
		brief := NodeBrief{SiteID: item.SiteID, MapID: item.MapID, At: item.At, NodeName: "站点根"}
		var site model.CrawlSite
		if global.GVA_DB.First(&site, item.SiteID).Error == nil {
			brief.SiteName = site.Name
		}
		if item.MapID > 0 {
			var node model.CrawlMap
			if global.GVA_DB.First(&node, item.MapID).Error == nil {
				brief.NodeName = node.Name
			}
		}
		list = append(list, brief)
	}
	return list, nil
}

type TaskView struct {
	ID     string            `json:"id"`
	Phase  string            `json:"phase"`
	Fields map[string]string `json:"fields"`
}

type NodeRuntime struct {
	Node   NodeBrief         `json:"node"`
	Status map[string]string `json:"status"`
	Tasks  []TaskView        `json:"tasks"`
}

func RuntimeNode(siteID, mapID uint) (NodeRuntime, error) {
	db, err := Client()
	if err != nil {
		return NodeRuntime{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out := NodeRuntime{Status: map[string]string{}, Tasks: []TaskView{}}
	out.Node = NodeBrief{SiteID: siteID, MapID: mapID, NodeName: "站点根"}
	var site model.CrawlSite
	if global.GVA_DB.First(&site, siteID).Error == nil {
		out.Node.SiteName = site.Name
	}
	if mapID > 0 {
		var node model.CrawlMap
		if global.GVA_DB.First(&node, mapID).Error == nil {
			out.Node.NodeName = node.Name
		}
	}
	status, err := db.HGetAll(ctx, nodeKey(siteID, mapID)).Result()
	if err != nil {
		return out, errRedis
	}
	if status == nil {
		status = map[string]string{}
	}
	out.Status = status
	seen := map[string]bool{}
	for _, id := range []string{status["running"], status["waiting"]} {
		if id != "" && !seen[id] {
			seen[id] = true
			out.Tasks = append(out.Tasks, loadTask(ctx, db, id))
		}
	}
	var hist []model.CrawlSchedule
	_ = global.GVA_DB.Where("site_id = ? AND map_id = ?", siteID, mapID).Order("at desc").Limit(10).Find(&hist).Error
	for _, item := range hist {
		if item.TaskID == "" || seen[item.TaskID] {
			continue
		}
		seen[item.TaskID] = true
		out.Tasks = append(out.Tasks, loadTask(ctx, db, item.TaskID))
	}
	return out, nil
}

func loadTask(ctx context.Context, db redis.UniversalClient, id string) TaskView {
	fields, _ := db.HGetAll(ctx, taskKey(id)).Result()
	if fields == nil {
		fields = map[string]string{}
	}
	return TaskView{ID: id, Phase: taskPhase(ctx, db, id), Fields: fields}
}

func taskPhase(ctx context.Context, db redis.UniversalClient, id string) string {
	if n, err := db.LPos(ctx, keyRun, id, redis.LPosArgs{}).Result(); err == nil && n >= 0 {
		return "正在下载"
	}
	if n, err := db.LPos(ctx, keyWait, id, redis.LPosArgs{}).Result(); err == nil && n >= 0 {
		return "等待下载"
	}
	if n, err := db.LPos(ctx, keyDone, id, redis.LPosArgs{}).Result(); err == nil && n >= 0 {
		return "下载完成"
	}
	if _, err := db.ZScore(ctx, keyDue, id).Result(); err == nil {
		return "启动调度"
	}
	return ""
}
