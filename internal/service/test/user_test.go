package test

import (
	"context"
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/repository"
	repomocks "github.com/yexuzz/coinhub-web/internal/repository/mocks"
	"github.com/yexuzz/coinhub-web/internal/service"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
	"testing"
)

func Test_userService_PwdLogin(t *testing.T) {
	testCases := []struct {
		name string
		ctx  context.Context
		user domain.User
		mock func(ctrl *gomock.Controller) repository.UserRepository

		wantUser domain.User
		wantErr  error
	}{
		{
			name: "登录成功",
			ctx:  context.Background(),
			user: domain.User{
				Phone:    "18860313695",
				Password: "abc123",
			},
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				repo := repomocks.NewMockUserRepository(ctrl)
				repo.EXPECT().GetUserByPhone(context.Background(), "18860313695").Return(domain.User{
					Phone:    "18860313695",
					Password: "$2a$10$zv2yRM23nAd41MLwNf2l6ug90wdSZzYsLyxjI1vdWj/jhUDpNXxDm",
				}, nil)
				return repo
			},

			wantErr: nil,
			wantUser: domain.User{
				Phone:    "18860313695",
				Password: "$2a$10$zv2yRM23nAd41MLwNf2l6ug90wdSZzYsLyxjI1vdWj/jhUDpNXxDm",
			},
		},
		{
			name: "用户不存在",
			ctx:  context.Background(),
			user: domain.User{
				Phone:    "18860313695",
				Password: "abc123",
			},
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				repo := repomocks.NewMockUserRepository(ctrl)
				repo.EXPECT().GetUserByPhone(context.Background(), "18860313695").Return(domain.User{}, repository.ErrUserNotFount)
				return repo
			},

			wantErr:  service.ErrInvalidUserOrPassword,
			wantUser: domain.User{},
		},
		{
			name: "系统错误",
			ctx:  context.Background(),
			user: domain.User{
				Phone:    "18860313695",
				Password: "abc123",
			},
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				repo := repomocks.NewMockUserRepository(ctrl)
				repo.EXPECT().GetUserByPhone(context.Background(), "18860313695").Return(domain.User{}, errors.New("系统错误"))
				return repo
			},

			wantErr:  errors.New("系统错误"),
			wantUser: domain.User{},
		},
		{
			name: "密码错误",
			ctx:  context.Background(),
			user: domain.User{
				Phone:    "18860313695",
				Password: "abc1234",
			},
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				repo := repomocks.NewMockUserRepository(ctrl)
				repo.EXPECT().GetUserByPhone(context.Background(), "18860313695").Return(domain.User{
					Phone:    "18860313695",
					Password: "$2a$10$zv2yRM23nAd41MLwNf2l6ug90wdSZzYsLyxjI1vdWj/jhUDpNXxDm",
				}, nil)
				return repo
			},

			wantErr:  service.ErrInvalidUserOrPassword,
			wantUser: domain.User{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc := service.NewUserService(tc.mock(ctrl))
			u, err := svc.PwdLogin(tc.ctx, tc.user)
			assert.Equal(t, tc.wantErr, err)
			assert.Equal(t, tc.wantUser, u)
		})
	}
}

func TestEncrypted(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("abc123"), bcrypt.DefaultCost)
	require.NoError(t, err)
	t.Log(string(hash))
}
