package jwt

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"time"
)

// AccessTokenKey 因为 JWT Key 不太可能变，所以可以直接写成常量
// 也可以考虑做成依赖注入
var AccessTokenKey = []byte("moyn8y9abnd7q4zkq2m73yw8tu9j5ixm")
var RefreshTokenKey = []byte("moyn8y9abnd7q4zkq2m73yw8tu9j5ixA")

type RedisHandler struct {
	cmd redis.Cmdable
	//长token的过期时间
	rtExpiration time.Duration
}

func NewRedisHandler(cmd redis.Cmdable) Handler {
	return &RedisHandler{
		cmd:          cmd,
		rtExpiration: time.Hour * 24 * 7,
	}
}

func (h *RedisHandler) SetJwtToken(ctx *gin.Context, ssid string, uid string) error {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, UserClaims{
		UserID:    uid,
		Ssid:      ssid,
		UserAgent: ctx.GetHeader("User-Agent"),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 30)),
		},
	})
	tokenStr, err := token.SignedString(AccessTokenKey)
	if err != nil {
		return err
	}
	ctx.Header("x-jwt-token", tokenStr)
	return nil
}

// ClearToken 清除 token
func (h *RedisHandler) ClearToken(ctx *gin.Context) error {
	// 正常用户的这两个 token 都会被前端更新
	// 也就是说在登录校验里面，走不到 redis 那一步就返回了
	ctx.Header("x-jwt-token", "")
	ctx.Header("x-refresh-token", "")
	// 这里不可能拿不到
	uc := ctx.MustGet("user").(UserClaims)
	return h.cmd.Set(ctx, h.key(uc.Ssid), "", h.rtExpiration).Err()
}

func (h *RedisHandler) key(ssid string) string {
	return fmt.Sprintf("users:ssid:%s", ssid)
}

// SetLoginToken 设置登录后的 token
func (h *RedisHandler) SetLoginToken(ctx *gin.Context, uid string) error {
	ssid := uuid.NewString()
	err := h.SetJwtToken(ctx, ssid, uid)
	if err != nil {
		return err
	}
	return h.setRefreshToken(ctx, ssid, uid)
}

func (h *RedisHandler) setRefreshToken(ctx *gin.Context, ssid string, uid string) error {
	rc := RefreshClaims{
		UID:  uid,
		Ssid: ssid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 7)),
		},
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, rc)
	refreshTokenStr, err := refreshToken.SignedString(RefreshTokenKey)
	if err != nil {
		return err
	}
	ctx.Header("x-refresh-token", refreshTokenStr)
	return nil
}

func (h *RedisHandler) CheckSession(ctx *gin.Context, ssid string) error {
	logout, err := h.cmd.Exists(ctx, fmt.Sprintf("users:ssid:%s", ssid)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return err
	}
	if logout > 0 {
		return errors.New("用户已经退出登录")
	}
	return nil
}

func (h *RedisHandler) ExtractTokenString(ctx *gin.Context) string {
	return ctx.GetHeader("Authorization")
}
