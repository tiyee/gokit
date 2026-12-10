package schedule

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestHeapHeadWakeup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		// 由测试接收注册通知，以便逐次检查哪些入堆操作唤醒了循环。
		s.wakeup = make(chan struct{}, 1)
		const year = 365 * 24 * time.Hour
		if delay := s.nextDelayLocked(); delay != year {
			t.Fatalf("空堆等待 %v，期望 %v", delay, year)
		}
		for _, tc := range []struct {
			id        string
			after     time.Duration
			wantDelay time.Duration
			wantWake  bool
		}{
			{"首个任务在两年后", 2 * year, 2 * year, true},
			{"更晚", 3 * year, 2 * year, false},
			{"与堆顶同时", 2 * year, 2 * year, false},
			{"更早", time.Hour, time.Hour, true},
		} {
			if err := s.RunAt(tc.id, "", time.Now().Add(tc.after), func() {}); err != nil {
				t.Fatal(err)
			}
			var woke bool
			select {
			case <-s.wakeup:
				woke = true
			default:
			}
			if delay := s.nextDelayLocked(); delay != tc.wantDelay || woke != tc.wantWake {
				t.Fatalf("%s：等待 %v，唤醒 %t；期望等待 %v，唤醒 %t", tc.id, delay, woke, tc.wantDelay, tc.wantWake)
			}
		}
	})
}

func TestJobChecker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		block := make(chan struct{})
		defer close(block)
		var calls atomic.Int32
		start := time.Now()
		checkCalls := 0
		check := func(gotStart time.Time, interval time.Duration) (int, error) {
			checkCalls++
			if !gotStart.Equal(start) || interval != time.Minute {
				t.Errorf("Checker 参数错误：%v, %v", gotStart, interval)
			}
			return 3, nil
		}
		if err := s.Every("slow", "", start, time.Minute, func() {
			calls.Add(1)
			<-block
		}, check, UntilFreq(1)); err != nil {
			t.Fatal(err)
		}
		if job, err := s.FindJob("slow"); err != nil || job.ExecutionCount != 0 || job.MaxRuns != 1 || checkCalls != 1 {
			t.Fatalf("注册后派发次数应为 0、上限应为 1，Checker 应仅调用一次，得到 job=%+v, err=%v", job, err)
		}
		s.Start()
		defer s.Stop()
		time.Sleep(time.Minute)
		synctest.Wait()
		job, err := s.FindJob("slow")
		if err != nil {
			t.Fatal(err)
		}
		if job.ExecutionCount != 1 || !job.LastRun.Equal(start.Add(time.Minute)) || !job.NextRun.Equal(start.Add(2*time.Minute)) {
			t.Errorf("派发后的任务状态错误：%+v", job)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if calls.Load() != 1 || checkCalls != 1 {
			t.Errorf("任务执行了 %d 次，Checker 调用了 %d 次", calls.Load(), checkCalls)
		}
		if _, err := s.FindJob("slow"); !errors.Is(err, ErrJobNotFound) {
			t.Errorf("达到次数上限后查询得到 %v", err)
		}
	})
}

func TestCallbackCanRemoveJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		var calls atomic.Int32
		err := s.Every("id", "", time.Now(), time.Minute, func() {
			calls.Add(1)
			if err := s.Remove("id"); err != nil {
				t.Error(err)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		s.Start()
		defer s.Stop()
		time.Sleep(3 * time.Minute)
		synctest.Wait()
		if calls.Load() != 1 || len(s.Jobs()) != 0 {
			t.Fatal("回调移除的任务再次派发或仍有登记")
		}
	})
}

func TestRemoveDefersHeapCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		now := time.Now()
		if err := s.Every("id", "", now, time.Hour, func() { t.Error("已移除的任务仍被派发") }); err != nil {
			t.Fatal(err)
		}
		// 保留两个较晚的任务，使第一次撤销低于重建阈值。
		for _, id := range []string{"later1", "later2"} {
			if err := s.RunAt(id, "", now.Add(90*time.Minute), func() {}); err != nil {
				t.Fatal(err)
			}
		}
		snapshot, err := s.FindJob("id")
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Remove("id"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.FindJob("id"); !errors.Is(err, ErrJobNotFound) || len(s.Jobs()) != 2 {
			t.Fatal("移除后仍可查询到任务")
		}
		if err := s.Remove("id"); !errors.Is(err, ErrJobNotFound) {
			t.Fatalf("重复移除得到 %v", err)
		}
		if old := s.jobs.Top(); old == nil || old.Func != nil {
			t.Fatal("旧堆节点应保留到调度时清理，并释放回调引用")
		}
		var calls atomic.Int32
		if err := s.RunAt("id", "新任务", now.Add(2*time.Hour), func() { calls.Add(1) }); err != nil {
			t.Fatal(err)
		}
		s.Start()
		defer s.Stop()
		time.Sleep(time.Hour)
		synctest.Wait()
		if s.staleJobs != 0 || s.jobs.Len() != 3 || len(s.Jobs()) != 3 || calls.Load() != 0 {
			t.Fatal("清理旧节点时应保留同 ID 的新任务")
		}
		time.Sleep(time.Hour)
		synctest.Wait()
		if calls.Load() != 1 || len(s.Jobs()) != 0 {
			t.Fatal("新任务应在自己的计划时刻派发一次")
		}
		if snapshot.ID != "id" || snapshot.Interval != time.Hour || snapshot.Func == nil {
			t.Fatalf("节点回收后旧任务快照发生变化：%+v", snapshot)
		}
	})
}

