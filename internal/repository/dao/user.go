package dao

import (
	"context"
	"errors"
	"github.com/yexuzz/coinhub-web/pkg/ekit/db/mysql"

	"github.com/yexuzz/coinhub-web/internal/model"
	"gorm.io/gorm"
	"time"
)

var (
	ErrUserDuplicate = errors.New("用户邮箱或者手机号冲突")
	ErrUserNotFount  = errors.New("用户不存在")
)

type UserDao interface {
	InsertUser(ctx context.Context, user model.User) (model.User, error)

	UpdateUserByUserID(ctx context.Context, user model.User) error

	FindUserByPhone(ctx context.Context, phone string) (model.User, error)
	FindUserByUserID(ctx context.Context, userID string) (model.User, error)
}

type GormUserDao struct {
	db *gorm.DB
}

func NewUserDao(db *gorm.DB) UserDao {
	return &GormUserDao{
		db: db,
	}
}

// InsertUser 创建用户
func (d *GormUserDao) InsertUser(ctx context.Context, user model.User) (model.User, error) {
	now := time.Now().UnixMilli()
	user.CreateTime = now
	user.UpdateTime = now

	err := d.db.WithContext(ctx).Create(&user).Error
	if err != nil {
		if mysql.IsUniqueIndexDuplicate(err) {
			return model.User{}, ErrUserDuplicate
		}
	}
	return user, err
}

// UpdateUserByUserID 根据用户ID更新用户
func (d *GormUserDao) UpdateUserByUserID(ctx context.Context, user model.User) error {
	return d.db.WithContext(ctx).Where("user_id = ?", user.UserID).Updates(&user).Error
}

// FindUserByPhone 根据手机号码获取用户
func (d *GormUserDao) FindUserByPhone(ctx context.Context, phone string) (model.User, error) {
	var res model.User
	err := d.db.WithContext(ctx).Where("phone = ?", phone).First(&res).Error
	if mysql.IsGormRecordNotFound(err) {
		return model.User{}, ErrUserNotFount
	}
	return res, err
}

// FindUserByUserID 根据用户ID获取用户
func (d *GormUserDao) FindUserByUserID(ctx context.Context, userID string) (model.User, error) {
	var res model.User
	err := d.db.WithContext(ctx).Where("user_id = ?", userID).First(&res).Error
	if mysql.IsGormRecordNotFound(err) {
		return model.User{}, ErrUserNotFount
	}
	return res, err
}
