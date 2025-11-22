package model

type JobStatus int

const (
	JobStatusWaiting JobStatus = 1
	JobStatusRunning JobStatus = 2 //已经被强占
	JobStatusPaused  JobStatus = 3 //暂停调度
)

type Job struct {
	ID              int64  `gorm:"column:id;primaryKey;autoIncrement;comment:任务id"`
	Config          string //通用的任务的抽象 具体的任务设置具体的值
	Executor        string
	Name            string `gorm:"uniqueIndex:dx_name"`
	NextExecuteTime int64  `gorm:"index:idx_next_time_status"` //下一次被调度的时间
	Status          int    `gorm:"index:idx_next_time_status"` //状态位
	Version         int64  //版本号
	CreateTime      int64  `gorm:"column:create_time;index:index_create;type:bigint;not null;comment:创建时间(时间戳)"`
	UpdateTime      int64  `gorm:"column:update_time;type:bigint;not null;comment:修改时间(时间戳)"`
}