func TestDispatchTriggersHeapCompaction(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		start := time.Now()
		for i, id := range []string{"once", "cancelled", "keep"} {
			if err := s.RunAt(id, "", start.Add(time.Duration(i+1)*time.Hour), func() {}); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Remove("cancelled"); err != nil {
			t.Fatal(err)
		}
		s.Start()
		defer s.Stop()
		time.Sleep(time.Hour)
		synctest.Wait()
		if s.staleJobs != 0 || s.jobs.Len() != 1 || s.jobs.Top().ID != "keep" {
			t.Fatal("一次性任务派发后失效节点达到一半，应在剩余任务到期前重建堆")
		}
	})
}

func TestSchedulerRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		now := time.Now()
		old := func() { t.Error("停止前的任务仍被派发") }
		if err := s.RunAt("once", "", now.Add(time.Minute), old); err != nil {
			t.Fatal(err)
		}
		if err := s.Every("every", "", now, time.Minute, old); err != nil {
			t.Fatal(err)
		}
		s.Start()
		s.Stop()
		if jobs := s.Jobs(); len(jobs) != 0 {
			t.Fatalf("停止后仍有任务：%v", jobs)
		}
		s.Start()
		defer s.Stop()
		time.Sleep(2 * time.Minute)
		synctest.Wait()
		if jobs := s.Jobs(); len(jobs) != 0 {
			t.Fatalf("重启后旧任务重新出现：%v", jobs)
		}
	})
}

func TestDelayedStartUsesRegisteredQuota(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		start := time.Now()
		var calls atomic.Int32
		if err := s.Every("id", "", start, time.Minute, func() { calls.Add(1) }, UntilFreq(2)); err != nil {
			t.Fatal(err)
		}
		if err := s.Every("zero", "", start, time.Minute, func() { t.Error("零额度任务仍被派发") }, UntilFreq(0)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Hour)
		s.Start()
		defer s.Stop()
		time.Sleep(3 * time.Minute)
		synctest.Wait()
		if calls.Load() != 2 || len(s.Jobs()) != 0 {
			t.Fatalf("延迟启动后派发 %d 次，剩余任务 %v", calls.Load(), s.Jobs())
		}
	})
}

func TestCallbackPanicIsolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		var calls atomic.Int32
		if err := s.Every("callback", "", time.Now(), time.Minute, func() { calls.Add(1); panic("callback") }, UntilFreq(1)); err != nil {
			t.Fatal(err)
		}
		s.Start()
		defer s.Stop()
		time.Sleep(2 * time.Minute)
		synctest.Wait()
		if len(s.Jobs()) != 0 || calls.Load() != 1 {
			t.Errorf("异常隔离后仍有 %d 个任务，派发 %d 次", len(s.Jobs()), calls.Load())
		}
	})
}

func TestSchedulerLogger(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var output bytes.Buffer
		var s *Scheduler
		handler := slog.NewJSONHandler(&output, &slog.HandlerOptions{
			Level: slog.LevelDebug,
			ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
				// 日志处理器可以回访调度器。
				if attr.Key == slog.MessageKey {
					_ = s.Jobs()
				}
				return attr
			},
		})
		s = NewWithLogger(AdaptSlog(slog.New(handler)))
		s.Start()
		s.Start()
		defer s.Stop()
		at := time.Now().Add(time.Minute)
		if err := s.RunAt("old", "取消", at, func() { t.Error("已移除任务被执行") }); err != nil {
			t.Fatal(err)
		}
		if err := s.Remove("old"); err != nil {
			t.Fatal(err)
		}
		if err := s.RunAt("once", "测试", at, func() { panic("boom") }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		s.Stop()
		s.Stop()

		type entry struct {
			Level string
			Msg   string
			ID    string `json:"job_id"`
			Name  string `json:"job_name"`
			Panic string
		}
		logs := json.NewDecoder(&output)
		for _, want := range []entry{
			{Level: "INFO", Msg: "调度器已启动"},
			{Level: "DEBUG", Msg: "任务已注册", ID: "old", Name: "取消"},
			{Level: "DEBUG", Msg: "任务已移除", ID: "old", Name: "取消"},
			{Level: "DEBUG", Msg: "任务已注册", ID: "once", Name: "测试"},
			{Level: "DEBUG", Msg: "开始执行任务", ID: "once", Name: "测试"},
			{Level: "ERROR", Msg: "任务回调发生 panic", ID: "once", Name: "测试", Panic: "boom"},
			{Level: "INFO", Msg: "调度器已停止"},
		} {
			var got entry
			if err := logs.Decode(&got); err != nil || got != want {
				t.Fatalf("期望日志 %+v，得到 %+v，错误 %v", want, got, err)
			}
		}
		if err := logs.Decode(&entry{}); err != io.EOF {
			t.Fatalf("日志末尾得到 %v，期望 EOF", err)
		}
	})
}

func TestMinimumRepeatSpacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		start := time.Now()
		fired := make(chan time.Time, 3)
		fn := func() { fired <- time.Now() }
		if err := s.Every("id", "", start, time.Minute, fn); err != nil {
			t.Fatal(err)
		}
		// 第一轮到期后延迟 30 秒启动，从实际派发时刻验证间隔。
		time.Sleep(90 * time.Second)
		s.Start()
		defer s.Stop()
		synctest.Wait()
		if len(fired) != 1 {
			t.Fatalf("首次派发次数 %d", len(fired))
		}
		first := <-fired
		time.Sleep(time.Minute - time.Nanosecond)
		synctest.Wait()
		if len(fired) != 0 {
			t.Fatal("未满 60 秒就再次派发")
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if len(fired) != 1 {
			t.Fatal("满 60 秒时未派发")
		}
		if gap := (<-fired).Sub(first); gap != time.Minute {
			t.Errorf("两次派发间隔 %v", gap)
		}
	})
}
