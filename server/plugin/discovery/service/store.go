package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/discovery/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	appKey       = "discovery:apps"
	instPrefix   = "discovery:inst:"
	onlineWindow = int64(90)
)

var errDown = errors.New("服务发现不可用")

var (
	mu     sync.Mutex
	client redis.UniversalClient
)

func Ready() error {
	_, err := open()
	return err
}

func open() (redis.UniversalClient, error) {
	mu.Lock()
	defer mu.Unlock()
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
		next = redis.NewClusterClient(&redis.ClusterOptions{Addrs: cfg.ClusterAddrs, Password: cfg.Password})
	} else {
		next = redis.NewClient(&redis.Options{Addr: cfg.Addr, Password: cfg.Password, DB: cfg.DB})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := next.Ping(ctx).Err(); err != nil {
		_ = next.Close()
		return nil, errDown
	}
	client = next
	return client, nil
}

func ListApps() ([]model.App, error) {
	if _, err := open(); err != nil {
		return nil, err
	}
	var list []model.App
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	if list == nil {
		list = []model.App{}
	}
	return list, err
}

func RegisterApp(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("应用名不能为空")
	}
	db, err := open()
	if err != nil {
		return err
	}
	row := model.App{Name: name, Enabled: true}
	if err = global.GVA_DB.Create(&row).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return errors.New("应用已存在")
		}
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HSet(ctx, appKey, name, "1").Err(); err != nil {
		_ = global.GVA_DB.Unscoped().Delete(&model.App{}, row.ID).Error
		return errDown
	}
	return nil
}

func SetAppEnabled(name string, enabled bool) error {
	name = strings.TrimSpace(name)
	db, err := open()
	if err != nil {
		return err
	}
	var row model.App
	if err = global.GVA_DB.Where("name = ?", name).First(&row).Error; err != nil {
		return errors.New("应用不存在")
	}
	row.Enabled = enabled
	if err = global.GVA_DB.Save(&row).Error; err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if enabled {
		if err = db.HSet(ctx, appKey, name, "1").Err(); err != nil {
			return errDown
		}
		return nil
	}
	if err = db.HDel(ctx, appKey, name).Err(); err != nil {
		return errDown
	}
	if err = db.Del(ctx, instPrefix+name).Err(); err != nil {
		return errDown
	}
	return nil
}

func DeleteApp(name string) error {
	name = strings.TrimSpace(name)
	db, err := open()
	if err != nil {
		return err
	}
	var row model.App
	if err = global.GVA_DB.Where("name = ?", name).First(&row).Error; err != nil {
		return errors.New("应用不存在")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HDel(ctx, appKey, name).Err(); err != nil {
		return errDown
	}
	if err = db.Del(ctx, instPrefix+name).Err(); err != nil {
		return errDown
	}
	if err = global.GVA_DB.Unscoped().Where("app_name = ?", name).Delete(&model.Instance{}).Error; err != nil {
		return err
	}
	return global.GVA_DB.Unscoped().Delete(&model.App{}, row.ID).Error
}

type InstanceInput struct {
	AppName  string `json:"appName"`
	Hostname string `json:"hostname"`
	Addrs    string `json:"addrs"`
	Env      string `json:"env"`
	Region   string `json:"region"`
	Zone     string `json:"zone"`
	Version  string `json:"version"`
	Status   uint32 `json:"status"`
}

func RegisterInstance(in InstanceInput) error {
	in.AppName = strings.TrimSpace(in.AppName)
	in.Hostname = strings.TrimSpace(in.Hostname)
	if in.AppName == "" || in.Hostname == "" {
		return errors.New("应用名和 hostname 不能为空")
	}
	db, err := open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ok, err := db.HExists(ctx, appKey, in.AppName).Result()
	if err != nil {
		return errDown
	}
	if !ok {
		return errors.New("不能注册实例")
	}
	in.Env = strings.TrimSpace(in.Env)
	in.Region = strings.TrimSpace(in.Region)
	if err = knownEnv(in.Env); err != nil {
		return err
	}
	if err = knownRegion(in.Region); err != nil {
		return err
	}
	now := time.Now().Unix()
	var row model.Instance
	err = global.GVA_DB.Unscoped().Where("app_name = ? AND hostname = ?", in.AppName, in.Hostname).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = model.Instance{AppName: in.AppName, Hostname: in.Hostname, RegAt: now}
		err = nil
	}
	if err == nil && row.DeletedAt.Valid {
		row.DeletedAt = gorm.DeletedAt{}
		row.RegAt = now
	}
	if err != nil {
		return err
	}
	row.Addrs = strings.TrimSpace(in.Addrs)
	row.Env = in.Env
	row.Region = in.Region
	row.Zone = strings.TrimSpace(in.Zone)
	row.Version = strings.TrimSpace(in.Version)
	row.Status = in.Status
	row.RenewAt = now
	if row.ID == 0 {
		err = global.GVA_DB.Create(&row).Error
	} else {
		err = global.GVA_DB.Unscoped().Save(&row).Error
	}
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(row)
	if err = db.HSet(ctx, instPrefix+in.AppName, in.Hostname, raw).Err(); err != nil {
		return errDown
	}
	return nil
}

