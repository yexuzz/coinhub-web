package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/dto/vo"
	"github.com/yexuzz/coinhub-web/internal/errs"
	"github.com/yexuzz/coinhub-web/internal/service"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
	"github.com/yexuzz/ekit/slice"
	"github.com/yexuzz/gokitx-core/logger"
)

type PostHandler struct {
	postSvc        service.PostService
	interactiveSvc service.InteractiveService
	logger         logger.Logger
}

func NewPostHandler(postSvc service.PostService, interactiveSvc service.InteractiveService, l logger.Logger) *PostHandler {
	return &PostHandler{
		postSvc:        postSvc,
		interactiveSvc: interactiveSvc,
		logger:         l.WithFields(logger.String("handler", "post")),
	}
}

func (h *PostHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/post")
	g.POST("/edit", ginx.WrapBodyAndClaims[input.EditPostReq](h.EditPost))
	g.POST("/publish", ginx.WrapBodyAndClaims[input.PublishPostReq](h.PublishPost))
	g.POST("/detail", ginx.WrapBodyAndClaims[input.PostDetailReq](h.PostDetail))
	g.POST("/like", ginx.WrapBodyAndClaims[input.LikeReq](h.Like))
	g.POST("/collect", ginx.WrapBodyAndClaims[input.CollectReq](h.Collect))
}

// EditPost 修改或者创建帖子
func (h *PostHandler) EditPost(ctx *gin.Context, in input.EditPostReq, uc ginx.UserClaims) (ginx.Result, error) {

	post := domain.Post{
		ID:      in.ID,
		Title:   in.Title,
		Content: in.Content,
		Author: domain.User{
			UserID: uc.UserID,
		},
	}

	err := h.postSvc.SavePost(ctx, post)
	if err != nil {
		if errors.Is(err, errs.ErrPostAlreadyPublished) {
			return ginx.Result{Code: errs.PostInternalServerError, Message: err.Error()}, nil
		}
		h.logger.Error(ctx, "编辑帖子失败",
			logger.String("func", "EditPost"),
			logger.Any("input", in),
			logger.Error(err))
		return errs.PostInternalServerErrorResult, nil
	}
	return errs.SuccessResult, nil
}

// PublishPost 发布帖子
func (h *PostHandler) PublishPost(ctx *gin.Context, input input.PublishPostReq, uc ginx.UserClaims) (ginx.Result, error) {
	err := h.postSvc.PublishPost(ctx, domain.Post{
		ID:      input.ID,
		Title:   input.Title,
		Content: input.Content,
		Author: domain.User{
			UserID: uc.UserID,
		},
	})
	if err != nil {
		h.logger.Error(ctx, "发布帖子失败", logger.Any("input", input), logger.Error(err))
	}

	return errs.SuccessResult, nil
}

// AuthorPostList 获取帖子列表
func (h *PostHandler) AuthorPostList(ctx *gin.Context, input input.AuthorPostListReq, uc ginx.UserClaims) (ginx.Result, error) {
	if input.Status != uc.UserID {
		input.Status = domain.PostStatusPublished.String()
	}
	posts, total, err := h.postSvc.AuthorPostList(ctx, input)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return errs.NewResult(appErr.Code, appErr.Message), nil
		}
		h.logger.Error(ctx, "获取帖子列表失败", logger.Error(err))
		return errs.PostInternalServerErrorResult, err
	}

	var res vo.AuthorPostListResponse
	res.Page = input.Page
	res.Size = input.Size
	res.Total = total
	res.List = slice.Map(posts, func(idx int, src domain.Post) vo.PostVo {
		return vo.PostVo{
			ID:      src.ID,
			Title:   src.Title,
			Content: src.Content,
		}
	})

	return errs.SuccessResult.WithData(res), err
}

// PostDetail 获取帖子详情
func (h *PostHandler) PostDetail(ctx *gin.Context, input input.PostDetailReq, uc ginx.UserClaims) (ginx.Result, error) {
	post, err := h.postSvc.GetPostDetail(ctx, input.ID, uc.UserID)
	if err != nil {
		return errs.PostInternalServerErrorResult, err
	}

	intr, err := h.interactiveSvc.GetInteractiveByBizID(ctx, "post", input.ID, uc.UserID)
	if err != nil {
		return errs.PostInternalServerErrorResult, err
	}

	postVo := vo.PostVo{
		ID:      post.ID,
		Title:   post.Title,
		Content: post.Content,
		Author:  vo.DomainToUserVo(post.Author),
		Intr: vo.IntrVo{
			LikeCount:    intr.LikeCount,
			ReadCount:    intr.ReadCount,
			CollectCount: intr.CollectCount,
			Liked:        intr.Liked,
			Collected:    intr.Collected,
		},
	}
	return errs.SuccessResult.WithData(postVo), err
}

// Like 点赞和取消点赞都是这个接口
func (h *PostHandler) Like(ctx *gin.Context, input input.LikeReq, uc ginx.UserClaims) (ginx.Result, error) {
	var err error
	if input.DoLike {
		err = h.interactiveSvc.Collect(ctx, input.Biz, input.BizID, uc.UserID)
	} else {
		err = h.interactiveSvc.CancelCollect(ctx, input.Biz, input.BizID, uc.UserID)
	}
	if err != nil {
		return errs.PostInternalServerErrorResult, err
	}
	return errs.SuccessResult, nil
}

// Collect 收藏和取消收藏都是这个接口
func (h *PostHandler) Collect(ctx *gin.Context, input input.CollectReq, uc ginx.UserClaims) (ginx.Result, error) {
	var err error
	if input.DoCollect {
		err = h.interactiveSvc.Collect(ctx, input.Biz, input.BizID, uc.UserID)
	} else {
		err = h.interactiveSvc.CancelCollect(ctx, input.Biz, input.BizID, uc.UserID)
	}
	if err != nil {
		return errs.PostInternalServerErrorResult, err
	}
	return errs.SuccessResult, nil
}
