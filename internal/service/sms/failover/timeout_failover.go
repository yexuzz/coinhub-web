package failover

import (
	"context"
	"errors"
	"github.com/yexuzz/coinhub-web/internal/service/sms"
	"sync/atomic"
)

type TimeoutFailoverSmsService struct {
	svcs []sms.Service
	idx  int32
	cnt  int32
	//阈值
	//连续超时超过这个数值 就要切换
	threshold int32
}

func NewTimeoutFailoverSmsService(svcs []sms.Service) sms.Service {
	return &TimeoutFailoverSmsService{
		svcs: svcs,
	}
}

func (s *TimeoutFailoverSmsService) Send(ctx context.Context, tpl string, args []sms.NamedArg, numbers ...string) error {
	idx := atomic.LoadInt32(&s.idx)
	cnt := atomic.LoadInt32(&s.cnt)
	if cnt > s.threshold {
		//这里要切换，换新的下标，往后挪了一个
		newIdx := (idx + 1) % int32(len(s.svcs))
		if atomic.CompareAndSwapInt32(&s.idx, idx, newIdx) {
			//我成功往后挪了一位
			atomic.StoreInt32(&s.cnt, 0)
		}
		//else 就是出现并发，别人换成功了
		//idx = newIdx
		idx = atomic.LoadInt32(&s.idx)
	}

	svc := s.svcs[idx]
	err := svc.Send(ctx, tpl, args, numbers...)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		atomic.AddInt32(&s.cnt, 1)
	case err == nil:
		//连续超时状态被打断
		atomic.AddInt32(&s.cnt, 0)
	default:
		//非超时错误 可以选择切换 或者 不切换
	}
	return err
}
