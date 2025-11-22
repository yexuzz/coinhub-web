package repository

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/internal/repository/cache"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	"github.com/yexuzz/coinhub-web/internal/repository/dao/post"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"github.com/yexuzz/ekit/slice"
)

type PostRepository interface {
	CreatePost(ctx context.Context, post domain.Post) (domain.Post, error)
	UpdatePostByIDAndUserID(ctx context.Context, post domain.Post) error
	GetPostByID(ctx context.Context, id int64) (domain.Post, error)
	GetAuthorPostList(ctx context.Context, input input.AuthorPostListReq) ([]domain.Post, int64, error)
}

type CachedPostRepository struct {
	userRepo  UserRepository
	postDao   post.PostDao
	postCache cache.PostCache
	logger    logger.Logger
}

func NewCachedPostRepository(userRepo UserRepository, postDao post.PostDao, userDao dao.UserDao, postCache cache.PostCache, logger logger.Logger) PostRepository {
	return &CachedPostRepository{
		userRepo:  userRepo,
		postDao:   postDao,
		postCache: postCache,
		logger:    logger,
	}
}

//func (r *CachedPostRepository) TransactionDemo(ctx context.Context) error {
//	return r.postDao.TransactionDemo(ctx, func(txDao post.PostDao) error {
//		txDao.UpdatePostByIDAndUserID(ctx)
//	})
//}

// CreatePost 创建帖子
func (r *CachedPostRepository) CreatePost(ctx context.Context, post domain.Post) (domain.Post, error) {
	created, err := r.postDao.InsertPost(ctx, r.toEntity(post))
	return r.toDomain(created), err
}

// UpdatePostByIDAndUserID 根据用户id和帖子id修改帖子
func (r *CachedPostRepository) UpdatePostByIDAndUserID(ctx context.Context, post domain.Post) error {
	return r.postDao.UpdatePostByIDAndUserID(ctx, r.toEntity(post))
}

// GetPostByID 根据帖子id获取帖子
func (r *CachedPostRepository) GetPostByID(ctx context.Context, id int64) (domain.Post, error) {
	res, err := r.postCache.GetPost(ctx, id)
	if err == nil {
		return res, nil
	}

	if !errors.Is(err, redis.Nil) {
		r.logger.Error("从缓存获取帖子失败", logger.Int64("id", id), logger.Error(err))
	}

	daoPost, err := r.postDao.FindPostByID(ctx, id)
	if err == nil {
		res = r.toDomain(daoPost)
		err = r.postCache.SetPost(ctx, res)
		if err != nil {
			r.logger.Error("回写帖子详情到缓存失败", logger.Int64("id", id), logger.Error(err))
		}
		return res, nil
	}
	return domain.Post{}, err
}

// GetAuthorPostList 获取作者帖子列表
func (r *CachedPostRepository) GetAuthorPostList(ctx context.Context, input input.AuthorPostListReq) ([]domain.Post, int64, error) {
	if input.Page == 1 {
		res, err := r.postCache.GetAuthorFirstPagePostList(ctx, input.AuthorID)
		if err == nil {
			count, err := r.postCache.GetPostCount(ctx)
			if err == nil {
				return res, count, nil
			}
		}
		r.logger.Error("从缓存获取帖子列表失败", logger.Error(err), logger.String("authorId", input.AuthorID))
	}

	daoPosts, count, err := r.postDao.FindPostList(ctx, input)
	if err == nil {
		res := slice.Map(daoPosts, func(idx int, src model.Post) domain.Post {
			return r.toDomain(src)
		})
		//回写帖子列表缓存
		err = r.postCache.SetAuthorFirstPagePostList(ctx, input.AuthorID, res)
		if err != nil {
			r.logger.Error("设置首页帖子列表缓存失败", logger.Error(err), logger.String("authorId", input.AuthorID))
		}
		//回写帖子总数
		err = r.postCache.SetPostCount(ctx, count)
		if err != nil {
			r.logger.Error("设置帖子总数失败", logger.Error(err))
		}
		return res, count, nil
	}
	return nil, 0, err
}

func (r *CachedPostRepository) toEntity(src domain.Post) model.Post {
	return model.Post{
		ID:         src.ID,
		AuthorID:   src.Author.UserID,
		Title:      src.Title,
		Content:    src.Content,
		Media:      src.Media,
		CategoryID: src.CategoryID,
		Type:       src.Type,
		Pinned:     src.Pinned,
		IsPrivate:  src.IsPrivate,
		Status:     src.Status.String(),
		//CreateTime: src.CreateTime,
		//UpdateTime: src.UpdateTime,
	}
}

func (r *CachedPostRepository) toDomain(src model.Post) domain.Post {
	return domain.Post{
		ID: src.ID,
		Author: domain.User{
			UserID: src.AuthorID,
		},
		Title:      src.Title,
		Content:    src.Content,
		Media:      src.Media,
		CategoryID: src.CategoryID,
		Type:       src.Type,
		Pinned:     src.Pinned,
		IsPrivate:  src.IsPrivate,
		Status:     domain.PostStatus(src.Status),
		CreateTime: src.CreateTime,
		UpdateTime: src.UpdateTime,
	}
}
