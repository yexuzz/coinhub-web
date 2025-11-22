package failover

import (
	"context"
	"errors"
	"github.com/yexuzz/coinhub-web/internal/service/sms"
	"log"
)

type FailoverSmsService struct {
	svcs []sms.Service
}

func NewFailoverSmsService(svcs []sms.Service) sms.Service {
	return &FailoverSmsService{
		svcs: svcs,
	}
}

func (s *FailoverSmsService) Send(ctx context.Context, tpl string, args []sms.NamedArg, numbers ...string) error {
	for _, svc := range s.svcs {
		err := svc.Send(ctx, tpl, args, numbers...)
		if err == nil {
			return nil
		}
		//输出日志 监控
		log.Println(err)
	}
	return errors.New("全部服务商失败")
}
