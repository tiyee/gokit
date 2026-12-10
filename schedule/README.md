# GoKit 任务调度

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

GoKit 的 `schedule` 包提供进程内任务调度，仅依赖 Go 标准库。你可以在应用进程中立即运行一个函数、安排它在指定时刻运行，或让它按固定间隔重复运行。任务保存在内存中，应用重启后需要重新登记。

| 何时执行 | 调用方式 | 调度行为 |
| --- | --- | --- |
| 立即执行一次 | `s.Run(id, name, fn)` | 异步派发，首次启动调度器前也可调用 |
| 指定时刻执行一次 | `s.RunAt(id, name, t, fn)` | 在 `t` 到期后派发一次，随即释放 ID |
| 每隔一段时间执行 | `s.Every(id, name, startTime, interval, fn, checkers...)` | 首次在 `startTime + interval` 到期，最短间隔为 1 分钟 |

## 安装与快速开始

需要 Go 1.26 或更高版本。在你的 Go 模块中运行以下命令。

```bash
go get github.com/tiyee/gokit
```

把下面的示例保存为 `main.go`，运行 `go run main.go`。程序会在约一秒后打印「提醒时间到了」并退出。

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/tiyee/gokit/schedule"
)

func main() {
	s := schedule.New()
	s.Start()
	defer s.Stop()

	done := make(chan struct{})
	err := s.RunAt("reminder", "提醒", time.Now().Add(time.Second), func() {
		fmt.Println("提醒时间到了")
		close(done)
	})
	if err != nil {
		log.Fatal(err)
	}
	<-done // 等到回调打印完毕再退出
}
```

## 按间隔重复执行

在运行中的调度器上登记一个缓存刷新任务，每分钟执行一次，最多派发三次。

```go
err := s.Every("cache-refresh", "刷新缓存", time.Now(), time.Minute, func() {
	log.Println("开始刷新缓存")
}, schedule.UntilFreq(3))
if err != nil {
	return err
}
```

以上示例的第一次刷新在登记约一分钟后发生。之后的间隔从每次**实际派发**时算起。如果某次延迟到 10:00:30 才派发，下一次最早在 10:01:30 派发。每次回调都在独立的 goroutine 中运行，耗时超过间隔时，同一任务的两次回调可能同时运行。

`Every` 默认持续运行。可选的 `JobChecker` 在注册时计算派发上限。

- `UntilFreq(n)` 最多派发 `n` 次。传入零或负数时，回调一次也不会执行。
- `UntilTime(t)` 只比较**首次计划时刻**与 `t`。首次计划早于 `t` 时，整个任务派发零次。等于或晚于 `t` 时，该条件允许任务持续运行。
- 自定义条件的签名为 `func(startTime time.Time, interval time.Duration) (int, error)`。负数表示不限次数，多个条件取最小的非负上限。条件按传入顺序执行，遇到错误时 `Every` 原样返回该错误，任务注册失败。

达到次数上限的任务会在下次到期检查时释放 ID。若要根据运行中的业务状态提前结束，可以调用 `s.Remove(id)`。

## 查询、取消与重启

`RunAt` 和 `Every` 共用同一组任务 ID，登记时 ID 必须唯一。`Run` 的 ID 仅用于日志，可以重复使用，即时任务也不会出现在查询结果中。

| 操作 | 结果 |
| --- | --- |
| `s.Jobs()` | 列出当前登记的任务，包含 ID、名称、下次计划时刻和间隔 |
| `s.FindJob(id)` | 返回任务快照。`ExecutionCount` 是已派发次数（含运行中或发生 panic 的回调），`LastRun` 是上次派发时刻 |
| `s.Remove(id)` | 取消该 ID 当前登记的任务并立即释放 ID。已派发的回调仍可继续运行 |
| `s.Stop()` | 清空全部登记并停止接受新任务。已派发的回调可在停止后继续运行 |

首次 `Start()` 前可以预先登记定时任务，启动后已到期的任务会尽快派发。`Stop()` 后再次调用 `Start()` 即可登记新任务，需要继续运行的旧任务须重新登记。如果旧回调会调用 `Remove(id)`，请等它退出后再复用这个 ID，以免取消新任务。

## 常见错误

可用 `errors.Is(err, schedule.ErrJobExists)` 等方式判断调用结果。

| 错误 | 触发条件 |
| --- | --- |
| `ErrJobExists` | `RunAt` 或 `Every` 使用了已登记的 ID |
| `ErrJobNotFound` | `FindJob` 或 `Remove` 找不到该 ID |
| `ErrInvalidInterval` | `Every` 的间隔小于 1 分钟 |
| `ErrNilJobFunc` / `ErrNilJobChecker` | 传入了 nil 回调或 nil 检查器 |
| `ErrSchedulerStopped` | 在调度器停止后提交任务，或调度器在 `Every` 注册期间停止过 |

## 日志

`schedule.New()` 使用创建时的 `slog.Default()`。启停事件使用 INFO 级别，任务注册、移除和开始执行使用 DEBUG 级别。回调发生 panic 时，调度器以 ERROR 级别记录 `job_id`、`job_name` 和 `panic`，循环任务仍按计划继续。

要查看任务级日志，可以接入启用了 DEBUG 级别的标准库日志器。

```go
opts := &slog.HandlerOptions{Level: slog.LevelDebug}
logger := slog.New(slog.NewJSONHandler(os.Stderr, opts))
s := schedule.NewWithLogger(schedule.AdaptSlog(logger))
```

## 许可证

[MIT](LICENSE) © iDigimon
