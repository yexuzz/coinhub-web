package service

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/pkg/logger"

	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/errs"
	postEvent "github.com/yexuzz/coinhub-web/internal/events/post"
	"github.com/yexuzz/coinhub-web/internal/repository"
)

type PostService interface {
	SavePost(ctx context.Context, post domain.Post) error
	PublishPost(ctx context.Context, post domain.Post) error
	GetPostDetail(ctx context.Context, id int64, userID string) (domain.Post, error)
	AuthorPostList(ctx context.Context, input input.AuthorPostListReq) ([]domain.Post, int64, error)
	PostList(ctx context.Context, offset, limit int64) ([]domain.Post, error)
}

type postService struct {
	postRepo        repository.PostRepository
	userRepo        repository.UserRepository
	interactiveRepo repository.InteractiveRepository
	producer        postEvent.Producer
	logger          logger.Logger
}

func NewPostService(
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
	interactiveRepo repository.InteractiveRepository,
	producer postEvent.Producer,
) PostService {
	return &postService{
		postRepo:        postRepo,
		userRepo:        userRepo,
		interactiveRepo: interactiveRepo,
		producer:        producer,
	}
}

// SavePost 创建或修改帖子
func (s *postService) SavePost(ctx context.Context, post domain.Post) error {
	post.Status = domain.PostStatusUnPublished
	if post.ID < 0 {
		_, err := s.postRepo.CreatePost(ctx, post)
		return err
	}

	p, err := s.postRepo.GetPostByID(ctx, post.ID)
	if err != nil {
		return err
	}

	if p.Status != domain.PostStatusUnPublished {
		return errs.NewAppError(1, "已发布的帖子不允许修改")
	}

	return s.postRepo.UpdatePostByIDAndUserID(ctx, post)
}

// PublishPost 发布帖子
func (s *postService) PublishPost(ctx context.Context, post domain.Post) error {
	post.Status = domain.PostStatusPendingReview
	if post.ID < 0 {
		_, err := s.postRepo.CreatePost(ctx, post)
		if err != nil {
			return err
		}
	}
	return s.postRepo.UpdatePostByIDAndUserID(ctx, domain.Post{
		ID: post.ID,
		Author: domain.User{
			UserID: post.Author.UserID,
		},
		Status: post.Status,
	})

	//调用审核
}

// AuthorPostList 作者帖子列表
func (s *postService) AuthorPostList(ctx context.Context, input input.AuthorPostListReq) ([]domain.Post, int64, error) {
	return s.postRepo.GetAuthorPostList(ctx, input)
}

func (s *postService) GetPostDetail(ctx context.Context, id int64, userID string) (domain.Post, error) {
	post, err := s.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return domain.Post{}, err
	}

	user, err := s.userRepo.GetUserByUserID(ctx, post.Author.UserID)
	if err != nil {
		return domain.Post{}, err
	}
	post.Author = user

	if userID != post.Author.UserID {
		//发送阅读时间
		err = s.producer.ProducerReadEvent(ctx, postEvent.ReadEvent{
			UserID: userID,
			PostID: post.ID,
		})
		if err != nil {
			s.logger.Error("发送读者阅读帖子事件失败", logger.Int64("postId", post.ID), logger.String("userId", userID), logger.Error(err))
		}
	}

	return post, nil
}

func (s *postService) PostList(ctx context.Context, offset, limit int64) ([]domain.Post, error) {
	//TODO implement me
	panic("implement me")
}
