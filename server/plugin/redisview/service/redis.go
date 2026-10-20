package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/koomx/feking/server/global"
	"github.com/redis/go-redis/v9"
)

var errKeyRequired = errors.New("请填写键名")
var errCommandRequired = errors.New("请填写命令")

var (
	clientMu sync.Mutex
	client   redis.UniversalClient
)

func Client() (redis.UniversalClient, error) {
	clientMu.Lock()
	defer clientMu.Unlock()
	if client != nil {
		return client, nil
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
		return nil, err
	}
	client = next
	return client, nil
}

func Info() map[string]any {
	cfg := global.GVA_CONFIG.Redis
	return map[string]any{
		"name":       cfg.Name,
		"addr":       cfg.Addr,
		"db":         cfg.DB,
		"useCluster": cfg.UseCluster,
	}
}

const valueLimit = 200

type Keys struct {
	Cursor uint64  `json:"cursor"`
	Keys   []Value `json:"keys"`
}

type Value struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	TTL   int64  `json:"ttl"`
	Value any    `json:"value"`
}

func Scan(match string, cursor uint64, count int64) (Keys, error) {
	match = strings.TrimSpace(match)
	if match == "" {
		return Keys{}, errKeyRequired
	}
	if count < 1 || count > 200 {
		count = 50
	}
	db, err := Client()
	if err != nil {
		return Keys{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	names, next, err := db.Scan(ctx, cursor, match, count).Result()
	if err != nil {
		return Keys{}, err
	}
	rows := make([]Value, 0, len(names))
	for _, name := range names {
		row, err := readKey(db, ctx, name)
		if err != nil {
			return Keys{}, err
		}
		rows = append(rows, row)
	}
	return Keys{Cursor: next, Keys: rows}, nil
}

func Read(key string) (Value, error) {
	db, err := Client()
	if err != nil {
		return Value{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return readKey(db, ctx, key)
}

func readKey(db redis.UniversalClient, ctx context.Context, key string) (Value, error) {
	kind, err := db.Type(ctx, key).Result()
	if err != nil {
		return Value{}, err
	}
	ttl, err := db.TTL(ctx, key).Result()
	if err != nil {
		return Value{}, err
	}
	out := Value{Key: key, Type: kind, TTL: int64(ttl.Seconds())}
	switch kind {
	case "string":
		text, err := db.Get(ctx, key).Result()
		if err != nil {
			return Value{}, err
		}
		if len(text) > 65536 {
			text = text[:65536]
		}
		out.Value = text
	case "hash":
		vals, err := db.HGetAll(ctx, key).Result()
		if err != nil {
			return Value{}, err
		}
		out.Value = cutMap(vals)
	case "list":
		vals, err := db.LRange(ctx, key, 0, valueLimit-1).Result()
		if err != nil {
			return Value{}, err
		}
		out.Value = vals
	case "set":
		vals, _, err := db.SScan(ctx, key, 0, "*", valueLimit).Result()
		if err != nil {
			return Value{}, err
		}
		out.Value = vals
	case "zset":
		vals, err := db.ZRangeWithScores(ctx, key, 0, valueLimit-1).Result()
		if err != nil {
			return Value{}, err
		}
		rows := make([]map[string]string, 0, len(vals))
		for _, item := range vals {
			member, _ := item.Member.(string)
			rows = append(rows, map[string]string{
				"member": member,
				"score":  strconv.FormatFloat(item.Score, 'f', -1, 64),
			})
		}
		out.Value = rows
	default:
		out.Value = ""
	}
	return out, nil
}

func Exec(line string) (string, error) {
	args, err := splitCommand(line)
	if err != nil {
		return "", err
	}
	if len(args) == 0 {
		return "", errCommandRequired
	}
	db, err := Client()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	parts := make([]any, len(args))
	for i, arg := range args {
		parts[i] = arg
	}
	result, err := db.Do(ctx, parts...).Result()
	if err == redis.Nil {
		return "(nil)", nil
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprint(result), nil
}

func splitCommand(line string) ([]string, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, errCommandRequired
	}
	var args []string
	var buf strings.Builder
	quote := rune(0)
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
			buf.WriteRune(r)
		case r == '"' || r == '\'':
			quote = r
		case unicode.IsSpace(r):
			if buf.Len() > 0 {
				args = append(args, buf.String())
				buf.Reset()
			}
		default:
			buf.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, errors.New("引号没有闭合")
	}
	if buf.Len() > 0 {
		args = append(args, buf.String())
	}
	return args, nil
}

func cutMap(vals map[string]string) map[string]string {
	if len(vals) <= valueLimit {
		return vals
	}
	cut := make(map[string]string, valueLimit)
	i := 0
	for k, v := range vals {
		if i >= valueLimit {
			break
		}
		cut[k] = v
		i++
	}
	return cut
}
