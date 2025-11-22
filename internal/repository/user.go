package repository

import (
	"context"
	"database/sql"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/internal/repository/cache"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"log"
)

var (
	ErrUserDuplicate = dao.ErrUserDuplicate
	ErrUserNotFount  = dao.ErrUserNotFount
)

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)

	UpdateUserByUserID(ctx context.Context, user domain.User) error

	GetUserByPhone(ctx context.Context, phone string) (domain.User, error)
	GetUserByUserID(ctx context.Context, userID string) (domain.User, error)
}

type CachedUserRepository struct {
	userDao   dao.UserDao
	userCache cache.UserCache
	logger    logger.Logger
}

func NewUserRepository(userDao dao.UserDao, userCache cache.UserCache, logger logger.Logger) UserRepository {
	return &CachedUserRepository{
		userDao:   userDao,
		userCache: userCache,
		logger:    logger,
	}
}

// CreateUser 创建用户
func (r *CachedUserRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	created, err := r.userDao.InsertUser(ctx, r.toEntity(user))
	if err != nil {
		return domain.User{}, err
	}
	return r.toDomain(created), nil
}

// UpdateUserByUserID 修改用户信息
func (r *CachedUserRepository) UpdateUserByUserID(ctx context.Context, user domain.User) error {
	//修改db用户
	err := r.userDao.UpdateUserByUserID(ctx, r.toEntity(user))
	if err == nil {
		//删除cache用户
		err = r.userCache.DeleteUser(ctx, user.UserID)
		if err != nil {
			r.logger.Warn("修改用户信息成功删除缓存失败", logger.Error(err))
		}
		return nil
	}
	return err
}

// GetUserByPhone 根据手机号码获取用户
func (r *CachedUserRepository) GetUserByPhone(ctx context.Context, phone string) (domain.User, error) {
	user, err := r.userDao.FindUserByPhone(ctx, phone)
	if err != nil {
		return domain.User{}, err
	}
	return r.toDomain(user), nil
}

// GetUserByUserID 根据用户ID获取用户
func (r *CachedUserRepository) GetUserByUserID(ctx context.Context, userID string) (domain.User, error) {
	//从缓存读取用户信息
	res, err := r.userCache.GetUser(ctx, userID)
	//读取成功直接返回
	if err == nil {
		return res, nil
	}
	//读取失败 查询db
	user, err := r.userDao.FindUserByUserID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}

	//回写缓存
	if err = r.userCache.SetUser(ctx, r.toDomain(user)); err != nil {
		log.Println("写入用户到缓存失败", err)
	}

	return r.toDomain(user), nil
}

func (r *CachedUserRepository) toEntity(u domain.User) model.User {
	return model.User{
		BaseModel: model.BaseModel{
			ID:         u.ID,
			CreateTime: u.CreateTime,
			UpdateTime: u.UpdateTime,
		},
		UserID: u.UserID,
		Phone: sql.NullString{
			String: u.Phone,
			Valid:  u.Phone != "",
		},
		Email: sql.NullString{
			String: u.Email,
			Valid:  u.Email != "",
		},
		Password:       u.Password,
		Nickname:       u.Nickname,
		Avatar:         u.Avatar,
		Desc:           u.Desc,
		Age:            u.Age,
		Gender:         u.Gender,
		IsRealNameAuth: u.IsRealNameAuth,
		Status:         u.Status,
	}
}
func (r *CachedUserRepository) toDomain(u model.User) domain.User {
	return domain.User{
		ID:             u.ID,
		UserID:         u.UserID,
		Phone:          u.Phone.String,
		Email:          u.Email.String,
		Password:       u.Password,
		Nickname:       u.Nickname,
		Avatar:         u.Avatar,
		Desc:           u.Desc,
		Age:            u.Age,
		Gender:         u.Gender,
		IsRealNameAuth: u.IsRealNameAuth,
		Status:         u.Status,
	}
}