func RenewInstance(appName, hostname string) error {
	appName = strings.TrimSpace(appName)
	hostname = strings.TrimSpace(hostname)
	db, err := open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ok, err := db.HExists(ctx, appKey, appName).Result()
	if err != nil {
		return errDown
	}
	if !ok {
		return errors.New("不能注册实例")
	}
	var row model.Instance
	if err = global.GVA_DB.Where("app_name = ? AND hostname = ?", appName, hostname).First(&row).Error; err != nil {
		return errors.New("实例不存在")
	}
	row.RenewAt = time.Now().Unix()
	if err = global.GVA_DB.Save(&row).Error; err != nil {
		return err
	}
	raw, _ := json.Marshal(row)
	if err = db.HSet(ctx, instPrefix+appName, hostname, raw).Err(); err != nil {
		return errDown
	}
	return nil
}

func CancelInstance(appName, hostname string) error {
	appName = strings.TrimSpace(appName)
	hostname = strings.TrimSpace(hostname)
	db, err := open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HDel(ctx, instPrefix+appName, hostname).Err(); err != nil {
		return errDown
	}
	return global.GVA_DB.Unscoped().Where("app_name = ? AND hostname = ?", appName, hostname).Delete(&model.Instance{}).Error
}

func QueryApps(name, env, region, online string) ([]model.App, error) {
	if _, err := open(); err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	env = strings.TrimSpace(env)
	region = strings.TrimSpace(region)
	online = strings.TrimSpace(online)
	var rows []model.App
	q := global.GVA_DB.Order("id asc")
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	list := make([]model.App, 0, 10)
	for _, row := range rows {
		if env != "" || region != "" || online != "" {
			nodes, err := Nodes(row.Name, env, region, online)
			if err != nil {
				return nil, err
			}
			if len(nodes) == 0 {
				continue
			}
		}
		list = append(list, row)
		if len(list) == 10 {
			break
		}
	}
	return list, nil
}

func Nodes(appName, env, region, online string) ([]model.Instance, error) {
	appName = strings.TrimSpace(appName)
	env = strings.TrimSpace(env)
	region = strings.TrimSpace(region)
	online = strings.TrimSpace(online)
	db, err := open()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	vals, err := db.HGetAll(ctx, instPrefix+appName).Result()
	if err != nil {
		return nil, errDown
	}
	list := make([]model.Instance, 0, len(vals))
	for _, raw := range vals {
		var row model.Instance
		if json.Unmarshal([]byte(raw), &row) != nil {
			continue
		}
		row.Online = time.Now().Unix()-row.RenewAt <= onlineWindow
		if env != "" && row.Env != env {
			continue
		}
		if region != "" && row.Region != region {
			continue
		}
		if online == "1" && !row.Online {
			continue
		}
		if online == "0" && row.Online {
			continue
		}
		list = append(list, row)
	}
	return list, nil
}
