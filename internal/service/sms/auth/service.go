package auth

import (
	"context"
	"github.com/golang-jwt/jwt/v5"
	"github.com/yexuzz/coinhub-web/internal/service/sms"
)

type Service struct {
	svc    sms.Service
	jwtKey string
}

func NewService(svc sms.Service) sms.Service {
	return &Service{
		svc:    svc,
		jwtKey: "xxxxxx",
	}
}

// Send 发送，biz代表必须是线下申请的一个代表业务方的token
func (s Service) Send(ctx context.Context, biz string, args []sms.NamedArg, numbers ...string) error {
	var c Claims
	_, err := jwt.ParseWithClaims(biz, &c, func(token *jwt.Token) (any, error) {
		return s.jwtKey, nil
	})
	if err != nil {
		return err
	}
	return s.svc.Send(ctx, biz, args, numbers...)
}

type Claims struct {
	Tpl string
	jwt.RegisteredClaims
}
