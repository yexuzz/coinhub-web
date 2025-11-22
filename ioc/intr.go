package ioc

import (
	"github.com/spf13/viper"
	intrv1 "github.com/yexuzz/coinhub-api/proto/gen/interactive/v1"
	"github.com/yexuzz/coinhub-web/internal/handler/client"
	"github.com/yexuzz/coinhub-web/internal/service"
	etcdv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/naming/resolver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitInteractiveGrpcClientV2(client *etcdv3.Client) intrv1.InteractiveServiceClient {
	type Config struct {
		Name   string
		Secure bool
	}
	var cfg Config
	err := viper.UnmarshalKey("grpc.client.interactive", &cfg)
	if err != nil {
		panic(err)
	}

	bd, err := resolver.NewBuilder(client)
	if err != nil {
		panic(err)
	}

	var opts = []grpc.DialOption{grpc.WithResolvers(bd)}
	if cfg.Secure {
		//启用https
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	cc, err := grpc.Dial("etcd:///"+cfg.Name, opts...)
	if err != nil {
		panic(err)
	}
	return intrv1.NewInteractiveServiceClient(cc)
}

func InitInteractiveGrpcClient(svc service.InteractiveService) *client.GreyScaleInteractiveServiceClient {
	type Config struct {
		Addr   string
		Secure bool
	}
	var cfg Config
	viper.UnmarshalKey("grpc.client.interactive", &cfg)

	var opts []grpc.DialOption
	if cfg.Secure {
		//启用https
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	cc, err := grpc.Dial(cfg.Addr, opts...)
	if err != nil {
		panic(err)
	}
	remote := intrv1.NewInteractiveServiceClient(cc)
	local := client.NewInteractiveServiceAdapter(svc)
	return client.NewGreyScaleInteractiveServiceClient(remote, local)
}
