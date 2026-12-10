package schedule

import (
	"errors"
	"time"
)

var (
	// ErrSchedulerStopped 表示调度器已停止接受任务，或在本次注册期间停止过。
	ErrSchedulerStopped = errors.New("scheduler is stopped")
	ErrJobExists        = errors.New("job with this ID already exists")
	ErrJobNotFound      = errors.New("job not found")
	ErrInvalidInterval  = errors.New("interval must be at least one minute")
	ErrNilJobFunc       = errors.New("job function cannot be nil")
	ErrNilJobChecker    = errors.New("job checker cannot be nil")
)

// Job 表示一个任务。
type Job struct {
	ID             string
	Name           string
	Func           func()
	NextRun        time.Time
	Interval       time.Duration // 固定间隔任务的执行周期
	ExecutionCount int           // 已派发次数，包含正在执行或发生 panic 的任务
	LastRun        time.Time     // 上次派发时间
	MaxRuns        int           // 注册时计算的最大派发次数，-1 表示不限次数
}
