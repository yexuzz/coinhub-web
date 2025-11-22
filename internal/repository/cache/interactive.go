package cache

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"strconv"
	"time"
)

const (
	filedLikeCount    = "like_count"
	filedReadCount    = "read_count"
	filedCollectCount = "collect_count"
)

//go:embed lua/interactive_incr_cnt.lua
var luaIncrCount string

type InteractiveCache interface {
	//IncrReadCountIfPresent 增加阅读计数 如果存在
	IncrReadCountIfPresent(ctx context.Context, biz string, bizID int64) error
	//IncrLikeCountIfPresent 增加点赞计数 如果存在
	IncrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error
	//DecrLikeCountIfPresent 减少阅读计数 如果存在
	DecrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error
	//IncrCollectCountIfPresent 增加收藏计数 如果存在
	IncrCollectCountIfPresent(ctx context.Context, biz string, bizID int64) error
	//DecrCollectCountIfPresent 减少收藏计数
	DecrCollectCountIfPresent(ctx context.Context, biz string, bizID int64) error

	//SetInteractive 设置交互信息缓存
	SetInteractive(ctx context.Context, interactive domain.Interactive) error
	//GetInteractive 获取交互信息缓存
	GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)
}

type RedisInteractiveCache struct {
	cmd        redis.Cmdable
	expiration time.Duration
}

func NewRedisInteractiveCache(cmd redis.Cmdable) InteractiveCache {
	return &RedisInteractiveCache{
		cmd:        cmd,
		expiration: time.Minute * 10,
	}
}

func (cache *RedisInteractiveCache) IncrReadCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedReadCount, 1).Err()
}

func (cache *RedisInteractiveCache) IncrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedLikeCount, 1).Err()
}

func (cache *RedisInteractiveCache) DecrLikeCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedLikeCount, -1).Err()
}

func (cache *RedisInteractiveCache) IncrCollectCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedCollectCount, 1).Err()
}

func (cache *RedisInteractiveCache) DecrCollectCountIfPresent(ctx context.Context, biz string, bizID int64) error {
	return cache.cmd.Eval(ctx, luaIncrCount,
		[]string{cache.key(biz, bizID)},
		filedCollectCount, -1).Err()
}

func (cache *RedisInteractiveCache) SetInteractive(ctx context.Context, interactive domain.Interactive) error {
	bytes, err := json.Marshal(interactive)
	if err != nil {
		return err
	}
	return cache.cmd.Set(ctx, cache.key(interactive.Biz, interactive.BizID), bytes, cache.expiration).Err()
}

func (cache *RedisInteractiveCache) GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	data, err := cache.cmd.HGetAll(ctx, cache.key(biz, bizID)).Result()
	if err != nil {
		return domain.Interactive{}, err
	}
	if len(data) == 0 {
		return domain.Interactive{}, errors.New("key not found")
	}
	likeCnt, _ := strconv.ParseInt(data[filedLikeCount], 10, 64)
	readCnt, _ := strconv.ParseInt(data[filedReadCount], 10, 64)
	collectCnt, _ := strconv.ParseInt(data[filedCollectCount], 10, 64)
	return domain.Interactive{
		Biz:          biz,
		BizID:        bizID,
		LikeCount:    likeCnt,
		ReadCount:    readCnt,
		CollectCount: collectCnt,
	}, nil
}

func (cache *RedisInteractiveCache) key(biz string, bizID int64) string {
	return fmt.Sprintf("interactive:%s:%d", biz, bizID)
}
