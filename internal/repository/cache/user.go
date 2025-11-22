package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"time"
)

// ErrKeyNotExist 因为目前还是只有一个实现，所以可以保持用别名
var ErrKeyNotExist = redis.Nil

type UserCache interface {
	GetUser(ctx context.Context, userID string) (domain.User, error)
	SetUser(ctx context.Context, u domain.User) error
	DeleteUser(ctx context.Context, userID string) error
}

type RedisUserCache struct {
	cmd redis.Cmdable
	// 过期时间
	expiration time.Duration
}

func NewUserCache(cmd redis.Cmdable) UserCache {
	return &RedisUserCache{
		cmd:        cmd,
		expiration: time.Minute * 15,
	}
}

// GetUser 获取用户信息
func (c *RedisUserCache) GetUser(ctx context.Context, userID string) (domain.User, error) {
	val, err := c.cmd.Get(ctx, c.key(userID)).Result()
	if err != nil {
		return domain.User{}, err
	}
	var u domain.User
	err = json.Unmarshal([]byte(val), &u)
	return u, err
}

// SetUser 设置用户信息
func (c *RedisUserCache) SetUser(ctx context.Context, u domain.User) error {
	val, err := json.Marshal(u)
	if err != nil {
		return err
	}
	return c.cmd.Set(ctx, c.key(u.UserID), val, c.expiration).Err()
}

// DeleteUser 删除用户信息
func (c *RedisUserCache) DeleteUser(ctx context.Context, userID string) error {
	return c.cmd.Del(ctx, c.key(userID)).Err()
}

func (c *RedisUserCache) key(userID string) string {
	return fmt.Sprintf("user:info:%s", userID)
}
