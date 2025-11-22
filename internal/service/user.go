package service

import (
	"context"
	"errors"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/repository"
)

var (
	ErrUserDuplicate         = repository.ErrUserDuplicate
	ErrUserNotFound          = repository.ErrUserNotFount
	ErrInvalidUserOrPassword = errors.New("手机号码或者密码不正确")
)

type UserService interface {
	PwdLogin(ctx context.Context, u domain.User) (domain.User, error)
	CreateUser(ctx context.Context, user domain.User) error
	GetUserInfo(ctx context.Context, userID string) (domain.User, error)
	GetOrCreate(ctx context.Context, phone string) (domain.User, error)
	ChangeUserInfo(ctx context.Context, user domain.User) error
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// CreateUser 创建用户
func (s *userService) CreateUser(ctx context.Context, user domain.User) error {
	_, err := s.userRepo.CreateUser(ctx, user)
	return err
}

// PwdLogin 密码登录
func (s *userService) PwdLogin(ctx context.Context, u domain.User) (domain.User, error) {
	user, err := s.userRepo.GetUserByPhone(ctx, u.Phone)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return domain.User{}, ErrInvalidUserOrPassword
		}
		return domain.User{}, err
	}
	//密码校验
	if err = user.CheckPwd(u.Password); err != nil {
		return domain.User{}, ErrInvalidUserOrPassword
	}
	return user, nil
}

// GetUserInfo 获取用户信息
func (s *userService) GetUserInfo(ctx context.Context, userID string) (domain.User, error) {
	return s.userRepo.GetUserByUserID(ctx, userID)
}

// ChangeUserInfo 更改用户信息
func (s *userService) ChangeUserInfo(ctx context.Context, user domain.User) error {
	return s.userRepo.UpdateUserByUserID(ctx, user)
}

// GetOrCreate 获取或创建用户
func (s *userService) GetOrCreate(ctx context.Context, phone string) (domain.User, error) {
	user, err := s.userRepo.GetUserByPhone(ctx, phone)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFount) {
			user := domain.User{
				Phone: phone,
			}
			user.SetDefaultValue()
			return s.userRepo.CreateUser(ctx, user)
		}
	}
	return user, err
}
