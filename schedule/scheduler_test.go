package schedule

import (
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestNewWithNilLogger(t *testing.T) {
	if s := NewWithLogger(nil); s.logger != AdaptSlog(slog.Default()) {
		t.Fatal("传入空日志器时应使用 slog.Default()")
	}
}

func TestRunDispatchesWithoutQueue(t *testing.T) {
	s := New()
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	returned := make(chan error, 1)
	go func() {
		returned <- s.Run("now", "即时任务", func() {
			close(started)
			<-release
		})
	}()

	deadline := time.After(3 * time.Second)
	select {
	case err := <-returned:
		if err != nil {
			t.Fatal(err)
		}
	case <-deadline:
		t.Fatal("Run 应在回调完成前返回")
	}
	select {
	case <-started:
	case <-deadline:
		t.Fatal("首次 Start 前即时任务就应执行")
	}
	if s.jobs.Len() != 0 || len(s.Jobs()) != 0 {
		t.Fatal("即时任务进入了调度队列或任务列表")
	}
	at := time.Now().Add(time.Hour)
	if err := s.RunAt("now", "定时任务", at, func() {}); err != nil {
		t.Fatalf("即时回调运行期间应能复用 ID，得到 %v", err)
	}
	done := make(chan struct{})
	if err := s.Run("now", "同 ID 即时任务", func() { close(done) }); err != nil {
		t.Fatalf("即时任务应能与定时任务共用 ID，得到 %v", err)
	}
	select {
	case <-done:
	case <-deadline:
		t.Fatal("同 ID 即时任务未执行")
	}
	if job, err := s.FindJob("now"); err != nil || job.Name != "定时任务" || !job.NextRun.Equal(at) {
		t.Fatalf("按共用 ID 应查到原定时任务，得到 job=%+v, err=%v", job, err)
	}
}

func TestRegisterOverNilFunc(t *testing.T) {
	s := New()
	now := time.Now()
	fn := func() {}
	if err := s.RunAt("id", "任务", now, fn); err != nil {
		t.Fatal(err)
	}
	// 模拟旧节点仍在 map 中，但回调已经清空。
	s.jobMap["id"].Func = nil
	if err := s.Every("id", "任务", now, time.Minute, fn); err != nil {
		t.Fatalf("应允许复用空回调任务的 ID，得到 %v", err)
	}
	if err := s.RunAt("id", "任务", now, fn); !errors.Is(err, ErrJobExists) {
		t.Fatalf("有效任务应占用 ID，得到 %v", err)
	}
}

func TestStaticLimits(t *testing.T) {
	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	first := start.Add(time.Minute)
	for _, tc := range []struct {
		name     string
		checkers []JobChecker
		want     int
	}{
		{"无限", nil, -1},
		{"取最小次数", []JobChecker{UntilFreq(5), UntilFreq(1)}, 1},
		{"负次数", []JobChecker{UntilFreq(-1)}, 0},
		{"首轮早于门槛", []JobChecker{UntilTime(first.Add(time.Nanosecond))}, 0},
		{"首轮达到门槛", []JobChecker{UntilTime(first)}, -1},
		{"首轮晚于门槛", []JobChecker{UntilFreq(1), UntilTime(start)}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			if err := s.Every("id", "", start, time.Minute, func() {}, tc.checkers...); err != nil {
				t.Fatal(err)
			}
			job, err := s.FindJob("id")
			if err != nil || job.MaxRuns != tc.want {
				t.Fatalf("上限应为 %d，得到 job=%+v, err=%v", tc.want, job, err)
			}
		})
	}
}

