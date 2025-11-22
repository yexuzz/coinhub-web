package test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/service"
	svcmocks "github.com/yexuzz/coinhub-web/internal/service/mocks"
	"go.uber.org/mock/gomock"
	"testing"
	"time"
)

func TestBatchRankingService_TopN(t *testing.T) {
	now := time.Now().UnixMilli()
	testCases := []struct {
		name      string
		mock      func(ctrl *gomock.Controller) (service.PostService, service.InteractiveService)
		wantErr   error
		wantPosts []domain.Post
	}{
		{
			name: "计算成功",
			mock: func(ctrl *gomock.Controller) (service.PostService, service.InteractiveService) {
				posSvc := svcmocks.NewMockPostService(ctrl)
				posSvc.EXPECT().PostList(gomock.Any(), int64(0), int64(3)).
					Return([]domain.Post{
						{ID: 1, UpdateTime: now, CreateTime: now},
						{ID: 2, UpdateTime: now, CreateTime: now},
						{ID: 3, UpdateTime: now, CreateTime: now},
					}, nil)

				intrSvc := svcmocks.NewMockInteractiveService(ctrl)
				intrSvc.EXPECT().GetInteractiveByIDs(gomock.Any(), "post", []int64{1, 2, 3}).
					Return(map[int64]domain.Interactive{
						1: {BizID: 1, LikeCount: 1},
						2: {BizID: 2, LikeCount: 2},
						3: {BizID: 3, LikeCount: 3},
					}, nil)

				posSvc.EXPECT().PostList(gomock.Any(), int64(3), int64(3)).Return([]domain.Post{}, nil)
				intrSvc.EXPECT().GetInteractiveByIDs(gomock.Any(), "post", []int64{}).Return(map[int64]domain.Interactive{}, nil)
				return posSvc, intrSvc
			},
			wantErr: nil,
			wantPosts: []domain.Post{
				{ID: 3, UpdateTime: now, CreateTime: now},
				{ID: 2, UpdateTime: now, CreateTime: now},
				{ID: 1, UpdateTime: now, CreateTime: now},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			postSvc, intrSvc := tc.mock(ctrl)
			svc := service.NewBatchRankingService(postSvc, intrSvc)
			posts, err := svc.TopN(context.Background())
			assert.Equal(t, tc.wantErr, err)
			assert.Equal(t, tc.wantPosts, posts)
		})
	}
}
