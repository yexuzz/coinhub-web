package client

import (
	"context"
	"github.com/ecodeclub/ekit/syncx/atomicx"

	intrv1 "github.com/yexuzz/coinhub-api/proto/gen/interactive/v1"
	"google.golang.org/grpc"
	"math/rand"
)

type GreyScaleInteractiveServiceClient struct {
	remote intrv1.InteractiveServiceClient
	local  intrv1.InteractiveServiceClient
	//如何控制流量
	//随机数+阈值
	threshold *atomicx.Value[int32]
}

func NewGreyScaleInteractiveServiceClient(remote intrv1.InteractiveServiceClient, local intrv1.InteractiveServiceClient) *GreyScaleInteractiveServiceClient {
	return &GreyScaleInteractiveServiceClient{
		remote: remote,
		local:  local,
	}
}

func (g *GreyScaleInteractiveServiceClient) IncrReadCnt(ctx context.Context, in *intrv1.IncrReadCntRequest, opts ...grpc.CallOption) (*intrv1.IncrReadCntResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (g *GreyScaleInteractiveServiceClient) Like(ctx context.Context, in *intrv1.LikeRequest, opts ...grpc.CallOption) (*intrv1.LikeResponse, error) {
	return g.client().Like(ctx, in, opts...)
}

func (g *GreyScaleInteractiveServiceClient) CancelLike(ctx context.Context, in *intrv1.CancelLikeRequest, opts ...grpc.CallOption) (*intrv1.CancelLikeResponse, error) {
	return g.client().CancelLike(ctx, in, opts...)
}

func (g *GreyScaleInteractiveServiceClient) Collect(ctx context.Context, in *intrv1.CollectRequest, opts ...grpc.CallOption) (*intrv1.CollectResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (g *GreyScaleInteractiveServiceClient) GetInteractive(ctx context.Context, in *intrv1.GetInteractiveRequest, opts ...grpc.CallOption) (*intrv1.GetInteractiveResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (g *GreyScaleInteractiveServiceClient) GetInteractiveByIDs(ctx context.Context, in *intrv1.GetInteractiveByIDsRequest, opts ...grpc.CallOption) (*intrv1.GetInteractiveByIDsResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (g *GreyScaleInteractiveServiceClient) UpdateThreshold(newThreshold int32) {
	g.threshold.Store(newThreshold)
}

func (g *GreyScaleInteractiveServiceClient) client() intrv1.InteractiveServiceClient {
	threshold := g.threshold.Load()
	//0-100 随机数
	num := rand.Int31n(100)

	//如果  threshold是100,所有的num都会进去
	if num < threshold {
		return g.remote
	}
	//如果  threshold是0,就会用本地的
	return g.local
}