func TestStoppedSchedulerRejectsRegistration(t *testing.T) {
	s := New()
	at := time.Now().Add(time.Hour)
	fn := func() {}
	if err := s.RunAt("once", "", at, fn); err != nil {
		t.Fatal(err)
	}
	s.Stop() // 首次启动前也能停止，并释放预先登记的 ID。
	s.Stop()
	if err := s.Run("now", "", fn); err != ErrSchedulerStopped {
		t.Fatalf("停止后派发即时任务得到 %v", err)
	}
	if err := s.RunAt("once", "", at, fn); err != ErrSchedulerStopped {
		t.Fatalf("停止后注册一次性任务得到 %v", err)
	}
	check := func(time.Time, time.Duration) (int, error) {
		t.Error("停止后仍调用了检查器")
		return 1, nil
	}
	if err := s.Every("every", "", at, time.Minute, fn, check); err != ErrSchedulerStopped {
		t.Fatalf("停止后注册循环任务得到 %v", err)
	}
	if len(s.Jobs()) != 0 || s.jobs.Len() != 0 {
		t.Fatal("停止后仍有任务")
	}
	s.Start()
	defer s.Stop()
	if err := s.Run("now", "", fn); err != nil {
		t.Fatal(err)
	}
	if err := s.RunAt("once", "", at, fn); err != nil {
		t.Fatal(err)
	}
	if err := s.Every("every", "", at, time.Minute, fn); err != nil {
		t.Fatal(err)
	}
}

func TestEveryRejectsRegistrationAcrossRestart(t *testing.T) {
	s := New()
	s.Start()
	defer s.Stop()
	checking, resume := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- s.Every("old", "", time.Now(), time.Hour, func() {}, func(time.Time, time.Duration) (int, error) {
			close(checking)
			<-resume
			return 1, nil
		})
	}()
	<-checking
	s.Stop()
	s.Start()
	close(resume)
	if err := <-result; err != ErrSchedulerStopped || len(s.Jobs()) != 0 {
		t.Fatalf("旧检查器返回后得到 err=%v，任务为 %v", err, s.Jobs())
	}
}

