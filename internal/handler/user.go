package handler

import (
	"errors"
	regexp "github.com/dlclark/regexp2"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/dto/vo"
	"github.com/yexuzz/coinhub-web/internal/errs"
	jwt2 "github.com/yexuzz/coinhub-web/internal/handler/jwt"
	"github.com/yexuzz/coinhub-web/internal/service"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"log"
	"net/http"
)

// 确保 UserHandler 实现了 Handler 接口
var _ Handler = (*UserHandler)(nil)

type UserHandler struct {
	phoneRegexExp    *regexp.Regexp
	passwordRegexExp *regexp.Regexp
	userSvc          service.UserService
	codeSvc          service.CodeService
	logger           logger.Logger
	jwt2.Handler
}

func NewUserHandler(jwtHdl jwt2.Handler, userSvc service.UserService, codeSvc service.CodeService, logger logger.Logger) *UserHandler {
	const (
		phoneRegexPattern    = `^1[3-9]\d{9}$`
		passwordRegexPattern = `^(?![A-Za-z]+$)(?!\d+$)(?![^A-Za-z0-9]+$)[A-Za-z\d\W]{6,24}$`
	)
	return &UserHandler{
		phoneRegexExp:    regexp.MustCompile(phoneRegexPattern, regexp.None),
		passwordRegexExp: regexp.MustCompile(passwordRegexPattern, regexp.None),
		Handler:          jwtHdl,
		userSvc:          userSvc,
		codeSvc:          codeSvc,
		logger:           logger,
	}
}

func (h *UserHandler) RegisterRoutes(server *gin.Engine) {
	ug := server.Group("/user")

	ug.POST("/send/signup/sms", ginx.WrapBody[input.SendSignUpSmsCodeReq](h.SendSignUpSmsCode))
	ug.POST("/signup", ginx.WrapBody[input.SignUpReq](h.SignUp))
	ug.POST("/set/pwd", ginx.WrapBodyAndClaims[input.SetPasswordReq](h.SetPassword))
	ug.POST("/pwd/login", ginx.WrapBody[input.PasswordLoginReq](h.PasswordLogin))
	ug.POST("/send/login/sms", ginx.WrapBody[input.SendSmsLoginCodeReq](h.SendSmsLoginCode))
	ug.POST("/sms/login", ginx.WrapBody[input.SmsLoginReq](h.SmsLogin))
	ug.POST("/logout", h.Logout)
	ug.GET("/profile", ginx.WrapClaims(h.Profile))
	ug.GET("/refreshToken", h.RefreshToken)
	ug.GET("/edit", ginx.WrapBodyAndClaims[input.EditReq](h.Edit))
}

// SendSignUpSmsCode 发送手机号注册验证码
func (h *UserHandler) SendSignUpSmsCode(ctx *gin.Context, req input.SendSignUpSmsCodeReq) (ginx.Result, error) {
	//手机号码正则校验
	isPhone, err := h.phoneRegexExp.MatchString(req.Phone)
	if err != nil {
		h.logger.Error("校验手机号码正则失败", logger.Error(err))
		return errs.UserInternalServerErrorResult, err
	}
	if !isPhone {
		return ginx.Result{Code: errs.UserInvalidPhone, Message: "手机号码格式有误"}, nil
	}

	//发送验证码
	err = h.codeSvc.Send(ctx, "signup", req.Phone)
	if err != nil {
		h.logger.Error("发送验证码失败", logger.String("phone", req.Phone), logger.Error(err))
		return errs.CodeInternalServerErrorResult, err
	}
	return errs.SuccessResult, nil
}

// SignUp 用户注册
func (h *UserHandler) SignUp(ctx *gin.Context, req input.SignUpReq) (ginx.Result, error) {
	//验证手机格式是否正确
	isPhone, err := h.phoneRegexExp.MatchString(req.Phone)
	if err != nil {
		return errs.UserInternalServerErrorResult, err
	}
	if !isPhone {
		return ginx.Result{Code: errs.UserInvalidPhone, Message: "手机号码格式有误"}, nil
	}

	//验证验证码是否正确
	ok, err := h.codeSvc.Verify(ctx, "signup", req.Phone, req.Code)
	if err != nil {
		if errors.Is(err, service.ErrCodeVerifyTooManyTimes) {
			return ginx.Result{Code: errs.CodeVerifyTooManyTimes, Message: "验证次数太多"}, nil
		}
		return errs.CodeInternalServerErrorResult, err
	}
	if !ok {
		return ginx.Result{Code: errs.CodeVerifyFailed, Message: "验证码错误"}, nil
	}

	//创建用户
	u := domain.User{
		Phone: req.Phone,
	}
	u.SetDefaultValue()

	err = h.userSvc.CreateUser(ctx, u)
	if err != nil {
		if errors.Is(err, service.ErrUserDuplicate) {
			return ginx.Result{Code: errs.UserAlreadyExists, Message: err.Error()}, nil
		}
		return errs.UserInternalServerErrorResult, err
	}

	//设置登录状态 jwt
	if err = h.SetLoginToken(ctx, u.UserID); err != nil {
		return errs.JwtInternalServerErrorResult, err
	}

	return errs.SuccessResult, nil
}

