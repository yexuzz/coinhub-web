package ioc

import (
	"github.com/yexuzz/coinhub-web/pkg/logger"
	zl "github.com/yexuzz/gokitx-core/logger"
	"github.com/yexuzz/gokitx-core/logger/zap_logger"
	"go.uber.org/zap"
)

func InitLogger() logger.Logger {
	l, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	return logger.NewZapLogger(l)
}

func InitZapLogger() zl.Logger {
	return zap_logger.NewZapLogger(zl.NewLoggerConfig())
}
