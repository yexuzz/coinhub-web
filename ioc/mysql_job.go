package ioc

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/job"
	"github.com/yexuzz/coinhub-web/internal/service"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"time"
)

func InitScheduler(jobSvc service.JobService, local *job.LocalFuncExecutor, l logger.Logger) *job.Scheduler {
	res := job.NewScheduler(jobSvc, l)
	res.RegisterExecutor(local)
	return res
}

func InitLocalFuncExecutor(svc service.RankingService) *job.LocalFuncExecutor {
	res := job.NewLocalFuncExecutor()
	res.RegisterFuncs("ranking", func(ctx context.Context, job domain.Job) error {
		ctx, cancel := context.WithTimeout(ctx, time.Second*30)
		defer cancel()
		_, err := svc.TopN(ctx)
		return err
	})
	return res
}
