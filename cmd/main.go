package main

import (
	"context"
	"fmt"
	"github.com/fsnotify/fsnotify"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	"github.com/yexuzz/coinhub-web/ioc"
	"net/http"
	"time"
)

func main() {
	initViperWatch()
	initPrometheus()
	closeFunc := ioc.InitOTEL()

	app := Init()

	for _, consumer := range app.Consumers {
		err := consumer.Start()
		if err != nil {
			panic(err)
		}
	}

	err := app.WebServer.Run(":8888")
	if err != nil {
		panic(err)
	}

	//app.Cron.Start()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	closeFunc(ctx)

	//ctx = app.Cron.Stop()
	////超时强制退出
	//tm := time.NewTimer(time.Minute * 10)
	//select {
	//case <-tm.C:
	//case <-ctx.Done():
	//}
}

func initPrometheus() {
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		http.ListenAndServe(":8081", nil)
	}()
}

func initViperWatch() {
	cfile := pflag.String("config", "./config/dev.yaml", "指定配置文件路径")
	pflag.Parse()
	// 直接指定文件路径
	viper.SetConfigFile(*cfile)
	//动态监听配置变动
	viper.WatchConfig()
	viper.OnConfigChange(func(in fsnotify.Event) {
		//接收变更通知
		fmt.Println(in.Name, in.Op)
	})
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
}

func initViperWatchV1() {
	//配置文件名称，但是不包括后缀 .go
	viper.SetConfigName("dev")
	//设置配置文件格式
	viper.SetConfigType("yaml")
	//当前工作目录下的config目录
	viper.AddConfigPath("./config")
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
}

// 配置中心
func initViperRemote() {
	viper.SetConfigType("yaml")
	err := viper.AddRemoteProvider("etcd3", "127.0.0.1:2379", "/coinhub")
	if err != nil {
		panic(err)
	}
	//动态监听配置变动
	err = viper.WatchRemoteConfig()
	if err != nil {
		panic(err)
	}
	viper.OnConfigChange(func(in fsnotify.Event) {
		//远程配置中心变更 不会通知
	})
	err = viper.ReadRemoteConfig()
	if err != nil {
		panic(err)
	}
}
