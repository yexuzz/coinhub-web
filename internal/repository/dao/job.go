package dao

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/model"
	"gorm.io/gorm"
	"time"
)

type JobDao interface {
	Preempt(ctx context.Context) (model.Job, error)
	Release(ctx context.Context, id, version int64) error

	UpdateUpdateTime(ctx context.Context, id int64) error
	UpdateNextTime(ctx context.Context, id int64, nextTime time.Time) error
	Stop(ctx context.Context, id int64) error
}

type GormJobDao struct {
	db *gorm.DB
}

func (dao *GormJobDao) Preempt(ctx context.Context) (model.Job, error) {
	db := dao.db.WithContext(ctx)
	for {
		var job model.Job
		now := time.Now().UnixMilli()
		err := db.Where("status = ? and next_time <= ?", model.JobStatusWaiting, now).
			First(&job).Error
		if err != nil {
			return model.Job{}, err
		}

		res := db.Where("id = ? and version = ?", job.ID, job.Version).
			Model(&model.Job{}).
			Updates(map[string]any{
				"status":  model.JobStatusRunning,
				"now":     now,
				"version": job.Version + 1,
			})
		if res.Error != nil {
			return model.Job{}, res.Error
		}

		if res.RowsAffected == 0 {
			continue
		}
		return job, err
	}
}

func (dao *GormJobDao) Release(ctx context.Context, id, version int64) error {
	return dao.db.WithContext(ctx).Where("id = ? and version = ?", id, version).Updates(map[string]any{
		"status":      model.JobStatusWaiting,
		"update_time": time.Now().UnixMilli(),
	}).Error
}

func (dao *GormJobDao) UpdateUpdateTime(ctx context.Context, id int64) error {
	return dao.db.WithContext(ctx).Where("id = ?", id).Model(&model.Job{}).
		Updates(map[string]any{
			"update_time": time.Now().UnixMilli(),
		}).Error
}

func (dao *GormJobDao) UpdateNextTime(ctx context.Context, id int64, nextTime time.Time) error {
	return dao.db.WithContext(ctx).Where("id = ?", id).Model(&model.Job{}).
		Updates(map[string]any{
			"next_execute_time": time.Now().UnixMilli(),
		}).Error
}

func (dao *GormJobDao) Stop(ctx context.Context, id int64) error {
	return dao.db.WithContext(ctx).Where("id = ?", id).Model(&model.Job{}).
		Updates(map[string]any{
			"status":      model.JobStatusPaused,
			"update_time": time.Now().UnixMilli(),
		}).Error
}
