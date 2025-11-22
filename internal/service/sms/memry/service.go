package memry

import (
	"context"
	"fmt"

	mySms "github.com/yexuzz/coinhub-web/internal/service/sms"
)

type Service struct {
}

func NewService() mySms.Service {
	return &Service{}
}

func (s *Service) Send(ctx context.Context, tplID string, args []mySms.NamedArg, numbers ...string) error {
	fmt.Println(args)
	return nil
}
