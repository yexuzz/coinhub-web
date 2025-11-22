package domain

import (
	"github.com/robfig/cron/v3"
	"time"
)

type Job struct {
	ID   int64
	Name string //任务名称

	Cron string

	Executor string
	Config   string //通用的任务的抽象 具体的任务设置具体的值
	Version  int64

	CancelFunc func() error
}

func (j Job) NextTime() time.Time {
	parser := cron.NewParser(
		cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
	)
	s, _ := parser.Parse(j.Cron)
	return s.Next(time.Now())
}
