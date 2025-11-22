package app

import (
	"github.com/gin-gonic/gin"
	"github.com/yexuzz/coinhub-web/internal/events"
)

type App struct {
	WebServer *gin.Engine
	Consumers []events.Consumer
	//Cron      *cron.Cron
}
