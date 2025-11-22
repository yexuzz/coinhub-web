package job

import (
	"context"
	"fmt"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/service"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"github.com/yexuzz/coinhub-web/pkg/safe"
	"time"
)

type Executor interface {
	// Name Executor叫什么
	Name() string
	// Exec 具体的实现来控制
	Exec(ctx context.Context, job domain.Job) error
}

type LocalFuncExecutor struct {
	funcs map[string]func(ctx context.Context, job domain.Job) error
}

func NewLocalFuncExecutor() *LocalFuncExecutor {
	return &LocalFuncExecutor{
		funcs: make(map[string]func(ctx context.Context, job domain.Job) error),
	}
}

func (l *LocalFuncExecutor) Name() string {
	return "local"
}

func (l *LocalFuncExecutor) RegisterFuncs(name string, fn func(ctx context.Context, job domain.Job) error) {
	l.funcs[name] = fn
}

func (l *LocalFuncExecutor) Exec(ctx context.Context, job domain.Job) error {
	fn, ok := l.funcs[job.Name]
	if !ok {
		return fmt.Errorf("未知的任务 job name : %s", job.Name)
	}
	return fn(ctx, job)
}

// Scheduler 调度器
type Scheduler struct {
	executors map[string]Executor
	jobSvc    service.JobService
	logger    logger.Logger
}

func NewScheduler(jobSvc service.JobService, logger logger.Logger) *Scheduler {
	return &Scheduler{
		executors: make(map[string]Executor),
		jobSvc:    jobSvc,
		logger:    logger,
	}
}

func (s *Scheduler) RegisterExecutor(exec Executor) {
	s.executors[exec.Name()] = exec
}

// Schedule 任务调度
func (s *Scheduler) Schedule(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			//退出调度循环
			return ctx.Err()
		}

		//一次调度的数据库查询时间
		dbCtx, cancel := context.WithTimeout(ctx, time.Second)
		//抢占任务
		job, err := s.jobSvc.Preempt(dbCtx)
		cancel()
		if err != nil {
			s.logger.Error("抢占任务失败", logger.Error(err))
		}

		exec, ok := s.executors[job.Executor]
		if !ok {
			//线上环境可以不中断
			s.logger.Error("未找到对应的执行器", logger.String("executor", job.Executor))
			continue
		}

		safe.Go(s.logger, func() {
			go func() {
				defer func() {
					//释放任务
					err1 := job.CancelFunc()
					if err1 != nil {
						s.logger.Error("释放任务失败", logger.Int64("id", job.ID), logger.Error(err1))
					}
				}()
			}()

			//执行任务
			err1 := exec.Exec(ctx, job)
			if err1 != nil {
				s.logger.Error("任务执行失败", logger.Int64("id", job.ID), logger.Error(err1))
			}

			//设置下一次调度时间
			ctx, cancel = context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			err1 = s.jobSvc.ResetNextTime(ctx, job)
			if err != nil {
				s.logger.Error("设置下一次执行时间失败", logger.Int64("id", job.ID), logger.String("name", job.Name), logger.Error(err))
			}
		})

	}
}
