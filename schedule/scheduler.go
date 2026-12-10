// Package schedule 提供进程内的即时、定时和周期任务调度。
package schedule

import (
	"log/slog"
	"sync"
	"time"

	"github.com/tiyee/gokit/schedule/internal/heap"
)

const (
	minRepeatInterval = time.Minute
	idleTimerInterval = 365 * 24 * time.Hour
)

// JobChecker 在 Every 注册时根据起始时间和间隔计算最大派发次数，负值表示不限次数。
// 返回错误时，Every 终止注册并原样返回该错误。
type JobChecker func(startTime time.Time, interval time.Duration) (maxRuns int, err error)

// UntilTime 在首次计划执行时刻早于 t 时将最大派发次数设为 0。
func UntilTime(t time.Time) JobChecker {
	return func(startTime time.Time, interval time.Duration) (int, error) {
		if startTime.Add(interval).Before(t) {
			return 0, nil
		}
		return -1, nil
	}
}

// UntilFreq 将最大派发次数设为 execCount，非正数表示一次也不派发。
func UntilFreq(execCount int) JobChecker {
	return func(time.Time, time.Duration) (int, error) { return max(0, execCount), nil }
}

// Scheduler 使用最小堆和一个定时器调度任务。
type Scheduler struct {
	logger    Logger
	mu        sync.RWMutex
	jobs      *heap.Heap[*Job]
	jobMap    map[string]*Job
	jobPool   sync.Pool     // 仅复用当前调度器的内部任务节点
	wakeup    chan struct{} // 每次 Start 独立创建，Stop 关闭；nil 表示未运行
	stopped   bool          // 首次启动前允许注册，Stop 后拒绝注册，直到下次 Start
	stopCount uint64        // 用于识别检查器运行期间发生的 Stop
	staleJobs int           // 堆中已撤销、尚未清理的节点数
}

// New 使用当前的 slog.Default() 创建调度器。
func New() *Scheduler {
	return NewWithLogger(nil)
}

// NewWithLogger 使用指定的日志器创建调度器。传入 nil 时使用 slog.Default()。
func NewWithLogger(logger Logger) *Scheduler {
	if logger == nil {
		logger = AdaptSlog(nil)
	}
	return &Scheduler{
		logger:  logger,
		jobs:    heap.New(func(i, j *Job) bool { return i.NextRun.Before(j.NextRun) }),
		jobMap:  make(map[string]*Job),
		jobPool: sync.Pool{New: func() any { return new(Job) }},
	}
}

// Start 启动调度器，派发本轮登记的任务。运行中重复调用只启动一次。
func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.wakeup != nil {
		s.mu.Unlock()
		return
	}
	s.stopped = false
	s.wakeup = make(chan struct{}, 1)
	timer := time.NewTimer(s.nextDelayLocked())
	go s.run(s.wakeup, timer)
	s.mu.Unlock()
	s.logger.Info("调度器已启动")
}

// Stop 停止调度并清空已登记的任务，直到下一次 Start 才恢复注册。
// 首次启动前也可调用 Stop，已派发的回调可继续运行。
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	s.stopCount++
	if s.wakeup != nil {
		close(s.wakeup)
		s.wakeup = nil
	}
	s.jobMap = make(map[string]*Job)
	jobs := s.jobs.Drain()
	s.staleJobs = 0
	s.mu.Unlock()
	for _, job := range jobs {
		s.releaseJob(job)
	}
	s.logger.Info("调度器已停止")
}

// Run 立即在独立 goroutine 中执行一次回调，首次 Start 前也可调用。
// 即时任务跳过调度队列，ID 仅用于日志，可与其他任务共用。
// Stop 后调用返回 ErrSchedulerStopped，直到下一次 Start。
func (s *Scheduler) Run(id, name string, fn func()) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stopped {
		return ErrSchedulerStopped
	}
	if fn == nil {
		return ErrNilJobFunc
	}
	go runJob(s.logger, id, name, fn)
	return nil
}

