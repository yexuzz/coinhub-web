package repository

import (
	"context"
	"errors"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"github.com/yexuzz/ekit/slice"
	"gorm.io/gorm"

	"github.com/yexuzz/coinhub-web/internal/repository/cache"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
)

type InteractiveRepository interface {
	// IncrReadCount 增加阅读数
	IncrReadCount(ctx context.Context, biz string, bizID int64) error
	// BatchIncrReadCount 增加一批点赞数
	BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error
	// IncrLike 增加点赞数和记录点赞信息
	IncrLike(ctx context.Context, biz string, bizID int64, userID string) error
	// DecrLike 减少点赞数和删除点赞信息
	DecrLike(ctx context.Context, biz string, bizID int64, userID string) error
	// IncrCollect 增加收藏数和记录收藏信息
	IncrCollect(ctx context.Context, biz string, bizID int64, userID string) error
	// DecrCollect 减少收藏数和删除收藏信息
	DecrCollect(ctx context.Context, biz string, bizID int64, userID string) error
	// Liked 获取是否点赞
	Liked(ctx context.Context, biz string, bizID int64, userID string) (bool, error)
	// Collected 获取是否收藏
	Collected(ctx context.Context, biz string, bizID int64, userID string) (bool, error)
	// GetInteractiveByBizID 根据bizID获取交互信息
	GetInteractiveByBizID(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)
	// GetInteractivesByBizIDs 根据bizIDs获取交互信息
	GetInteractivesByBizIDs(ctx context.Context, biz string, bizIDs []int64) ([]domain.Interactive, error)
}

type CachedInteractiveRepository struct {
	interactiveDao   dao.InteractiveDao
	interactiveCache cache.InteractiveCache
	logger           logger.Logger
}

func NewCachedInteractiveRepository(
	interactiveDao dao.InteractiveDao,
	interactiveCache cache.InteractiveCache,
	logger logger.Logger,
) InteractiveRepository {
	return &CachedInteractiveRepository{
		interactiveDao:   interactiveDao,
		interactiveCache: interactiveCache,
		logger:           logger,
	}
}

func (repo *CachedInteractiveRepository) IncrReadCount(ctx context.Context, biz string, bizID int64) error {
	err := repo.interactiveDao.IncrReadCount(ctx, biz, bizID)
	if err != nil {
		return err
	}

	go func() {
		err = repo.interactiveCache.IncrReadCountIfPresent(ctx, biz, bizID)
		if err != nil {
			repo.logger.Error("缓存记录阅读数失败", logger.Error(err))
		}
	}()
	return nil
}

func (repo *CachedInteractiveRepository) BatchIncrReadCount(ctx context.Context, biz string, bizIDs []int64) error {
	return repo.interactiveDao.BatchIncrReadCount(ctx, biz, bizIDs)
}

func (repo *CachedInteractiveRepository) IncrLike(ctx context.Context, biz string, bizID int64, userID string) error {
	if err := repo.interactiveDao.InsertLike(ctx, model.Like{
		Biz:    biz,
		BizID:  bizID,
		UserID: userID,
		Status: domain.LikeStatusLiked.Int(),
	}); err != nil {
		return err
	}
	return repo.interactiveCache.IncrLikeCountIfPresent(ctx, biz, bizID)
}

func (repo *CachedInteractiveRepository) DecrLike(ctx context.Context, biz string, bizID int64, userID string) error {
	if err := repo.interactiveDao.CancelLike(ctx, biz, bizID, userID); err != nil {
		return err
	}
	return repo.interactiveCache.DecrLikeCountIfPresent(ctx, biz, bizID)
}

func (repo *CachedInteractiveRepository) IncrCollect(ctx context.Context, biz string, bizID int64, userID string) error {
	if err := repo.interactiveDao.InsertCollect(ctx, model.Collect{
		Biz:    biz,
		BizID:  bizID,
		UserID: userID,
		Status: domain.CollectStatusCollected.Int(),
	}); err != nil {
		return err
	}
	return repo.interactiveCache.IncrCollectCountIfPresent(ctx, biz, bizID)
}

