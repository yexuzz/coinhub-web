package service

import (
	"context"
	"errors"
	"github.com/ecodeclub/ekit/queue"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/ekit/slice"
)

type RankingService interface {
	TopN(ctx context.Context) ([]domain.Post, error)
}

type BatchRankingService struct {
	postSvc   PostService
	intrSvc   InteractiveService
	batchSize int64
	n         int
	scoreFunc func(t int64, likeCnt int64) float64
}

func NewBatchRankingService(postSvc PostService, intrSvc InteractiveService) RankingService {
	return &BatchRankingService{
		postSvc:   postSvc,
		intrSvc:   intrSvc,
		batchSize: 100,
		n:         100,
		scoreFunc: func(t int64, likeCnt int64) float64 {
			//return float64(likeCnt-1) / math.Pow(float64(likeCnt+2), 1.5)
			return float64(likeCnt)
		},
	}
}

func (svc *BatchRankingService) TopN(ctx context.Context) ([]domain.Post, error) {
	var offset int64

	type Score struct {
		post  domain.Post
		score float64
	}

	topN := queue.NewConcurrentPriorityQueue[Score](svc.n,
		func(src Score, dst Score) int {
			if src.score > dst.score {
				return 1
			} else if src.score == dst.score {
				return 0
			} else {
				return -1
			}
		})

	for {
		//获取一批帖子
		posts, err := svc.postSvc.PostList(ctx, offset, svc.batchSize)
		if err != nil {
			return nil, err
		}

		ids := slice.Map(posts, func(idx int, src domain.Post) int64 {
			return src.ID
		})
		//获取对应的点赞信息
		intrMap, err := svc.intrSvc.GetInteractiveByBizIDs(ctx, "post", ids)
		if err != nil {
			return nil, err
		}

		for _, post := range posts {
			score := svc.scoreFunc(post.UpdateTime, intrMap[post.ID].LikeCount)

			err = topN.Enqueue(Score{
				post:  post,
				score: score,
			})

			//topN满了
			if errors.Is(err, queue.ErrOutOfCapacity) {
				val, _ := topN.Dequeue()
				if val.score < score {
					err = topN.Enqueue(Score{
						post:  post,
						score: score,
					})
				} else {
					_ = topN.Enqueue(val)
				}
			}
		}

		if int64(len(posts)) < svc.batchSize {
			break
		}

		offset += int64(len(posts))
	}

	res := make([]domain.Post, svc.n)
	for i := svc.n - 1; i >= 0; i-- {
		val, err := topN.Dequeue()
		if err != nil {
			break
		}
		res[i] = val.post
	}
	return res, nil
}
