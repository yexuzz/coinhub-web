package sms

import "context"

type Service interface {
	Send(ctx context.Context, biz string, args []NamedArg, numbers ...string) error
}

type NamedArg struct {
	Name string
	Val  string
}
