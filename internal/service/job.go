package service

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/repository"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"github.com/yexuzz/coinhub-web/pkg/safe"
	"time"
)

type JobService interface {
	// Preempt 抢占
	Preempt(ctx context.Context) (domain.Job, error)
	ResetNextTime(ctx context.Context, job domain.Job) error
}

type CronJobService struct {
	refreshInterval time.Duration
	jobRepo         repository.JobRepository
	logger          logger.Logger
}

func NewCronJobService(refreshInterval time.Duration, jobRepo repository.JobRepository, logger logger.Logger) JobService {
	return &CronJobService{
		refreshInterval: refreshInterval,
		jobRepo:         jobRepo,
		logger:          logger,
	}
}

// Preempt 抢占任务
func (s *CronJobService) Preempt(ctx context.Context) (domain.Job, error) {
	job, err := s.jobRepo.Preempt(ctx)

	//续约
	ticker := time.NewTicker(s.refreshInterval)
	safe.Go(s.logger, func() {
		for range ticker.C {
			s.refresh(job.ID)
		}
	})

	//抢占到任务之后,需要考虑释放
	job.CancelFunc = func() error {
		//在这里释放掉
		ticker.Stop()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		return s.jobRepo.Release(ctx, job.ID, job.Version)
	}

	return job, err
}

func (s *CronJobService) ResetNextTime(ctx context.Context, job domain.Job) error {
	next := job.NextTime()
	if next.IsZero() {
		//没有下一次了
		return s.jobRepo.Stop(ctx, job.ID)
	}
	return s.jobRepo.UpdateNextTime(ctx, job.ID, next)
}

// refresh 续约
func (s *CronJobService) refresh(id int64) {
	//续约失败的逻辑: 处于running状态,但是更新时间在三分钟之前
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := s.jobRepo.UpdateUpdateTime(ctx, id)
	if err != nil {
		s.logger.Error("续约失败", logger.Int64("id", id), logger.Error(err))
	}
}
