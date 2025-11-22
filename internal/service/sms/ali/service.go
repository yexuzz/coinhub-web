package ali

import (
	"context"
	mySms "github.com/yexuzz/coinhub-web/internal/service/sms"
)

type Service struct {
}

func (s Service) Send(ctx context.Context, tpl string, args []mySms.NamedArg, numbers ...string) error {
	//TODO implement me
	panic("implement me")
}
