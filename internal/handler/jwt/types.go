package jwt

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
)

type Handler interface {
	ClearToken(ctx *gin.Context) error
	SetLoginToken(ctx *gin.Context, uid string) error
	SetJwtToken(ctx *gin.Context, ssid string, uid string) error
	CheckSession(ctx *gin.Context, ssid string) error
	ExtractTokenString(ctx *gin.Context) string
}

type RefreshClaims struct {
	UID  string
	Ssid string
	jwt.RegisteredClaims
}

type UserClaims = ginx.UserClaims
