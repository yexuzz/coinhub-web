package job

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/service"
	"time"
)

type RankingJob struct {
	rankingSvc service.RankingService
	timeout    time.Duration
}

func NewRankingJob(rankingSvc service.RankingService) *RankingJob {
	return &RankingJob{
		rankingSvc: rankingSvc,
		timeout:    time.Minute,
	}
}

func (j *RankingJob) Name() string {
	return "ranking"
}

func (j *RankingJob) Run(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
