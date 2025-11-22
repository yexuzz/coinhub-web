package repository

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	"time"
)

type JobRepository interface {
	Preempt(ctx context.Context) (domain.Job, error)
	Release(ctx context.Context, id, version int64) error
	UpdateUpdateTime(ctx context.Context, id int64) error
	UpdateNextTime(ctx context.Context, id int64, nextTime time.Time) error
	Stop(ctx context.Context, id int64) error
}

type PreemptCronJobRepository struct {
	jobDao dao.JobDao
}

func (repo *PreemptCronJobRepository) Preempt(ctx context.Context) (domain.Job, error) {
	job, err := repo.jobDao.Preempt(ctx)

	return repo.toDomain(job), err
}

func (repo *PreemptCronJobRepository) Release(ctx context.Context, id, version int64) error {
	return repo.jobDao.Release(ctx, id, version)
}

func (repo *PreemptCronJobRepository) UpdateUpdateTime(ctx context.Context, id int64) error {
	return repo.jobDao.UpdateUpdateTime(ctx, id)
}

func (repo *PreemptCronJobRepository) UpdateNextTime(ctx context.Context, id int64, nextTime time.Time) error {
	return repo.jobDao.UpdateNextTime(ctx, id, nextTime)
}

func (repo *PreemptCronJobRepository) Stop(ctx context.Context, id int64) error {
	return repo.jobDao.Stop(ctx, id)
}

func (repo *PreemptCronJobRepository) toEntity(job domain.Job) model.Job {
	return model.Job{}
}
func (repo *PreemptCronJobRepository) toDomain(job model.Job) domain.Job {
	return domain.Job{}
}
