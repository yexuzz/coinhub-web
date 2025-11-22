package ioc

import (
	"github.com/robfig/cron/v3"
	"github.com/yexuzz/coinhub-web/internal/job"
	"github.com/yexuzz/coinhub-web/internal/service"
	"github.com/yexuzz/coinhub-web/pkg/logger"
)

func InitRankingJob(svc service.RankingService) *job.RankingJob {
	return job.NewRankingJob(svc)
}

func InitJobs(l logger.Logger, rankingJob *job.RankingJob) *cron.Cron {
	res := cron.New(cron.WithSeconds())
	cbd := job.NewCronJobBuilder(l)
	//每三分钟一次
	_, err := res.AddJob("0 */3 * * *", cbd.Build(rankingJob))
	if err != nil {
		panic(err)
	}
	return res
}
