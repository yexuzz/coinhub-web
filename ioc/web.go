package ioc

import (
	"context"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/yexuzz/coinhub-web/internal/handler"
	"github.com/yexuzz/coinhub-web/internal/handler/jwt"
	"github.com/yexuzz/coinhub-web/internal/handler/operation"
	"github.com/yexuzz/coinhub-web/internal/middleware"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
	"github.com/yexuzz/coinhub-web/pkg/ginx/middlewares/logger"
	"github.com/yexuzz/coinhub-web/pkg/ginx/middlewares/metric"
	fmtLogger "github.com/yexuzz/coinhub-web/pkg/logger"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"strings"
	"time"
)

func InitWebService(mdls []gin.HandlerFunc, hdls []handler.Handler) *gin.Engine {
	server := gin.Default()
	server.Use(mdls...)
	for _, hdl := range hdls {
		hdl.RegisterRoutes(server)
	}
	return server
}

func InitHandlers(
	userHandler *handler.UserHandler,
	orHandler *operation.OperationHandler,
	postHdl *handler.PostHandler,

) []handler.Handler {
	return []handler.Handler{userHandler, orHandler, postHdl}
}

func InitMiddlewares(jwtHdl jwt.Handler, l fmtLogger.Logger) []gin.HandlerFunc {
	ginx.InitCounter(prometheus.CounterOpts{
		Namespace: "zgf",
		Subsystem: "coinhub",
		Name:      "http_biz_code",
		Help:      "http的业务错误码",
	})
	return []gin.HandlerFunc{
		corsHdl(),
		metric.NewPrometheusMiddlewareBuilder(
			"zgf",
			"coinhub",
			"gin_http",
			"统计gin的http接口",
			"").Build(),
		otelgin.Middleware("coinhub"),
		logger.NewMiddlewareBuilder(func(ctx context.Context, al *logger.AccessLog) {
			l.Info("http请求", fmtLogger.Field{Key: "AccessLog", Value: *al})
		}).WithAllowReqBody().WithAllowRespBody().Build(),
		middleware.NewLoginJwtMiddlewareBuilder(jwtHdl).
			IgnorePaths("/user/signup").
			IgnorePaths("/user/pwd/login").
			IgnorePaths("/user/sms/login").
			IgnorePaths("/user/send/signup/sms").
			IgnorePaths("/user/send/login/sms").
			Build(),
	}
}

func corsHdl() gin.HandlerFunc {
	return cors.New(cors.Config{
		//AllowOrigins: []string{"*"},
		//AllowMethods: []string{"POST", "GET"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
		// 你不加这个，前端是拿不到的
		ExposeHeaders: []string{"x-jwt-token", "x-refresh-token"},
		// 是否允许你带 cookie 之类的东西
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			if strings.HasPrefix(origin, "http://localhost") {
				// 你的开发环境
				return true
			}
			return strings.Contains(origin, "yourcompany.com")
		},
		MaxAge: 12 * time.Hour,
	})
}