// RunAt 在指定时间执行一次任务。停止后注册返回 ErrSchedulerStopped。
func (s *Scheduler) RunAt(id, name string, t time.Time, fn func()) error {
	return s.addJob(Job{ID: id, Name: name, Func: fn, NextRun: t, MaxRuns: 1}, nil)
}

// Every 按固定间隔循环派发任务，首次计划执行时刻为 startTime 加 interval。
// interval 小于 60 秒时，注册失败并返回 ErrInvalidInterval。
// 停止后注册或检查器成功返回前发生停止，注册失败并返回 ErrSchedulerStopped。
func (s *Scheduler) Every(id, name string, startTime time.Time, interval time.Duration, fn func(), checkers ...JobChecker) error {
	s.mu.RLock()
	stopped, stopCount := s.stopped, s.stopCount
	exists := s.hasJobLocked(id)
	s.mu.RUnlock()
	if stopped {
		return ErrSchedulerStopped
	}
	if interval < minRepeatInterval {
		return ErrInvalidInterval
	}
	if fn == nil {
		return ErrNilJobFunc
	}
	if exists {
		return ErrJobExists
	}
	maxRuns, err := maxJobRuns(startTime, interval, checkers)
	if err != nil {
		return err
	}
	return s.addJob(Job{
		ID: id, Name: name, Func: fn,
		NextRun: startTime.Add(interval), Interval: interval, MaxRuns: maxRuns,
	}, &stopCount)
}

// maxJobRuns 在锁外执行注册时的检查器，失败时任务尚未入堆。
func maxJobRuns(startTime time.Time, interval time.Duration, checkers []JobChecker) (int, error) {
	limit := -1
	for _, check := range checkers {
		if check == nil {
			return 0, ErrNilJobChecker
		}
		n, err := check(startTime, interval)
		if err != nil {
			return 0, err
		}
		if n >= 0 && (limit < 0 || n < limit) {
			limit = n
		}
	}
	return limit, nil
}

// hasJobLocked 判断 ID 是否被有效任务占用，调用方须持有读锁或写锁。
func (s *Scheduler) hasJobLocked(id string) bool {
	job := s.jobMap[id]
	return job != nil && job.Func != nil
}

func (s *Scheduler) addJob(job Job, checkedAtStopCount *uint64) error {
	s.mu.Lock()
	if s.stopped || (checkedAtStopCount != nil && *checkedAtStopCount != s.stopCount) {
		s.mu.Unlock()
		return ErrSchedulerStopped
	}
	if job.Func == nil {
		s.mu.Unlock()
		return ErrNilJobFunc
	}
	if s.hasJobLocked(job.ID) {
		s.mu.Unlock()
		return ErrJobExists
	}
	node := s.jobPool.Get().(*Job)
	*node = job
	s.jobs.Push(node)
	s.jobMap[job.ID] = node
	if s.jobs.Top() == node {
		s.notifyLocked()
	}
	s.mu.Unlock()
	s.logger.Debug("任务已注册", slog.String("job_id", job.ID), slog.String("job_name", job.Name), slog.Time("next_run", job.NextRun))
	return nil
}

// notifyLocked 通知运行中的调度循环重新读取堆顶。未启动时 wakeup 为 nil。
func (s *Scheduler) notifyLocked() {
	select {
	case s.wakeup <- struct{}{}:
	default:
	}
}

func (s *Scheduler) releaseJob(job *Job) {
	*job = Job{}
	s.jobPool.Put(job)
}

// Remove 立即撤销任务登记并释放 ID。失效节点到期或达到堆的一半时清理。
func (s *Scheduler) Remove(id string) error {
	s.mu.Lock()
	job, exists := s.jobMap[id]
	if !exists {
		s.mu.Unlock()
		return ErrJobNotFound
	}
	delete(s.jobMap, id)
	// 注册时要求 Func 非空，因此可以用 nil 标记旧节点，同时释放闭包引用。
	job.Func = nil
	name := job.Name
	s.staleJobs++
	if s.compactJobsLocked() {
		s.notifyLocked()
	}
	s.mu.Unlock()
	s.logger.Debug("任务已移除", slog.String("job_id", id), slog.String("job_name", name))
	return nil
}