// SetPassword 设置登录密码
func (h *UserHandler) SetPassword(ctx *gin.Context, req input.SetPasswordReq, uc ginx.UserClaims) (ginx.Result, error) {
	if req.Password != req.ConfirmPassword {
		return ginx.Result{Code: errs.UserInvalidConfirmPassword, Message: "两次密码不一致"}, nil
	}

	user := domain.User{
		UserID:   uc.UserID,
		Password: req.Password,
	}

	//密码加密
	err := user.Encryption()
	if err != nil {
		return errs.UserInternalServerErrorResult, err
	}

	//修改用户信息
	err = h.userSvc.ChangeUserInfo(ctx, user)
	if err != nil {
		return errs.UserInternalServerErrorResult, err
	}
	return errs.SuccessResult, nil
}

// PasswordLogin 用户密码登录
func (h *UserHandler) PasswordLogin(ctx *gin.Context, req input.PasswordLoginReq) (ginx.Result, error) {
	user, err := h.userSvc.PwdLogin(ctx.Request.Context(), domain.User{
		Phone:    req.Phone,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserOrPassword) {
			return ginx.Result{Code: errs.UserInvalidAccountOrPassword, Message: "手机号码或密码错误"}, nil
		}
		return errs.UserInternalServerErrorResult, err
	}

	//设置登录token
	if err = h.SetLoginToken(ctx, user.UserID); err != nil {
		return errs.JwtInternalServerErrorResult, err
	}
	return errs.SuccessResult, nil
}

// SendSmsLoginCode 发送短信登录验证码
func (h *UserHandler) SendSmsLoginCode(ctx *gin.Context, req input.SendSmsLoginCodeReq) (ginx.Result, error) {
	//校验手机号码是否正确
	isPhone, err := h.phoneRegexExp.MatchString(req.Phone)
	if err != nil {
		log.Println("校验手机号错误", err)
		return errs.UserInternalServerErrorResult, err
	}
	if !isPhone {
		return ginx.Result{Code: errs.UserInvalidPhone, Message: "手机号码格式有误"}, nil
	}

	//发送验证码
	err = h.codeSvc.Send(ctx, "login", req.Phone)
	if err != nil {
		if errors.Is(err, service.ErrSendCodeTooMany) {
			return ginx.Result{Code: errs.CodeSendTooMany, Message: "验证码发送太频繁"}, nil
		}
		return errs.CodeInternalServerErrorResult, err
	}

	return errs.SuccessResult, nil
}

// SmsLogin 短信登录
func (h *UserHandler) SmsLogin(ctx *gin.Context, req input.SmsLoginReq) (ginx.Result, error) {
	//校验验证码
	ok, err := h.codeSvc.Verify(ctx, "login", req.Phone, req.Code)
	if err != nil {
		if errors.Is(err, service.ErrCodeVerifyTooManyTimes) {
			return ginx.Result{Code: errs.CodeVerifyTooManyTimes, Message: "验证次数太多"}, nil
		}
		return errs.CodeInternalServerErrorResult, err
	}
	if !ok {
		return ginx.Result{Code: errs.CodeVerifyFailed, Message: "验证码错误"}, nil
	}

	//登录 不存在则创建
	user, err := h.userSvc.GetOrCreate(ctx, req.Phone)
	if err != nil {
		return errs.UserInternalServerErrorResult, err
	}

	//设置登录token
	err = h.SetLoginToken(ctx, user.UserID)
	if err != nil {
		return errs.JwtInternalServerErrorResult, err
	}

	return errs.SuccessResult, nil
}

// Logout 退出登录
func (h *UserHandler) Logout(ctx *gin.Context) {
	if err := h.ClearToken(ctx); err != nil {
		log.Println("退出登录失败", err)
		ctx.JSON(http.StatusOK, errs.JwtInternalServerErrorResult)
		return
	}
	ctx.JSON(http.StatusOK, errs.SuccessResult)
	return
}

// Profile 获取用户信息
func (h *UserHandler) Profile(ctx *gin.Context, uc ginx.UserClaims) (ginx.Result, error) {
	u, err := h.userSvc.GetUserInfo(ctx, uc.UserID)
	if err != nil {
		return errs.UserInternalServerErrorResult, err
	}

	return errs.SuccessResult.WithData(vo.DomainToUserVo(u)), nil
}

// Edit 修改用户信息
func (h *UserHandler) Edit(ctx *gin.Context, req input.EditReq, uc ginx.UserClaims) (ginx.Result, error) {
	err := h.userSvc.ChangeUserInfo(ctx, domain.User{
		UserID:   uc.UserID,
		Nickname: req.Nickname,
	})
	if err != nil {
		return errs.UserInternalServerErrorResult, err
	}
	return errs.SuccessResult, nil
}

// RefreshToken 刷新登录token
func (h *UserHandler) RefreshToken(ctx *gin.Context) {
	// 只有这个接口，拿出来的才是 refresh_token，其它地方都是 access token
	refreshToken := h.ExtractTokenString(ctx)
	var rc jwt2.RefreshClaims
	token, err := jwt.ParseWithClaims(refreshToken, &rc, func(token *jwt.Token) (interface{}, error) {
		return jwt2.RefreshTokenKey, nil
	})
	if err != nil || !token.Valid {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	err = h.CheckSession(ctx, rc.Ssid)
	if err != nil {
		// 信息量不足
		// 要么 redis 有问题，要么已经退出登录
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	// 搞个新的 access_token
	err = h.SetJwtToken(ctx, rc.UID, rc.Ssid)
	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	ctx.JSON(http.StatusOK, errs.SuccessResult)
}