func TestRemoveRebuildsHeapAtHalf(t *testing.T) {
	s := New()
	at := time.Now().AddDate(1, 0, 0)
	fn := func() {}
	for i, id := range []string{"old", "reused", "keep", "last"} {
		if err := s.RunAt(id, "", at.Add(time.Duration(i)*time.Hour), fn); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Remove("reused"); err != nil {
		t.Fatal(err)
	}
	if s.staleJobs != 1 || s.jobs.Len() != 4 {
		t.Fatalf("撤销 1/4 后失效 %d 个，堆中 %d 个", s.staleJobs, s.jobs.Len())
	}
	if err := s.Remove("old"); err != nil {
		t.Fatal(err)
	}
	if s.staleJobs != 0 || s.jobs.Len() != 2 || s.jobs.Top().ID != "keep" {
		t.Fatal("达到一半时应清理失效节点，并保留最早的有效任务")
	}
	for range 100 {
		if err := s.RunAt("reused", "", at, fn); err != nil {
			t.Fatal(err)
		}
		if err := s.Remove("reused"); err != nil {
			t.Fatal(err)
		}
		if s.jobs.Len() > 3 {
			t.Fatalf("反复撤销后堆增长到 %d 个节点", s.jobs.Len())
		}
	}
}

func TestInvalidCallbacks(t *testing.T) {
	s := New()
	now := time.Now()
	for _, tc := range []struct{ err, want error }{
		{s.Run("now", "", nil), ErrNilJobFunc},
		{s.RunAt("a", "", now, nil), ErrNilJobFunc},
		{s.Every("b", "", now, time.Minute, nil), ErrNilJobFunc},
		{s.Every("d", "", now, time.Minute, func() {}, nil), ErrNilJobChecker},
	} {
		if !errors.Is(tc.err, tc.want) {
			t.Errorf("得到 %v，期望 %v", tc.err, tc.want)
		}
	}
	if len(s.Jobs()) != 0 {
		t.Fatal("参数错误却添加了任务")
	}
}

func TestRejectFrequentJobsAtRegistration(t *testing.T) {
	s := New()
	now := time.Now()
	fn := func() {}
	if err := s.Every("id", "", now, time.Minute-time.Nanosecond, fn); !errors.Is(err, ErrInvalidInterval) {
		t.Fatalf("不足 60 秒的间隔应在注册时被拒绝，得到 %v", err)
	}
	if len(s.Jobs()) != 0 || s.jobs.Len() != 0 {
		t.Fatal("注册失败后仍有任务留在调度器内")
	}
	if err := s.Every("id", "", now, time.Minute, fn); err != nil {
		t.Fatalf("使用同一 ID 注册 60 秒间隔应成功，得到 %v", err)
	}
}

func TestConcurrentJobSnapshots(t *testing.T) {
	s := New()
	fired := make(chan struct{}, 1)
	if err := s.Every("id", "", time.Now().Add(-time.Minute), time.Minute, func() { fired <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	s.Start()
	defer s.Stop()
	for i := 0; i < 500; i++ {
		j, err := s.FindJob("id")
		if err != nil {
			t.Fatal(err)
		}
		if (j.ExecutionCount == 0) != j.LastRun.IsZero() {
			t.Fatalf("任务计数与派发时间不一致：%+v", j)
		}
	}
	select {
	case <-fired:
	case <-time.After(3 * time.Second):
		t.Fatal("任务未被派发")
	}
}

func TestRegistrationCheckerRunsOutsideLock(t *testing.T) {
	s := New()
	if err := s.Every("id", "", time.Now(), time.Minute, func() {}, func(time.Time, time.Duration) (int, error) {
		_ = s.Jobs()
		return 1, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestEveryReturnsCheckerError(t *testing.T) {
	s := New()
	now := time.Now()
	fn := func() {}
	want := errors.New("检查失败")
	fail := func(time.Time, time.Duration) (int, error) { return 5, want }
	next := func(time.Time, time.Duration) (int, error) {
		t.Error("检查失败后仍调用了后续检查器")
		return 1, nil
	}
	if err := s.Every("id", "", now, time.Minute, fn, UntilFreq(0), fail, next); err != want {
		t.Fatalf("应原样返回检查器错误，得到 %v", err)
	}
	if len(s.Jobs()) != 0 || s.jobs.Len() != 0 {
		t.Fatal("检查失败后任务仍留在调度器中")
	}
	if err := s.Every("id", "", now, time.Minute, fn); err != nil {
		t.Fatalf("检查失败后复用 ID 得到 %v", err)
	}
}

func TestEverySkipsCheckersForExistingID(t *testing.T) {
	s := New()
	now := time.Now()
	fn := func() {}
	if err := s.RunAt("id", "", now, fn); err != nil {
		t.Fatal(err)
	}
	check := func(time.Time, time.Duration) (int, error) {
		t.Error("重复注册时调用了检查器")
		return 0, nil
	}
	if err := s.Every("id", "", now, time.Minute, fn, check); err != ErrJobExists {
		t.Fatalf("重复注册得到 %v，期望 ErrJobExists", err)
	}
}

func TestEveryRechecksIDAfterChecker(t *testing.T) {
	s := New()
	now := time.Now()
	fn := func() {}
	started, resume := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- s.Every("id", "先开始检查", now, time.Minute, fn, func(time.Time, time.Duration) (int, error) {
			close(started)
			<-resume
			return 1, nil
		})
	}()
	<-started
	err := s.Every("id", "先完成注册", now, time.Minute, fn)
	close(resume)
	if got := <-result; err != nil || got != ErrJobExists {
		t.Fatalf("先完成注册得到 %v，后完成检查得到 %v", err, got)
	}
	if jobs := s.Jobs(); len(jobs) != 1 || jobs[0].Name != "先完成注册" || s.jobs.Len() != 1 {
		t.Fatalf("并发注册后任务有误：%v，堆中有 %d 个节点", jobs, s.jobs.Len())
	}
}
