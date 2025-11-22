package ioc

import (
	"github.com/redis/go-redis/v9"
	"github.com/yexuzz/coinhub-web/internal/service/sms"
	"github.com/yexuzz/coinhub-web/internal/service/sms/memry"
	"github.com/yexuzz/coinhub-web/internal/service/sms/ratelimit"
	ratelimit2 "github.com/yexuzz/coinhub-web/pkg/ratelimit"
	"time"
)

func InitSmsService(cmd redis.Cmdable) sms.Service {
	return ratelimit.NewRateLimitSmsService(memry.NewService(),
		ratelimit2.NewRedisSlidingWindowLimiter(cmd, time.Second, 100))
}
