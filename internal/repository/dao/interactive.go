package dao

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type InteractiveDao interface {
	//IncrReadCount 增加阅读计数
	IncrReadCount(ctx context.Context, biz string, bizID int64) error
	//BatchIncrReadCount 插入一批点赞数
	BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error
	//InsertLike 插入点赞信息并增加点赞数
	InsertLike(ctx context.Context, like model.Like) error
	//CancelLike 取消点赞信息并减少点赞数
	CancelLike(ctx context.Context, biz string, bizID int64, userID string) error
	// FindLikeByBizIDAndUserID 获取点赞信息
	FindLikeByBizIDAndUserID(ctx context.Context, biz string, bizID int64, userID string) (model.Like, error)
	// InsertCollect 插入收藏信息并增加收藏数
	InsertCollect(ctx context.Context, collect model.Collect) error
	// CancelCollect 取消收藏信息并减少收藏数
	CancelCollect(ctx context.Context, biz string, bizID int64, userID string) error
	// FindCollectByBizIDAndUserID 获取收藏信息
	FindCollectByBizIDAndUserID(ctx context.Context, biz string, bizID int64, userID string) (model.Collect, error)

	FindInteractiveByBizID(ctx context.Context, biz string, bizID int64) (model.Interactive, error)
	FindInteractivesByBizIDs(ctx context.Context, biz string, bizIDs []int64) ([]model.Interactive, error)
}

type GormInteractiveDao struct {
	db     *gorm.DB
	logger logger.Logger
}

func NewGormInteractiveDao(db *gorm.DB, logger logger.Logger) InteractiveDao {
	return &GormInteractiveDao{
		db:     db,
		logger: logger,
	}
}

func (dao *GormInteractiveDao) IncrReadCount(ctx context.Context, biz string, bizID int64) error {
	now := time.Now().UnixMilli()
	return dao.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]any{
			"read_count":  gorm.Expr("read_count + 1"),
			"update_time": now,
		}),
	}).Create(&model.Interactive{
		Biz:       biz,
		BizID:     bizID,
		ReadCount: 1,
		BaseModel: model.BaseModel{
			CreateTime: now,
			UpdateTime: now,
		},
	}).Error
}

func (dao *GormInteractiveDao) BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txDao := NewGormInteractiveDao(tx, dao.logger)
		for i := range bizIDs {
			err := txDao.IncrReadCount(ctx, biz, bizIDs[i])
			if err != nil {
				dao.logger.Error("增加阅读数失败", logger.String("biz", biz), logger.Int64("bizId", bizIDs[i]), logger.Error(err))
			}
		}
		return nil
	})
}

func (dao *GormInteractiveDao) InsertLike(ctx context.Context, like model.Like) error {
	now := time.Now().UnixMilli()
	like.CreateTime = now
	like.UpdateTime = now
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"update_time": now,
				"status":      like.Status,
			}),
		}).Create(&like).Error
		if err != nil {
			return err
		}

		return tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"like_count":  gorm.Expr("like_count + 1"),
				"update_time": now,
			}),
		}).Create(&model.Interactive{
			Biz:       like.Biz,
			BizID:     like.BizID,
			ReadCount: 1,
			BaseModel: model.BaseModel{
				CreateTime: now,
				UpdateTime: now,
			},
		}).Error
	})
}

func (dao *GormInteractiveDao) CancelLike(ctx context.Context, biz string, bizID int64, userID string) error {
	now := time.Now().UnixMilli()
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		//取消点赞
		err := tx.Model(model.Like{}).Where("biz = ? and biz_id = ? and user_id = ?", biz, bizID, userID).Updates(&map[string]any{
			"update_time": now,
			"status":      domain.LikeStatusUnLiked,
		}).Error
		if err != nil {
			return err
		}
		//减少点赞数量
		return tx.Model(&model.Interactive{}).Where("biz = ? and biz_id = ?", biz, bizID).Updates(&map[string]any{
			"update_time": now,
			"like_count":  gorm.Expr("like_count - 1"),
		}).Error
	})
}

func (dao *GormInteractiveDao) FindLikeByBizIDAndUserID(ctx context.Context, biz string, bizID int64, userID string) (model.Like, error) {
	var res model.Like
	err := dao.db.WithContext(ctx).Where("biz = ? and biz_id = ? and user_id = ?", biz, bizID, userID).First(&res).Error
	return res, err
}

func (dao *GormInteractiveDao) InsertCollect(ctx context.Context, collect model.Collect) error {
	now := time.Now().UnixMilli()
	collect.CreateTime = now
	collect.UpdateTime = now
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"update_time": now,
				"status":      collect.Status,
			}),
		}).Create(&collect).Error
		if err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{
			DoUpdates: clause.Assignments(map[string]any{
				"collect_count": gorm.Expr("collect_count + 1"),
				"update_time":   now,
			}),
		}).Create(&model.Interactive{
			Biz:          collect.Biz,
			BizID:        collect.BizID,
			CollectCount: 1,
			BaseModel: model.BaseModel{
				CreateTime: now,
				UpdateTime: now,
			},
		}).Error
	})

}

func (dao *GormInteractiveDao) CancelCollect(ctx context.Context, biz string, bizID int64, userID string) error {
	now := time.Now().UnixMilli()
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		//取消收藏
		err := tx.Model(model.Collect{}).Where("biz = ? and biz_id = ? and user_id = ?", biz, bizID, userID).Updates(&map[string]any{
			"update_time": now,
			"status":      domain.CollectStatusUnCollected,
		}).Error
		if err != nil {
			return err
		}
		//减少点赞数量
		return tx.Model(&model.Interactive{}).Where("biz = ? and biz_id = ?", biz, bizID).Updates(&map[string]any{
			"update_time":   now,
			"collect_count": gorm.Expr("collect_count - 1"),
		}).Error
	})
}

func (dao *GormInteractiveDao) FindCollectByBizIDAndUserID(ctx context.Context, biz string, bizID int64, userID string) (model.Collect, error) {
	var res model.Collect
	err := dao.db.WithContext(ctx).Where("biz = ? and biz_id = ? and user_id = ?", biz, bizID, userID).First(&res).Error
	return res, err
}

func (dao *GormInteractiveDao) FindInteractiveByBizID(ctx context.Context, biz string, bizID int64) (model.Interactive, error) {
	var res model.Interactive
	err := dao.db.WithContext(ctx).Where("biz = ? and biz_id = ?", biz, bizID).First(&res).Error
	return res, err
}

func (dao *GormInteractiveDao) FindInteractivesByBizIDs(ctx context.Context, biz string, bizIDs []int64) ([]model.Interactive, error) {
	var res = make([]model.Interactive, 0)
	err := dao.db.WithContext(ctx).Where("biz = ? and biz_id in ?", biz, bizIDs).Find(&res).Error
	return res, err
}
