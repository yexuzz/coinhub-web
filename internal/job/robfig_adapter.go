package job

import (
	"context"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"time"
)

type RankingJobAdapter struct {
	job    Job
	logger logger.Logger
	p      prometheus.Summary
}

func NewRankingJobAdapter(j Job, l logger.Logger) *RankingJobAdapter {
	p := prometheus.NewSummary(prometheus.SummaryOpts{
		Name: "cron_job",
		ConstLabels: map[string]string{
			"name": j.Name(),
		},
	})
	prometheus.MustRegister(p)
	return &RankingJobAdapter{
		job:    j,
		logger: l,
		p:      p,
	}
}

func (j *RankingJobAdapter) Run() {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		j.p.Observe(float64(duration))

	}()
	err := j.job.Run(context.Background())
	if err != nil {
		j.logger.Error("执行定时任务失败", logger.String("name", j.job.Name()), logger.Error(err))
	}
}
