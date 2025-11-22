package post

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/errs"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/pkg/ekit/db/mysql"
	"gorm.io/gorm"
	"time"
)

type GormPostDao struct {
	db *gorm.DB
}

func NewGormPostDao(db *gorm.DB) PostDao {
	return &GormPostDao{
		db: db,
	}
}

func (dao *GormPostDao) TransactionDemo(ctx context.Context, bizFunc func(txDao PostDao) error) error {
	return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txDao := NewGormPostDao(tx)
		return bizFunc(txDao)
	})
}

// InsertPost 插入一条帖子
func (dao *GormPostDao) InsertPost(ctx context.Context, post model.Post) (model.Post, error) {
	now := time.Now().UnixMilli()
	post.CreateTime = now
	post.UpdateTime = now
	err := dao.db.WithContext(ctx).Create(&post).Error
	return post, err
}

// UpdatePostByIDAndUserID 根据主键id和用户id修改帖子
func (dao *GormPostDao) UpdatePostByIDAndUserID(ctx context.Context, post model.Post) error {
	now := time.Now().UnixMilli()
	post.UpdateTime = now
	return dao.db.WithContext(ctx).Where("id = ? and author_id = ?", post.ID, post.AuthorID).Updates(&post).Error
}

// DeletePostByIDAndUserID 删除一条帖子
func (dao *GormPostDao) DeletePostByIDAndUserID(ctx context.Context, id int64, userID string) error {
	return dao.db.WithContext(ctx).Where("id = ? and user_id = ?", id, userID).Delete(model.Post{}).Error
}

// FindPostByID 根据id获取帖子
func (dao *GormPostDao) FindPostByID(ctx context.Context, id int64) (model.Post, error) {
	var res model.Post
	err := dao.db.WithContext(ctx).Where("id = ?", id).First(&res).Error
	if mysql.IsGormRecordNotFound(err) {
		err = errs.ErrPostNotFound
	}
	return res, err
}

// FindPostList 获取作者帖子列表
func (dao *GormPostDao) FindPostList(ctx context.Context, input input.AuthorPostListReq) ([]model.Post, int64, error) {
	var (
		res   []model.Post
		count int64
	)

	db := dao.db.WithContext(ctx).Where("user_id = ?", input.AuthorID)
	if input.Status != "" {
		db = db.Where("status = ?", input.Status)
	}

	err := db.Order("create_time desc").
		Count(&count).
		Offset((input.Page - 1) * input.Size).
		Limit(input.Size).
		Find(&res).Error

	return res, count, err
}
