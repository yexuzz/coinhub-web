//go:build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/yexuzz/coinhub-web/cmd/app"
	postEvent "github.com/yexuzz/coinhub-web/internal/events/post"
	"github.com/yexuzz/coinhub-web/internal/handler"
	jwt2 "github.com/yexuzz/coinhub-web/internal/handler/jwt"
	"github.com/yexuzz/coinhub-web/internal/handler/operation"
	"github.com/yexuzz/coinhub-web/internal/repository"
	"github.com/yexuzz/coinhub-web/internal/repository/cache"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	postDao "github.com/yexuzz/coinhub-web/internal/repository/dao/post"
	"github.com/yexuzz/coinhub-web/internal/service"
	"github.com/yexuzz/coinhub-web/ioc"
)

var thirdProvider = wire.NewSet(
	ioc.InitDB,
	ioc.InitRedis,
	ioc.InitKafka,
	ioc.NewSyncProducer,
	postEvent.NewKafkaSyncProducer,
	postEvent.NewKafkaConsumer,
	ioc.NewConsumers,
	ioc.InitEtcd,
	ioc.InitLogger,
)

var userWireSet = wire.NewSet(
	dao.NewUserDao,
	cache.NewUserCache,
	repository.NewUserRepository,
	service.NewUserService,
	jwt2.NewRedisHandler,
	handler.NewUserHandler,
)

var codeWireSet = wire.NewSet(
	cache.NewCodeCache,
	repository.NewCodeRepository,
	service.NewCodeService,
)

var operationWireSet = wire.NewSet(
	dao.NewOperationRecordDao,
	repository.NewOperationRepository,
	service.NewOperationService,
	operation.NewOperationHandler,
)

var postWireSet = wire.NewSet(
	postDao.NewGormPostDao,
	dao.NewGormInteractiveDao,
	cache.NewRedisPostCache,
	cache.NewRedisInteractiveCache,
	repository.NewCachedPostRepository,
	repository.NewCachedInteractiveRepository,
	service.NewInteractiveService,
	service.NewPostService,
	handler.NewPostHandler,
)

func Init() *app.App {
	wire.Build(
		thirdProvider,

		ioc.InitSmsService,
		userWireSet,
		codeWireSet,
		operationWireSet,
		postWireSet,

		ioc.InitHandlers,
		ioc.InitMiddlewares,
		ioc.InitWebService,
		//ioc.InitInteractiveGrpcClientV2,
		//ioc.InitIteractiveGrpcClient,

		wire.Struct(new(app.App), "*"),
	)
	return new(app.App)
}
