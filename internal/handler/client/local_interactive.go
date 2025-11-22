package client

import (
	"context"
	intrv1 "github.com/yexuzz/coinhub-api/proto/gen/interactive/v1"
	"github.com/yexuzz/coinhub-web/internal/service"
	"google.golang.org/grpc"
)

// InteractiveServiceAdapter 将本地实现伪装成grpc客户端
type InteractiveServiceAdapter struct {
	svc service.InteractiveService
}

func (s *InteractiveServiceAdapter) IncrReadCnt(ctx context.Context, in *intrv1.IncrReadCntRequest, opts ...grpc.CallOption) (*intrv1.IncrReadCntResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (s *InteractiveServiceAdapter) Like(ctx context.Context, in *intrv1.LikeRequest, opts ...grpc.CallOption) (*intrv1.LikeResponse, error) {
	err := s.svc.Like(ctx, in.GetBiz(), in.GetBizId(), in.GetUserId())
	return &intrv1.LikeResponse{}, err
}

func (s *InteractiveServiceAdapter) CancelLike(ctx context.Context, in *intrv1.CancelLikeRequest, opts ...grpc.CallOption) (*intrv1.CancelLikeResponse, error) {
	err := s.svc.CancelLike(ctx, in.GetBiz(), in.GetBizId(), in.GetUserId())
	return &intrv1.CancelLikeResponse{}, err
}

func (s *InteractiveServiceAdapter) Collect(ctx context.Context, in *intrv1.CollectRequest, opts ...grpc.CallOption) (*intrv1.CollectResponse, error) {
	err := s.svc.Like(ctx, in.GetBiz(), in.GetBizId(), in.GetUserId())
	return &intrv1.CollectResponse{}, err
}

func (s *InteractiveServiceAdapter) GetInteractive(ctx context.Context, in *intrv1.GetInteractiveRequest, opts ...grpc.CallOption) (*intrv1.GetInteractiveResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (s *InteractiveServiceAdapter) GetInteractiveByIDs(ctx context.Context, in *intrv1.GetInteractiveByIDsRequest, opts ...grpc.CallOption) (*intrv1.GetInteractiveByIDsResponse, error) {
	//TODO implement me
	panic("implement me")
}

func NewInteractiveServiceAdapter(svc service.InteractiveService) *InteractiveServiceAdapter {
	return &InteractiveServiceAdapter{
		svc: svc,
	}
}

func (s *InteractiveServiceAdapter) mustEmbedUnimplementedInteractiveServiceServer() {
	//TODO implement me
	panic("implement me")
}