func (repo *CachedInteractiveRepository) DecrCollect(ctx context.Context, biz string, bizID int64, userID string) error {
	if err := repo.interactiveDao.CancelCollect(ctx, biz, bizID, userID); err != nil {
		return err
	}
	return repo.interactiveCache.DecrCollectCountIfPresent(ctx, biz, bizID)
}

func (repo *CachedInteractiveRepository) Liked(ctx context.Context, biz string, bizID int64, userID string) (bool, error) {
	like, err := repo.interactiveDao.FindLikeByBizIDAndUserID(ctx, biz, bizID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return like.Status == domain.LikeStatusLiked.Int(), nil
}

func (repo *CachedInteractiveRepository) Collected(ctx context.Context, biz string, bizID int64, userID string) (bool, error) {
	collect, err := repo.interactiveDao.FindCollectByBizIDAndUserID(ctx, biz, bizID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return collect.Status == domain.CollectStatusCollected.Int(), nil
}

func (repo *CachedInteractiveRepository) GetInteractiveByBizID(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	intr, err := repo.interactiveCache.GetInteractive(ctx, biz, bizID)
	if err == nil {
		return intr, nil
	}
	daoIntr, err := repo.interactiveDao.FindInteractiveByBizID(ctx, biz, bizID)
	if err != nil {
		return domain.Interactive{}, err
	}
	intr = repo.toIntrDomain(daoIntr)

	err = repo.interactiveCache.SetInteractive(ctx, intr)
	if err != nil {
		repo.logger.Error("回写interactive到缓存失败", logger.Error(err))
	}
	return intr, nil
}

func (repo *CachedInteractiveRepository) GetInteractivesByBizIDs(ctx context.Context, biz string, bizIDs []int64) ([]domain.Interactive, error) {
	intrs, err := repo.interactiveDao.FindInteractivesByBizIDs(ctx, biz, bizIDs)
	if err != nil {
		return nil, err
	}
	return slice.Map(intrs, func(idx int, src model.Interactive) domain.Interactive {
		return repo.toIntrDomain(src)
	}), nil
}

func (repo *CachedInteractiveRepository) toIntrEntity(intr domain.Interactive) model.Interactive {
	return model.Interactive{
		Biz:          intr.Biz,
		BizID:        intr.BizID,
		LikeCount:    intr.LikeCount,
		CollectCount: intr.CollectCount,
		ReadCount:    intr.ReadCount,
	}
}
func (repo *CachedInteractiveRepository) toIntrDomain(intr model.Interactive) domain.Interactive {
	return domain.Interactive{
		ID:           intr.ID,
		Biz:          intr.Biz,
		BizID:        intr.BizID,
		LikeCount:    intr.LikeCount,
		CollectCount: intr.CollectCount,
		ReadCount:    intr.ReadCount,
		CreateTime:   intr.CreateTime,
		UpdateTime:   intr.UpdateTime,
	}
}

func (repo *CachedInteractiveRepository) toLikeEntity(like domain.Like) model.Like {
	return model.Like{
		Biz:    like.Biz,
		BizID:  like.BizID,
		Status: like.Status.Int(),
	}
}
func (repo *CachedInteractiveRepository) toLikeDomain(like model.Like) domain.Like {
	return domain.Like{
		ID:         like.ID,
		Biz:        like.Biz,
		BizID:      like.BizID,
		Status:     domain.LikeStatus(like.Status),
		CreateTime: like.CreateTime,
		UpdateTime: like.UpdateTime,
	}
}

func (repo *CachedInteractiveRepository) toCollectEntity(collect domain.Collect) model.Collect {
	return model.Collect{
		Biz:    collect.Biz,
		BizID:  collect.BizID,
		Status: collect.Status.Int(),
	}
}
func (repo *CachedInteractiveRepository) toCollectDomain(collect model.Collect) domain.Collect {
	return domain.Collect{
		ID:         collect.ID,
		Biz:        collect.Biz,
		BizID:      collect.BizID,
		Status:     domain.CollectStatus(collect.Status),
		CreateTime: collect.CreateTime,
		UpdateTime: collect.UpdateTime,
	}
}
