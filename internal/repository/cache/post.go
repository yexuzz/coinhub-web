package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"time"
)

type PostCache interface {
	SetAuthorFirstPagePostList(ctx context.Context, userID string, posts []domain.Post) error
	GetAuthorFirstPagePostList(ctx context.Context, userID string) ([]domain.Post, error)
	DelAuthorFirstPagePostList(ctx context.Context, userID string) error

	SetPost(ctx context.Context, post domain.Post) error
	GetPost(ctx context.Context, id int64) (domain.Post, error)
	DelPost(ctx context.Context, id int64) error

	SetPostCount(ctx context.Context, count int64) error
	GetPostCount(ctx context.Context) (int64, error)

	IncrPostCount(ctx context.Context) error
	DecrPostCount(ctx context.Context) error
}

type RedisPostCache struct {
	cmd        redis.Cmdable
	expiration time.Duration
}

func NewRedisPostCache(cmd redis.Cmdable) PostCache {
	return &RedisPostCache{
		cmd:        cmd,
		expiration: time.Minute * 30,
	}
}

// SetAuthorFirstPagePostList 设置首页帖子列表缓存
func (cache *RedisPostCache) SetAuthorFirstPagePostList(ctx context.Context, userID string, posts []domain.Post) error {
	for i := range posts {
		posts[i].Content = posts[i].Abstract()
	}
	bytes, err := json.Marshal(posts)
	if err != nil {
		return err
	}
	return cache.cmd.Set(ctx, cache.firstPageKey(userID), bytes, cache.expiration).Err()
}

// GetAuthorFirstPagePostList 获取首页帖子列表
func (cache *RedisPostCache) GetAuthorFirstPagePostList(ctx context.Context, userID string) ([]domain.Post, error) {
	bytes, err := cache.cmd.Get(ctx, cache.firstPageKey(userID)).Bytes()
	if err != nil {
		return nil, err
	}
	res := make([]domain.Post, 0)
	err = json.Unmarshal(bytes, &res)
	return res, err
}

// DelAuthorFirstPagePostList 删除缓存首页帖子列表
func (cache *RedisPostCache) DelAuthorFirstPagePostList(ctx context.Context, userID string) error {
	return cache.cmd.Del(ctx, cache.firstPageKey(userID)).Err()
}

// SetPost 设置帖子
func (cache *RedisPostCache) SetPost(ctx context.Context, post domain.Post) error {
	bytes, err := json.Marshal(post)
	if err != nil {
		return err
	}
	return cache.cmd.Set(ctx, cache.postKey(post.ID), bytes, time.Minute).Err()
}

// GetPost 获取帖子
func (cache *RedisPostCache) GetPost(ctx context.Context, id int64) (domain.Post, error) {
	bytes, err := cache.cmd.Get(ctx, cache.postKey(id)).Bytes()
	if err != nil {
		return domain.Post{}, err
	}
	var res domain.Post
	err = json.Unmarshal(bytes, &res)
	return res, err
}

// DelPost 删除帖子
func (cache *RedisPostCache) DelPost(ctx context.Context, id int64) error {
	return cache.cmd.Del(ctx, cache.postKey(id)).Err()
}

// SetPostCount 设置帖子总数
func (cache *RedisPostCache) SetPostCount(ctx context.Context, count int64) error {
	return cache.cmd.Set(ctx, cache.postCountKey(), count, -1).Err()
}

// GetPostCount 获取帖子总数
func (cache *RedisPostCache) GetPostCount(ctx context.Context) (int64, error) {
	return cache.cmd.Get(ctx, cache.postCountKey()).Int64()
}

// IncrPostCount 增加缓存帖子数量
func (cache *RedisPostCache) IncrPostCount(ctx context.Context) error {
	return cache.cmd.Incr(ctx, cache.postCountKey()).Err()
}

// DecrPostCount 减少缓存帖子数量
func (cache *RedisPostCache) DecrPostCount(ctx context.Context) error {
	return cache.cmd.Decr(ctx, cache.postCountKey()).Err()
}

func (cache *RedisPostCache) firstPageKey(userID string) string {
	return fmt.Sprintf("post:firstPage:%s", userID)
}
func (cache *RedisPostCache) postKey(id int64) string {
	return fmt.Sprintf("post:%d", id)
}
func (cache *RedisPostCache) postCountKey() string {
	return fmt.Sprintf("post:count")
}
