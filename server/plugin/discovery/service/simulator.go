package service

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Simulator struct {
	ID        uint   `json:"id"`
	AppName   string `json:"appName"`
	Env       string `json:"env"`
	Region    string `json:"region"`
	Hostname  string `json:"hostname"`
	IP        string `json:"ip"`
	Port      int    `json:"port"`
	Addrs     string `json:"addrs"`
	StartedAt int64  `json:"startedAt"`
	cancel    context.CancelFunc
}

var (
	simMu    sync.Mutex
	simSeq   uint
	nextHost uint32 = 1
	sims     = map[uint]*Simulator{}
)

func ListSimulators(appName string) []Simulator {
	simMu.Lock()
	defer simMu.Unlock()
	list := make([]Simulator, 0, len(sims))
	for _, item := range sims {
		if appName != "" && item.AppName != appName {
			continue
		}
		list = append(list, *item)
	}
	return list
}

func StartSimulators(appName, env, region string, count int) ([]Simulator, error) {
	if count < 1 {
		return nil, fmt.Errorf("数量至少是 1")
	}
	started := make([]Simulator, 0, count)
	for i := 0; i < count; i++ {
		item, err := startOne(appName, env, region)
		if err != nil {
			return started, err
		}
		started = append(started, item)
	}
	return started, nil
}

func startOne(appName, env, region string) (Simulator, error) {
	simMu.Lock()
	simSeq++
	id := simSeq
	ip, port := allocLocked()
	hostname := fmt.Sprintf("sim-%d", id)
	item := &Simulator{
		ID: id, AppName: appName, Env: env, Region: region, Hostname: hostname,
		IP: ip, Port: port, Addrs: fmt.Sprintf("%s:%d", ip, port),
		StartedAt: time.Now().Unix(),
	}
	simMu.Unlock()
	err := RegisterInstance(InstanceInput{
		AppName: appName, Hostname: hostname, Addrs: item.Addrs, Env: env, Region: region, Status: 1,
	})
	if err != nil {
		return Simulator{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	item.cancel = cancel
	simMu.Lock()
	sims[id] = item
	simMu.Unlock()
	go renewLoop(ctx, appName, hostname)
	return *item, nil
}

func allocLocked() (string, int) {
	n := nextHost
	nextHost++
	ip := fmt.Sprintf("10.88.%d.%d", (n>>8)&0xff, n&0xff)
	return ip, 18000 + int(n)
}

func renewLoop(ctx context.Context, appName, hostname string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = RenewInstance(appName, hostname)
		}
	}
}

func StopSimulator(id uint) error {
	simMu.Lock()
	item := sims[id]
	if item != nil {
		delete(sims, id)
	}
	simMu.Unlock()
	if item == nil {
		return fmt.Errorf("模拟器不存在")
	}
	item.cancel()
	return CancelInstance(item.AppName, item.Hostname)
}
