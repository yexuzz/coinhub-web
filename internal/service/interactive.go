package service

import (
	"context"
	"github.com/ecodeclub/ekit/slice"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/repository"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type InteractiveService interface {
	// IncrReadCount 增加阅读计数
	IncrReadCount(ctx context.Context, biz string, bizID int64) error

	// Like 点赞
	Like(ctx context.Context, biz string, bizID int64, userID string) error
	// CancelLike 取消点赞
	CancelLike(ctx context.Context, biz string, bizId int64, userID string) error

	// Collect 收藏
	Collect(ctx context.Context, biz string, bizID int64, userID string) error
	// CancelCollect 取消收藏
	CancelCollect(ctx context.Context, biz string, bizID int64, userID string) error

	GetInteractiveByBizID(ctx context.Context, biz string, bizID int64, userID string) (domain.Interactive, error)
	GetInteractiveByBizIDs(ctx context.Context, biz string, ids []int64) (map[int64]domain.Interactive, error)
}
type interactiveService struct {
	interactiveRepo repository.InteractiveRepository
	logger          logger.Logger
}

func NewInteractiveService(interactiveRepo repository.InteractiveRepository, logger logger.Logger) InteractiveService {
	return &interactiveService{
		interactiveRepo: interactiveRepo,
		logger:          logger,
	}
}

func (svc *interactiveService) IncrReadCount(ctx context.Context, biz string, bizID int64) error {
	return svc.interactiveRepo.IncrReadCount(ctx, biz, bizID)
}

func (svc *interactiveService) Like(ctx context.Context, biz string, bizID int64, userID string) error {
	return svc.interactiveRepo.IncrLike(ctx, biz, bizID, userID)
}

func (svc *interactiveService) CancelLike(ctx context.Context, biz string, bizId int64, userID string) error {
	return svc.interactiveRepo.DecrLike(ctx, biz, bizId, userID)
}

func (svc *interactiveService) Collect(ctx context.Context, biz string, bizID int64, userID string) error {
	return svc.interactiveRepo.IncrCollect(ctx, biz, bizID, userID)
}

func (svc *interactiveService) CancelCollect(ctx context.Context, biz string, bizID int64, userID string) error {
	return svc.interactiveRepo.DecrCollect(ctx, biz, bizID, userID)
}

func (svc *interactiveService) GetInteractiveByBizID(ctx context.Context, biz string, bizID int64, userID string) (domain.Interactive, error) {
	intr, err := svc.interactiveRepo.GetInteractiveByBizID(ctx, biz, bizID)
	if err != nil {
		return domain.Interactive{}, err
	}
	var eg errgroup.Group
	eg.Go(func() error {
		intr.Liked, err = svc.interactiveRepo.Liked(ctx, biz, bizID, userID)
		return err
	})
	eg.Go(func() error {
		intr.Collected, err = svc.interactiveRepo.Collected(ctx, biz, bizID, userID)
		return err
	})
	err = eg.Wait()
	if err != nil {
		svc.logger.Error("获取交互信息 用户是否点赞是否收藏失败",
			logger.String("biz", biz),
			logger.Int64("bizId", bizID),
			logger.String("userId", userID),
			logger.Error(err))
	}
	return intr, nil
}

func (svc *interactiveService) GetInteractiveByBizIDs(ctx context.Context, biz string, bizIDs []int64) (map[int64]domain.Interactive, error) {
	intrs, err := svc.interactiveRepo.GetInteractivesByBizIDs(ctx, biz, bizIDs)
	if err != nil {
		return nil, err
	}
	return slice.ToMap(intrs, func(element domain.Interactive) int64 {
		return element.BizID
	}), nil
}