// compactJobsLocked 在失效节点至少占一半时回收这些节点，并对剩余节点重新建堆。
func (s *Scheduler) compactJobsLocked() bool {
	if s.staleJobs == 0 || s.staleJobs < s.jobs.Len()-s.staleJobs {
		return false
	}
	s.jobs.RemoveIf(func(job *Job) bool {
		if job.Func != nil {
			return false
		}
		s.releaseJob(job)
		return true
	})
	s.staleJobs = 0
	return true
}

// FindJob 根据 ID 返回任务快照。
func (s *Scheduler) FindJob(id string) (*Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, exists := s.jobMap[id]
	if !exists {
		return nil, ErrJobNotFound
	}
	snapshot := *job
	return &snapshot, nil
}

// Jobs 获取所有待执行任务的信息。
func (s *Scheduler) Jobs() []JobInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]JobInfo, 0, len(s.jobMap))
	for _, job := range s.jobMap {
		result = append(result, JobInfo{ID: job.ID, Name: job.Name, NextRun: job.NextRun, Interval: job.Interval})
	}
	return result
}

func (s *Scheduler) run(wakeup <-chan struct{}, timer *time.Timer) {
	defer timer.Stop()
	for {
		select {
		case _, ok := <-wakeup:
			if !ok {
				return
			}
		case <-timer.C:
		}

		s.mu.Lock()
		if s.wakeup != wakeup {
			s.mu.Unlock()
			return
		}
		delay := s.executeReadyJobs()
		timer.Reset(delay)
		s.mu.Unlock()
	}
}

// executeReadyJobs 持写锁逐个处理到期的堆顶，并返回定时器下次应等待的时长。
func (s *Scheduler) executeReadyJobs() time.Duration {
	for {
		// 有效任务派发后离开堆也会提高失效节点占比。
		s.compactJobsLocked()
		if delay := s.nextDelayLocked(); delay > 0 {
			return delay
		}
		job := s.jobs.Pop()
		if job.Func == nil {
			s.staleJobs--
			s.releaseJob(job)
			continue
		}
		if job.MaxRuns >= 0 && job.ExecutionCount >= job.MaxRuns {
			delete(s.jobMap, job.ID)
			s.releaseJob(job)
			continue
		}
		s.dispatch(job)
	}
}

// dispatch 持写锁记录派发并安排下次执行，工作 goroutine 使用派发时的任务信息。
func (s *Scheduler) dispatch(job *Job) {
	now := time.Now()
	job.LastRun = now
	job.ExecutionCount++
	go runJob(s.logger, job.ID, job.Name, job.Func)

	if job.Interval == 0 {
		delete(s.jobMap, job.ID)
		s.releaseJob(job)
		return
	}
	job.NextRun = now.Add(job.Interval)
	s.jobs.Push(job)
}

func runJob(logger Logger, id, name string, fn func()) {
	logger.Debug("开始执行任务", slog.String("job_id", id), slog.String("job_name", name))
	defer func() {
		if r := recover(); r != nil {
			logger.Error("任务回调发生 panic", slog.String("job_id", id), slog.String("job_name", name), slog.Any("panic", r))
		}
	}()
	fn()
}

// nextDelayLocked 返回距堆顶任务到期的时长，空堆时等待一年。
func (s *Scheduler) nextDelayLocked() time.Duration {
	if job := s.jobs.Top(); job != nil {
		return time.Until(job.NextRun)
	}
	return idleTimerInterval
}

// JobInfo 表示任务的基本调度信息。
type JobInfo struct {
	ID       string
	Name     string
	NextRun  time.Time
	Interval time.Duration
}
