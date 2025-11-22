package test

import (
	"context"
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/internal/repository"
	"github.com/yexuzz/coinhub-web/internal/repository/cache"
	cachemocks "github.com/yexuzz/coinhub-web/internal/repository/cache/mocks"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	daomocks "github.com/yexuzz/coinhub-web/internal/repository/dao/mocks"
	"go.uber.org/mock/gomock"
	"testing"
)

func TestCachedUserRepository_GetUserByUserID(t *testing.T) {
	testCases := []struct {
		name string
		mock func(ctrl *gomock.Controller) (dao.UserDao, cache.UserCache)

		ctx    context.Context
		userID string

		wantUser domain.User
		wantErr  error
	}{
		{
			name: "缓存未命中，db查询成功，并且回写成功",
			mock: func(ctrl *gomock.Controller) (dao.UserDao, cache.UserCache) {
				c := cachemocks.NewMockUserCache(ctrl)
				c.EXPECT().Get(context.Background(), "111").Return(domain.User{}, cache.ErrKeyNotExist)

				d := daomocks.NewMockUserDao(ctrl)
				d.EXPECT().FindUserByUserID(context.Background(), "111").Return(model.User{UserID: "111"}, nil)

				c.EXPECT().Set(context.Background(), domain.User{UserID: "111"}).Return(nil)
				return d, c
			},
			ctx:    context.Background(),
			userID: "111",
			wantUser: domain.User{
				UserID: "111",
			},
			wantErr: nil,
		},
		{
			name: "缓存命中",
			mock: func(ctrl *gomock.Controller) (dao.UserDao, cache.UserCache) {
				c := cachemocks.NewMockUserCache(ctrl)
				c.EXPECT().Get(context.Background(), "111").Return(domain.User{UserID: "111"}, nil)

				d := daomocks.NewMockUserDao(ctrl)

				return d, c
			},
			ctx:    context.Background(),
			userID: "111",
			wantUser: domain.User{
				UserID: "111",
			},
			wantErr: nil,
		},
		{
			name: "查询缓存系统错误",
			mock: func(ctrl *gomock.Controller) (dao.UserDao, cache.UserCache) {
				c := cachemocks.NewMockUserCache(ctrl)
				c.EXPECT().Get(context.Background(), "111").Return(domain.User{}, errors.New("系统错误"))

				d := daomocks.NewMockUserDao(ctrl)
				d.EXPECT().FindUserByUserID(context.Background(), "111").Return(model.User{UserID: "111"}, nil)

				c.EXPECT().Set(context.Background(), domain.User{UserID: "111"}).Return(nil)
				return d, c
			},
			ctx:    context.Background(),
			userID: "111",
			wantUser: domain.User{
				UserID: "111",
			},
			wantErr: nil,
		},
		{
			name: "db查询错误",
			mock: func(ctrl *gomock.Controller) (dao.UserDao, cache.UserCache) {
				c := cachemocks.NewMockUserCache(ctrl)
				c.EXPECT().Get(context.Background(), "111").Return(domain.User{}, cache.ErrKeyNotExist)

				d := daomocks.NewMockUserDao(ctrl)
				d.EXPECT().FindUserByUserID(context.Background(), "111").Return(model.User{}, errors.New("系统错误"))

				return d, c
			},
			ctx:      context.Background(),
			userID:   "111",
			wantUser: domain.User{},
			wantErr:  errors.New("系统错误"),
		},
		{
			name: "db查询成功，回写失败",
			mock: func(ctrl *gomock.Controller) (dao.UserDao, cache.UserCache) {
				c := cachemocks.NewMockUserCache(ctrl)
				c.EXPECT().Get(context.Background(), "111").Return(domain.User{}, cache.ErrKeyNotExist)

				d := daomocks.NewMockUserDao(ctrl)
				d.EXPECT().FindUserByUserID(context.Background(), "111").Return(model.User{UserID: "111"}, nil)

				c.EXPECT().Set(context.Background(), domain.User{UserID: "111"}).Return(errors.New("err"))
				return d, c
			},
			ctx:    context.Background(),
			userID: "111",
			wantUser: domain.User{
				UserID: "111",
			},
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			ud, uc := tc.mock(ctrl)
			repo := repository.NewUserRepository(ud, uc)
			u, err := repo.GetUserByUserID(tc.ctx, tc.userID)
			assert.Equal(t, tc.wantErr, err)
			assert.Equal(t, tc.wantUser, u)
		})
	}
}
