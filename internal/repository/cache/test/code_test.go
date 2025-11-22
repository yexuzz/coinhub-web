package test

import (
	"context"
	"errors"
	"github.com/yexuzz/coinhub-web/internal/repository/cache/redismocks"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/yexuzz/coinhub-web/internal/repository/cache"
	"go.uber.org/mock/gomock"
	"testing"
)

func Test_codeCache_Set(t *testing.T) {
	testCases := []struct {
		name  string
		mock  func(ctrl *gomock.Controller) redis.Cmdable
		ctx   context.Context
		biz   string
		phone string
		code  string

		wantErr error
	}{
		{
			name: "验证码存储成功",
			mock: func(ctrl *gomock.Controller) redis.Cmdable {
				cmd := redismocks.NewMockCmdable(ctrl)
				res := redis.NewCmd(context.Background())
				res.SetVal(int64(0))
				res.SetErr(nil)
				cmd.EXPECT().Eval(context.Background(), cache.LuaSetCode, []string{"phone_code:login:123"}, []any{"123456"}).
					Return(res)

				return cmd
			},
			ctx:   context.Background(),
			biz:   "login",
			phone: "123",
			code:  "123456",

			wantErr: nil,
		},
		{
			name: "发送太频繁",
			mock: func(ctrl *gomock.Controller) redis.Cmdable {
				cmd := redismocks.NewMockCmdable(ctrl)
				res := redis.NewCmd(context.Background())
				res.SetVal(int64(-1))
				res.SetErr(nil)
				cmd.EXPECT().Eval(context.Background(), cache.LuaSetCode, []string{"phone_code:login:123"}, []any{"123456"}).
					Return(res)

				return cmd
			},
			ctx:   context.Background(),
			biz:   "login",
			phone: "123",
			code:  "123456",

			wantErr: cache.ErrCodeSendTooMany,
		},
		{
			name: "其他错误",
			mock: func(ctrl *gomock.Controller) redis.Cmdable {
				cmd := redismocks.NewMockCmdable(ctrl)
				res := redis.NewCmd(context.Background())
				res.SetVal(int64(-2))
				res.SetErr(errors.New("系统错误"))
				cmd.EXPECT().Eval(context.Background(), cache.LuaSetCode, []string{"phone_code:login:123"}, []any{"123456"}).
					Return(res)

				return cmd
			},
			ctx:   context.Background(),
			biz:   "login",
			phone: "123",
			code:  "123456",

			wantErr: errors.New("系统错误"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			c := cache.NewCodeCache(tc.mock(ctrl))
			err := c.Set(tc.ctx, tc.biz, tc.phone, tc.code)
			assert.Equal(t, tc.wantErr, err)
		})
	}
}
