package integration

import (
	"bytes"
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/yexuzz/coinhub-web/internal/errs"
	//"github.com/yexuzz/coinhub/internal/integration/startup"
	"github.com/yexuzz/coinhub-web/ioc"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
	"github.com/yexuzz/ekit/net/httpx/httptestx"
	"time"

	"github.com/stretchr/testify/require"
	"net/http"
	"testing"
)

func TestUserHandler_e2e_SendLoginSmsCode(t *testing.T) {
	//app := startup.Init()
	rdb := ioc.InitRedis()

	testCases := []struct {
		name string

		//准备数据
		before func(t *testing.T)
		//验证数据
		after func(t *testing.T)

		reqBody string

		wantCode int
		wantBody ginx.Result
	}{
		{
			name: "发送成功",
			before: func(t *testing.T) {

			},
			after: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				val, err := rdb.GetDel(ctx, "phone_code:login:18860313695").Result()
				cancel()
				assert.NoError(t, err)
				assert.True(t, len(val) == 6)
			},
			reqBody: `
{
	"phone":"18860313695"
}
`,
			wantCode: 200,
			wantBody: errs.SuccessResult,
		},
		{
			name: "手机号码有误",
			before: func(t *testing.T) {

			},
			after: func(t *testing.T) {

			},
			reqBody: `
{
	"phone":"188603136951"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.UserInvalidPhone, Message: "手机号码格式有误"},
		},
		{
			name: "发送太频繁",
			before: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				_, err := rdb.Set(ctx, "phone_code:login:18860313695", "123456", time.Minute*9+time.Second*30).Result()
				cancel()
				assert.NoError(t, err)

			},
			after: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				val, err := rdb.GetDel(ctx, "phone_code:login:18860313695").Result()
				cancel()
				assert.NoError(t, err)
				assert.Equal(t, "123456", val)
			},
			reqBody: `
{
	"phone":"18860313695"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.CodeSendTooMany, Message: "验证码发送太频繁"},
		},
		{
			name: "发送太频繁",
			before: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				_, err := rdb.Set(ctx, "phone_code:login:18860313695", "123456", time.Minute*9+time.Second*30).Result()
				cancel()
				assert.NoError(t, err)

			},
			after: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				val, err := rdb.GetDel(ctx, "phone_code:login:18860313695").Result()
				cancel()
				assert.NoError(t, err)
				assert.Equal(t, "123456", val)
			},
			reqBody: `
{
	"phone":"18860313695"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.CodeSendTooMany, Message: "验证码发送太频繁"},
		},
		{
			name: "系统错误",
			before: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				_, err := rdb.Set(ctx, "phone_code:login:18860313695", "123456", 0).Result()
				cancel()
				assert.NoError(t, err)

			},
			after: func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				//清理数据
				val, err := rdb.GetDel(ctx, "phone_code:login:18860313695").Result()
				cancel()
				assert.NoError(t, err)
				assert.Equal(t, "123456", val)
			},
			reqBody: `
{
	"phone":"18860313695"
}
`,
			wantCode: 200,
			wantBody: errs.CodeInternalServerErrorResult,
		},
		{
			name: "json错误",
			before: func(t *testing.T) {
			},
			after: func(t *testing.T) {
			},
			reqBody: `
{
	"phone":"18860313695"，
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: 400000000, Message: "参数错误"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.before(t)
			req, err := http.NewRequest(http.MethodPost, "/user/send/login/sms", bytes.NewBuffer([]byte(tc.reqBody)))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptestx.NewJSONResponseRecorder[ginx.Result]()

			//这是http请求进去gin的框架入口

			//app.WebServer.ServeHTTP(recorder, req)
			assert.Equal(t, tc.wantCode, recorder.Code)
			resp, err := recorder.Scan()
			require.NoError(t, err)
			assert.Equal(t, tc.wantBody, resp)
			tc.after(t)
		})
	}
}
