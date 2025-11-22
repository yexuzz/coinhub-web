package job

import (
	"context"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/robfig/cron/v3"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"strconv"
	"time"
)

type CronJobBuilder struct {
	logger logger.Logger
	p      *prometheus.SummaryVec
	tracer trace.Tracer
}

func NewCronJobBuilder(l logger.Logger) *CronJobBuilder {
	p := prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace: "zgf",
		Subsystem: "coinhub",
		Name:      "cron_job",
		Help:      "统计定时任务执行情况",
	}, []string{"name", "success"})
	prometheus.MustRegister(p)
	return &CronJobBuilder{
		logger: l,
		p:      p,
		tracer: otel.GetTracerProvider().Tracer("coinhub/internal/job"),
	}
}

func (b *CronJobBuilder) Build(job Job) cron.Job {
	name := job.Name()
	return cronJobFuncAdapter(func() error {
		ctx, span := b.tracer.Start(context.Background(), name)
		defer span.End()
		strat := time.Now()
		b.logger.Info("任务开始", logger.String("name", name))
		var success bool
		defer func() {
			b.logger.Debug("任务结束", logger.String("name", name))
			duration := time.Since(strat).Milliseconds()
			b.p.WithLabelValues(job.Name(), strconv.FormatBool(success)).Observe(float64(duration))
		}()
		err := job.Run(ctx)
		if err != nil {
			span.RecordError(err)
			b.logger.Info("运行任务失败", logger.String("name", name), logger.Error(err))
		}
		success = err == nil
		return nil
	})
}

type cronJobFuncAdapter func() error

func (c cronJobFuncAdapter) Run() {
	_ = c()
}
