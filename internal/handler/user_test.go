package handler

import (
	"bytes"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yexuzz/coinhub-web/internal/errs"
	"github.com/yexuzz/coinhub-web/internal/handler/jwt"
	hdlmocks "github.com/yexuzz/coinhub-web/internal/handler/mocks"
	"github.com/yexuzz/coinhub-web/internal/service"
	svcmocks "github.com/yexuzz/coinhub-web/internal/service/mocks"
	"github.com/yexuzz/coinhub-web/pkg/ekit/net/httpx/httptestx"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
	"go.uber.org/mock/gomock"
	"net/http"
	"testing"
)

func TestUserHandler_SignUp(t *testing.T) {
	testCases := []struct {
		name string

		mock func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService)

		reqBody string

		wantCode int
		wantBody ginx.Result
	}{

		{
			name: "注册成功",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(true, nil)
				userSvc.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(nil)
				jwtHdl.EXPECT().SetLoginToken(gomock.Any(), gomock.Any()).Return(nil)
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"123456"
}
`,
			wantCode: 200,
			wantBody: errs.SuccessResult,
		},
		{
			name: "json参数不合法",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"123456",
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.InternalParam, Message: "参数错误"},
		},
		{
			name: "手机号码格式有误",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"188603136951",
	"code":"123456"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.UserInvalidPhone, Message: "手机号码格式有误"},
		},
		{
			name: "验证次数太多",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(false, service.ErrCodeVerifyTooManyTimes)
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"123456"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.CodeVerifyTooManyTimes, Message: "验证次数太多"},
		},
		{
			name: "验证code系统错误",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(false, errors.New("系统错误"))
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"123456"
}
`,
			wantCode: 200,
			wantBody: errs.CodeInternalServerErrorResult,
		},
		{
			name: "验证码错误",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(false, nil)
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"1234561"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.CodeVerifyFailed, Message: "验证码错误"},
		},
		{
			name: "用户已存在",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(true, nil)
				userSvc.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(service.ErrUserDuplicate)

				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"123456"
}
`,
			wantCode: 200,
			wantBody: ginx.Result{Code: errs.UserAlreadyExists, Message: service.ErrUserDuplicate.Error()},
		},
		{
			name: "创建用户系统错误",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(true, nil)
				userSvc.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(errors.New("系统错误"))
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"1234561"
}
`,
			wantCode: 200,
			wantBody: errs.UserInternalServerErrorResult,
		},
		{
			name: "生成jwt系统错误",
			mock: func(ctrl *gomock.Controller) (jwt.Handler, service.UserService, service.CodeService) {
				jwtHdl := hdlmocks.NewMockHandler(ctrl)
				userSvc := svcmocks.NewMockUserService(ctrl)
				codeSvc := svcmocks.NewMockCodeService(ctrl)
				codeSvc.EXPECT().Verify(gomock.Any(), "signup", gomock.Any(), gomock.Any()).Return(true, nil)
				userSvc.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(nil)
				jwtHdl.EXPECT().SetLoginToken(gomock.Any(), gomock.Any()).Return(errors.New("系统错误"))
				return jwtHdl, userSvc, codeSvc
			},
			reqBody: `
{
	"phone":"18860313695",
	"code":"1234561"
}
`,
			wantCode: 200,
			wantBody: errs.JwtInternalServerErrorResult,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			jwtHdl, uSvc, cSvc := tc.mock(ctrl)
			h := NewUserHandler(jwtHdl, uSvc, cSvc, nil)

			server := gin.Default()
			h.RegisterRoutes(server)
			req, err := http.NewRequest(http.MethodPost, "/user/signup", bytes.NewBuffer([]byte(tc.reqBody)))
			//断言一定没有错误
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptestx.NewJSONResponseRecorder[ginx.Result]()

			//这是http请求进去gin的框架入口
			server.ServeHTTP(recorder, req)
			assert.Equal(t, tc.wantCode, recorder.Code)
			resp, err := recorder.Scan()
			require.NoError(t, err)
			assert.Equal(t, tc.wantBody, resp)
		})
	}
}
