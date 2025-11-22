package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"github.com/yexuzz/coinhub-web/internal/service/sms"
	"github.com/yexuzz/coinhub-web/pkg/ratelimit"
)

var errLimited = errors.New("触发限流")

// 装饰器模式
// 加了限流的短息发送

type RateLimitSmsService struct {
	svc     sms.Service
	limiter ratelimit.Limiter
}

func NewRateLimitSmsService(svc sms.Service, limiter ratelimit.Limiter) sms.Service {
	return &RateLimitSmsService{
		svc:     svc,
		limiter: limiter,
	}
}

func (s *RateLimitSmsService) Send(ctx context.Context, tpl string, args []sms.NamedArg, numbers ...string) error {
	limited, err := s.limiter.Limit(ctx, "sms:tencent")
	if err != nil {
		return fmt.Errorf("短信服务判断是否出发限流出错 %w", err)
	}
	if limited {
		return errLimited
	}
	return s.svc.Send(ctx, tpl, args, numbers...)
}
