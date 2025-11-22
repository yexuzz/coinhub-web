package post

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/model"
)

type PostDao interface {
	TransactionDemo(ctx context.Context, bizFunc func(txDao PostDao) error) error
	InsertPost(ctx context.Context, post model.Post) (model.Post, error)

	DeletePostByIDAndUserID(ctx context.Context, id int64, userID string) error

	UpdatePostByIDAndUserID(ctx context.Context, post model.Post) error

	FindPostByID(ctx context.Context, id int64) (model.Post, error)
	FindPostList(ctx context.Context, input input.AuthorPostListReq) ([]model.Post, int64, error)
}
