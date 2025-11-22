package cache

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
)

//go:embed lua/set_code.lua
var LuaSetCode string

//go:embed lua/verify_code.lua
var LuaVerifyCode string

var (
	ErrCodeSendTooMany        = errors.New("发送太频繁")
	ErrCodeVerifyTooManyTimes = errors.New("验证次数太多")
	ErrUnknownForCode         = errors.New("未知错误")
)

type CodeCache interface {
	Set(ctx context.Context, biz, phone, code string) error
	Verify(ctx context.Context, biz, phone, inputCode string) (bool, error)
}

type codeCache struct {
	cmd redis.Cmdable
}

func NewCodeCache(cmd redis.Cmdable) CodeCache {
	return &codeCache{
		cmd: cmd,
	}
}

func (c *codeCache) Set(ctx context.Context, biz, phone, code string) error {
	fmt.Println(c.key(biz, phone))
	res, err := c.cmd.Eval(ctx, LuaSetCode, []string{c.key(biz, phone)}, code).Int()
	if err != nil {
		return err
	}
	switch res {
	case 0:
		return nil
	case -1: //发送太频繁
		return ErrCodeSendTooMany
	default: //系统错误
		return errors.New("系统错误")
	}
}

func (c *codeCache) Verify(ctx context.Context, biz, phone, inputCode string) (bool, error) {
	res, err := c.cmd.Eval(ctx, LuaVerifyCode, []string{c.key(biz, phone)}, []string{inputCode}).Int()
	if err != nil {
		return false, err
	}
	switch res {
	case 0:
		return true, nil
	case -1: //验证失败次数太多
		return false, ErrCodeVerifyTooManyTimes
	case -2: //验证错误
		return false, nil
	default:
		return false, ErrUnknownForCode
	}
}

func (c *codeCache) key(biz, phone string) string {
	return fmt.Sprintf("phone_code:%s:%s", biz, phone)
}
